// SPDX-License-Identifier: Apache-2.0

package fish

import (
	"fmt"
	"image"
	"image/color"
	"net/url"
	"os/exec"
	"runtime"
	"slices"

	"github.com/Poseidoncode/loaves/font"
	"github.com/Poseidoncode/loaves/io/pointer"
	"github.com/Poseidoncode/loaves/io/semantic"
	"github.com/Poseidoncode/loaves/layout"
	"github.com/Poseidoncode/loaves/op"
	"github.com/Poseidoncode/loaves/op/clip"
	"github.com/Poseidoncode/loaves/op/paint"
	"github.com/Poseidoncode/loaves/unit"
	"github.com/Poseidoncode/loaves/widget"
	"github.com/Poseidoncode/loaves/x/markdown"
	"github.com/Poseidoncode/loaves/x/richtext"

	"github.com/Poseidoncode/fish/fish/fonts"
)

// Span is a run of styled text for RichText.
type Span struct {
	Text   string
	Weight font.Weight
	Italic bool
	Mono   bool
	// Color overrides the text color; zero means the theme's text color.
	Color color.NRGBA
	// Size overrides the body size.
	Size unit.Sp
	// URL makes the span a link.
	URL string
}

// RichTextState holds the interaction state of rich text, such as hovered
// and clicked links.
type RichTextState struct {
	text    richtext.InteractiveText
	clicked string
	has     bool
	// The span styles of the last frame, reused while the spans and the
	// theme stay the same.
	spans   []Span
	styles  []richtext.SpanStyle
	styleOf richStyleKey
}

type richStyleKey struct {
	scheme Scheme
	size   unit.Sp
	face   font.Typeface
	crisp  bool
}

// LinkClicked reports a link the user clicked since the last call.
func (r *RichTextState) LinkClicked() (string, bool) {
	u, ok := r.clicked, r.has
	r.has = false
	return u, ok
}

func (r *RichTextState) update(gtx layout.Context) {
	for {
		span, ev, ok := r.text.Update(gtx)
		if !ok {
			break
		}
		if ev.Type == richtext.Click && span != nil {
			if u, ok := span.Get(markdown.MetadataURL).(string); ok && u != "" {
				r.clicked, r.has = u, true
			}
		}
	}
}

// RichTextStyle draws paragraphs that mix weights, colors, code and links.
type RichTextStyle struct {
	State *RichTextState
	Spans []Span
	th    *Theme
}

// RichText returns styled text built from spans.
func RichText(th *Theme, state *RichTextState, spans ...Span) RichTextStyle {
	return RichTextStyle{State: state, Spans: spans, th: th}
}

// Layout draws the text, wrapping to the available width.
func (r RichTextStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := r.th
	r.State.update(gtx)
	key := richStyleKey{th.Scheme, th.Type[Body].Size, th.Face, th.CrispText}
	if key == r.State.styleOf && slices.Equal(r.Spans, r.State.spans) {
		return r.State.layoutStyles(gtx, th.Shaper, r.State.styles, 1.5)
	}
	styles := r.State.styles[:0]
	for _, s := range r.Spans {
		f := th.font(s.Weight)
		if s.Italic {
			f.Style = font.Italic
		}
		if s.Mono {
			f.Typeface = fonts.Mono
		}
		st := richtext.SpanStyle{Font: f, Size: th.Type[Body].Size, Color: th.Scheme.Text, Content: s.Text}
		if s.Size != 0 {
			st.Size = s.Size
		}
		if s.Color.A != 0 {
			st.Color = s.Color
		}
		if s.URL != "" {
			st.Color = th.Scheme.Primary.Base
			if th.Scheme.Dark {
				st.Color = Lighten(th.Scheme.Primary.Base, 0.25)
			}
			st.Interactive = true
			st.Set(markdown.MetadataURL, s.URL)
		}
		styles = append(styles, st)
	}
	r.State.styles, r.State.styleOf = styles, key
	r.State.spans = append(r.State.spans[:0], r.Spans...)
	return r.State.layoutStyles(gtx, th.Shaper, styles, 1.5)
}

// Markdown holds Markdown source and its rendered form.
type Markdown struct {
	RichTextState
	src      string
	rendered []richtext.SpanStyle
	scheme   Scheme
	style    uint64
	cache    Cache
}

// SetText replaces the Markdown source.
func (m *Markdown) SetText(src string) {
	if src != m.src {
		m.src = src
		m.rendered = nil
	}
}

// MarkdownStyle draws Markdown: headings, emphasis, lists, code and links.
type MarkdownStyle struct {
	State *Markdown
	th    *Theme
}

// MarkdownView returns a view of m.
func MarkdownView(th *Theme, m *Markdown) MarkdownStyle { return MarkdownStyle{State: m, th: th} }

// Layout renders and draws the document.
func (s MarkdownStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	m := s.State
	m.update(gtx)
	if style := th.styleVersion(); m.rendered == nil || m.scheme != th.Scheme || m.style != style {
		// Headings keep their proportions to the body text.
		em := th.Type[Body].Size / 14
		r := markdown.NewRenderer()
		link := th.Scheme.Primary.Base
		if th.Scheme.Dark {
			link = Lighten(link, 0.25)
		}
		r.Config = markdown.Config{
			DefaultFont:      th.font(font.Normal),
			MonospaceFont:    font.Font{Typeface: fonts.Mono},
			DefaultSize:      th.Type[Body].Size,
			H1Size:           26 * em,
			H2Size:           20 * em,
			H3Size:           17 * em,
			H4Size:           15 * em,
			H5Size:           14 * em,
			H6Size:           14 * em,
			DefaultColor:     th.Scheme.Text,
			InteractiveColor: link,
		}
		spans, err := r.Render([]byte(m.src))
		if err != nil {
			spans = []richtext.SpanStyle{{Content: m.src, Font: th.font(font.Normal), Size: th.Type[Body].Size, Color: th.Scheme.Text}}
		}
		for i := range spans {
			// Headings are bold; give them the theme's heading weight
			// and tighten code.
			if spans[i].Font.Typeface == fonts.Mono {
				spans[i].Color = Mix(th.Scheme.Text, th.Scheme.Primary.Base, 0.35)
				spans[i].Size = spans[i].Size * 0.95
			} else if spans[i].Font.Typeface == "" {
				spans[i].Font.Typeface = th.Face
			}
			if spans[i].Size > th.Type[Body].Size && spans[i].Font.Weight == font.Normal {
				spans[i].Font.Weight = font.SemiBold // headings
			}
		}
		m.rendered, m.scheme, m.style = spans, th.Scheme, style
	}
	// A rendered document only changes with its source, so its drawing is
	// cached; links keep working because their input areas are replayed.
	return m.cache.Layout(gtx, th, m.src, func(gtx layout.Context) layout.Dimensions {
		return m.layoutStyles(gtx, th.Shaper, m.rendered, 1.45)
	})
}

// HyperlinkStyle draws clickable link text, underlined on hover.
type HyperlinkStyle struct {
	Clickable *widget.Clickable
	Text      string
	// Role is the text role; Body by default.
	Role TextRole
	th   *Theme
}

// Hyperlink returns link text bound to c. Check c.Clicked to react.
func Hyperlink(th *Theme, c *widget.Clickable, txt string) HyperlinkStyle {
	return HyperlinkStyle{Clickable: c, Text: txt, Role: Body, th: th}
}

// Layout draws the link.
func (h HyperlinkStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := h.th
	sc := &th.Scheme
	return h.Clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		st := clickState(gtx, th, h.Clickable)
		col := sc.Primary.Base
		if sc.Dark {
			col = Lighten(col, 0.25)
		}
		col = Mix(col, sc.Text, 0.25*st.press)
		l := Text(th, h.Role, h.Text).WithColor(col)
		l.Weight = font.Medium
		m := op.Record(gtx.Ops)
		d := l.Layout(gtx)
		text := m.Stop()
		// Focus tints the background: a ring would cross the letters.
		fillRRect(gtx, image.Rectangle{Max: d.Size}, gtx.Dp(3), WithAlpha(th.Scheme.Focus, 0.5*st.focus))
		text.Add(gtx.Ops)
		// Underline grows in on hover and focus.
		if on := max(st.hover, st.focus); on > 0 {
			uw := int(float32(d.Size.X) * (0.25 + 0.75*on))
			y := d.Size.Y - gtx.Dp(2)
			fillRRect(gtx, image.Rect(0, y, uw, y+max(1, gtx.Dp(1))), 0, WithAlpha(col, 0.3+0.7*on))
		}
		area := clip.Rect{Max: d.Size}.Push(gtx.Ops)
		pointer.CursorPointer.Add(gtx.Ops)
		area.Pop()
		return d
	})
}

// OpenURL opens u in the system's web browser. It runs xdg-open on Linux,
// open on macOS and the URL handler on Windows; it does nothing on other
// platforms. Only http, https, mailto and tel links are opened, because
// links in a document may come from anywhere; others return an error.
func OpenURL(u string) error {
	p, err := url.Parse(u)
	if err != nil {
		return err
	}
	switch p.Scheme {
	case "http", "https", "mailto", "tel":
	default:
		return fmt.Errorf("fish: will not open a link with scheme %q", p.Scheme)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd":
		cmd = exec.Command("xdg-open", u)
	case "darwin":
		cmd = exec.Command("open", u)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		return nil
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // release the process when it ends
	return nil
}

// ImageStyle draws an image scaled into its box with rounded corners.
// Without a source it draws a neutral placeholder.
type ImageStyle struct {
	Src paint.ImageOp
	// Fit says how the image fills its box; Cover by default.
	Fit widget.Fit
	// Position aligns the image inside its box.
	Position layout.Direction
	// Width and Height size the box. A zero Width fills the available
	// width; a zero Height uses AspectRatio (width / height) or the
	// image's own ratio.
	Width, Height unit.Dp
	AspectRatio   float32
	Radius        unit.Dp
	// Circle clips to a circle, for avatars.
	Circle bool
	th     *Theme
}

// Image returns an image view of src.
func Image(th *Theme, src paint.ImageOp) ImageStyle {
	return ImageStyle{Src: src, Fit: widget.Cover, Position: layout.Center, Radius: th.Radius.Lg, th: th}
}

// AvatarImage returns a round image of the given size, for profile photos.
func AvatarImage(th *Theme, src paint.ImageOp, size unit.Dp) ImageStyle {
	i := Image(th, src)
	i.Width, i.Height, i.Circle = size, size, true
	return i
}

// Layout draws the image.
func (s ImageStyle) Layout(gtx layout.Context) layout.Dimensions {
	sc := &s.th.Scheme
	w := gtx.Constraints.Max.X
	if s.Width > 0 {
		w = min(w, gtx.Dp(s.Width))
	}
	isz := s.Src.Size()
	var h int
	switch {
	case s.Height > 0:
		h = gtx.Dp(s.Height)
	case s.AspectRatio > 0:
		h = int(float32(w) / s.AspectRatio)
	case isz.X > 0:
		h = w * isz.Y / isz.X
	default:
		h = w * 9 / 16
	}
	size := gtx.Constraints.Constrain(image.Pt(w, h))
	rect := image.Rectangle{Max: size}
	rr := gtx.Dp(s.Radius)
	if s.Circle {
		rr = min(size.X, size.Y) / 2
	}
	cl := rrect(rect, rr).Push(gtx.Ops)
	if isz.X == 0 {
		paint.FillShape(gtx.Ops, sc.SurfaceSunken, clip.Rect(rect).Op())
		gs := min(gtx.Dp(32), min(size.X, size.Y)/2)
		off := opOffset(gtx, image.Pt((size.X-gs)/2, (size.Y-gs)/2))
		Glyph(GlyphImage, unit.Dp(float32(gs)/gtx.Metric.PxPerDp), sc.TextSubtle)(gtx)
		off.Pop()
	} else {
		cg := gtx
		cg.Constraints = layout.Exact(size)
		widget.Image{Src: s.Src, Fit: s.Fit, Position: s.Position, Scale: 1 / gtx.Metric.PxPerDp}.Layout(cg)
	}
	cl.Pop()
	if !s.Circle {
		strokeRRect(gtx, rect, rr, float32(max(1, gtx.Dp(1))), WithAlpha(sc.Text, 0.06))
	}
	return layout.Dimensions{Size: size}
}
