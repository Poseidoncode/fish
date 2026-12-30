// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Message is one entry of a PO file.
type Message struct {
	// Context tells apart equal words with different meanings
	// (msgctxt).
	Context string
	// ID is the source text (msgid) and Plural its plural (msgid_plural).
	ID, Plural string
	// Str holds the translation; with a plural, one form for each of the
	// language's plural categories (msgstr[0], msgstr[1], ...).
	Str []string
	// Comments from translators (# ), from the source (#. ), the places
	// the text was found (#: ) and flags such as fuzzy or go-format (#, ).
	Translator, Extracted []string
	References, Flags     []string
	// Obsolete entries (#~) are kept for translators but not used.
	Obsolete bool
}

// Fuzzy reports whether a translator marked the translation as unsure;
// fuzzy translations are not used.
func (m *Message) Fuzzy() bool { return m.HasFlag("fuzzy") }

// HasFlag reports whether m has the flag f.
func (m *Message) HasFlag(f string) bool {
	for _, x := range m.Flags {
		if x == f {
			return true
		}
	}
	return false
}

// Translated reports whether m has a usable translation.
func (m *Message) Translated() bool {
	if m.Fuzzy() || m.Obsolete || len(m.Str) == 0 {
		return false
	}
	for _, s := range m.Str {
		if s == "" {
			return false
		}
	}
	return true
}

// Key identifies a message by its context and ID.
func (m *Message) Key() string { return key(m.Context, m.ID) }

func key(ctx, id string) string {
	if ctx == "" {
		return id
	}
	return ctx + "\x04" + id
}

// File is a parsed PO or POT file. Its header is the entry with an
// empty ID; Header and SetHeader read and write its fields.
type File struct {
	// HeaderComments are the comments before the header entry.
	HeaderComments []string
	header         []headerField
	Messages       []*Message
}

type headerField struct{ name, value string }

// Header returns the value of a header field, such as "Language" or
// "Plural-Forms".
func (f *File) Header(name string) string {
	for _, h := range f.header {
		if strings.EqualFold(h.name, name) {
			return h.value
		}
	}
	return ""
}

// SetHeader sets a header field, adding it at the end if new.
func (f *File) SetHeader(name, value string) {
	for i, h := range f.header {
		if strings.EqualFold(h.name, name) {
			f.header[i].value = value
			return
		}
	}
	f.header = append(f.header, headerField{name, value})
}

// Lookup returns the message with the given context and ID. It looks at
// the messages one by one; to look up many, make a map of them instead.
func (f *File) Lookup(ctx, id string) *Message {
	for _, m := range f.Messages {
		if m.Context == ctx && m.ID == id && !m.Obsolete {
			return m
		}
	}
	return nil
}

// ParsePO reads a PO or POT file.
func ParsePO(r io.Reader) (*File, error) {
	f := new(File)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4<<20)
	var (
		cur     *Message
		field   string // "ctxt", "id", "plural", "str0".."strN"
		lineNo  int
		started bool // cur has a keyword already
		comment []string
		hdr     *Message
	)
	flush := func() error {
		if cur == nil {
			return nil
		}
		if !started {
			cur = nil
			return nil
		}
		if cur.ID == "" && cur.Context == "" && !cur.Obsolete && hdr == nil {
			hdr = cur
			f.HeaderComments = comment
		} else {
			f.Messages = append(f.Messages, cur)
		}
		cur, started, field, comment = nil, false, "", nil
		return nil
	}
	appendTo := func(s string) {
		switch field {
		case "ctxt":
			cur.Context += s
		case "id":
			cur.ID += s
		case "plural":
			cur.Plural += s
		default:
			i, _ := strconv.Atoi(strings.TrimPrefix(field, "str"))
			cur.Str[i] += s
		}
	}
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if line == "" {
			if started {
				flush()
			}
			continue
		}
		obsolete := false
		if strings.HasPrefix(line, "#~") {
			obsolete = true
			line = strings.TrimSpace(strings.TrimPrefix(line, "#~"))
			if line == "" {
				continue
			}
		}
		if strings.HasPrefix(line, "#") {
			if started {
				flush()
			}
			if cur == nil {
				cur = new(Message)
			}
			switch {
			case strings.HasPrefix(line, "#."):
				cur.Extracted = append(cur.Extracted, strings.TrimSpace(line[2:]))
			case strings.HasPrefix(line, "#:"):
				cur.References = append(cur.References, strings.Fields(line[2:])...)
			case strings.HasPrefix(line, "#,"):
				for _, fl := range strings.Split(line[2:], ",") {
					if fl = strings.TrimSpace(fl); fl != "" {
						cur.Flags = append(cur.Flags, fl)
					}
				}
			case strings.HasPrefix(line, "#|"):
				// previous msgid: dropped
			default:
				t := strings.TrimPrefix(line, "#")
				t = strings.TrimPrefix(t, " ")
				cur.Translator = append(cur.Translator, t)
				comment = append(comment, t)
			}
			continue
		}
		if strings.HasPrefix(line, `"`) {
			if !started {
				return nil, fmt.Errorf("line %d: text outside an entry", lineNo)
			}
			s, err := unquote(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", lineNo, err)
			}
			appendTo(s)
			continue
		}
		kw, rest, ok := strings.Cut(line, " ")
		if !ok {
			return nil, fmt.Errorf("line %d: %q is not PO", lineNo, line)
		}
		s, err := unquote(strings.TrimSpace(rest))
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", lineNo, err)
		}
		// A new entry starts at msgctxt, or at msgid when the entry so
		// far has an ID or a translation.
		if started && (kw == "msgctxt" || (kw == "msgid" && field != "ctxt")) {
			flush()
		}
		if cur == nil {
			cur = new(Message)
		}
		if obsolete {
			cur.Obsolete = true
		}
		started = true
		switch {
		case kw == "msgctxt":
			field, cur.Context = "ctxt", s
		case kw == "msgid":
			field, cur.ID = "id", s
		case kw == "msgid_plural":
			field, cur.Plural = "plural", s
		case kw == "msgstr":
			field = "str0"
			cur.Str = append(cur.Str[:0], s)
		case strings.HasPrefix(kw, "msgstr[") && strings.HasSuffix(kw, "]"):
			i, err := strconv.Atoi(kw[len("msgstr[") : len(kw)-1])
			if err != nil || i < 0 || i > 15 {
				return nil, fmt.Errorf("line %d: bad %s", lineNo, kw)
			}
			for len(cur.Str) <= i {
				cur.Str = append(cur.Str, "")
			}
			cur.Str[i] = s
			field = "str" + strconv.Itoa(i)
		default:
			return nil, fmt.Errorf("line %d: unknown keyword %q", lineNo, kw)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	flush()
	if hdr != nil && len(hdr.Str) > 0 {
		for _, l := range strings.Split(hdr.Str[0], "\n") {
			if name, value, ok := strings.Cut(l, ":"); ok {
				f.header = append(f.header, headerField{strings.TrimSpace(name), strings.TrimSpace(value)})
			}
		}
	}
	for _, m := range f.Messages {
		if m.ID == "" && !m.Obsolete {
			return nil, errors.New("an entry has an empty msgid")
		}
		if m.Plural == "" && len(m.Str) > 1 {
			return nil, fmt.Errorf("%q has plural forms but no msgid_plural", m.ID)
		}
	}
	return f, nil
}

func unquote(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", fmt.Errorf("%q is not a quoted string", s)
	}
	var b strings.Builder
	for i := 1; i < len(s)-1; i++ {
		c := s[i]
		if c != '\\' {
			if c == '"' {
				return "", fmt.Errorf("unescaped quote in %q", s)
			}
			b.WriteByte(c)
			continue
		}
		i++
		if i >= len(s)-1 {
			return "", fmt.Errorf("%q ends with a backslash", s)
		}
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '"', '\\':
			b.WriteByte(s[i])
		case 'a':
			b.WriteByte('\a')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'v':
			b.WriteByte('\v')
		default:
			return "", fmt.Errorf("unknown escape \\%c in %q", s[i], s)
		}
	}
	return b.String(), nil
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	// Byte by byte, so text that is not valid UTF-8 survives unchanged.
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// writeString writes a keyword and its string, splitting it after each
// newline as gettext's tools do.
func writeString(w *bytes.Buffer, prefix, kw, s string) {
	parts := strings.SplitAfter(s, "\n")
	if len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) <= 1 {
		fmt.Fprintf(w, "%s%s %s\n", prefix, kw, quote(s))
		return
	}
	fmt.Fprintf(w, "%s%s \"\"\n", prefix, kw)
	for _, p := range parts {
		fmt.Fprintf(w, "%s%s\n", prefix, quote(p))
	}
}

// WriteTo writes f in PO syntax.
func (f *File) WriteTo(w io.Writer) (int64, error) {
	var b bytes.Buffer
	for _, c := range f.HeaderComments {
		if c == "" {
			b.WriteString("#\n")
		} else {
			fmt.Fprintf(&b, "# %s\n", c)
		}
	}
	var hdr strings.Builder
	for _, h := range f.header {
		fmt.Fprintf(&hdr, "%s: %s\n", h.name, h.value)
	}
	b.WriteString("msgid \"\"\n")
	writeString(&b, "", "msgstr", hdr.String())
	for _, m := range f.Messages {
		b.WriteByte('\n')
		writeMessage(&b, m)
	}
	n, err := w.Write(b.Bytes())
	return int64(n), err
}

func writeMessage(b *bytes.Buffer, m *Message) {
	for _, c := range m.Translator {
		if c == "" {
			b.WriteString("#\n")
		} else {
			fmt.Fprintf(b, "# %s\n", c)
		}
	}
	for _, c := range m.Extracted {
		fmt.Fprintf(b, "#. %s\n", c)
	}
	if len(m.References) > 0 {
		line := "#:"
		for _, r := range m.References {
			if len(line)+1+len(r) > 79 && line != "#:" {
				fmt.Fprintln(b, line)
				line = "#:"
			}
			line += " " + r
		}
		fmt.Fprintln(b, line)
	}
	if len(m.Flags) > 0 {
		fmt.Fprintf(b, "#, %s\n", strings.Join(m.Flags, ", "))
	}
	p := ""
	if m.Obsolete {
		p = "#~ "
	}
	if m.Context != "" {
		writeString(b, p, "msgctxt", m.Context)
	}
	writeString(b, p, "msgid", m.ID)
	if m.Plural != "" {
		writeString(b, p, "msgid_plural", m.Plural)
		strs := m.Str
		if len(strs) == 0 {
			strs = []string{"", ""}
		}
		for i, s := range strs {
			writeString(b, p, "msgstr["+strconv.Itoa(i)+"]", s)
		}
		return
	}
	s := ""
	if len(m.Str) > 0 {
		s = m.Str[0]
	}
	writeString(b, p, "msgstr", s)
}

// Merge updates a translation file po from a template pot, as
// msgmerge does: messages keep their translations, new messages are
// added untranslated, messages no longer in the template become
// obsolete, and references and source comments come from the template.
// A message whose ID changed only slightly is not guessed: it is added
// untranslated. nplurals is the number of plural forms for new plural
// messages.
func Merge(po, pot *File, nplurals int) *File {
	out := &File{HeaderComments: po.HeaderComments, header: append([]headerField(nil), po.header...)}
	old := map[string]*Message{}
	for _, m := range po.Messages {
		if !m.Obsolete {
			old[m.Key()] = m
		}
	}
	seen := map[string]bool{}
	for _, t := range pot.Messages {
		if t.Obsolete {
			continue
		}
		n := &Message{Context: t.Context, ID: t.ID, Plural: t.Plural, Extracted: t.Extracted, References: t.References}
		for _, fl := range t.Flags {
			if fl != "fuzzy" {
				n.Flags = append(n.Flags, fl)
			}
		}
		if o, ok := old[t.Key()]; ok {
			seen[t.Key()] = true
			n.Translator = o.Translator
			n.Str = o.Str
			if o.Fuzzy() {
				n.Flags = append(n.Flags, "fuzzy")
			}
			if (o.Plural == "") != (t.Plural == "") {
				// A message became plural or singular: keep the old text
				// for the translator, marked fuzzy.
				n.Str = resize(o.Str, t.Plural != "", nplurals)
				if !n.Fuzzy() {
					n.Flags = append(n.Flags, "fuzzy")
				}
			}
		} else {
			n.Str = resize(nil, t.Plural != "", nplurals)
		}
		out.Messages = append(out.Messages, n)
	}
	var gone []*Message
	for _, m := range po.Messages {
		if m.Obsolete || !seen[m.Key()] {
			if !m.Obsolete && !m.Translated() && !m.Fuzzy() {
				continue // nothing worth keeping
			}
			c := *m
			c.Obsolete = true
			c.References = nil
			c.Extracted = nil
			gone = append(gone, &c)
		}
	}
	sort.SliceStable(gone, func(i, j int) bool { return gone[i].Key() < gone[j].Key() })
	out.Messages = append(out.Messages, gone...)
	return out
}

func resize(s []string, plural bool, nplurals int) []string {
	n := 1
	if plural {
		n = max(nplurals, 1)
	}
	out := make([]string, n)
	copy(out, s)
	return out
}
