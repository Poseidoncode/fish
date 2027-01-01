// SPDX-License-Identifier: Apache-2.0

package data

import (
	"cmp"
	"context"
	"math"
	"math/bits"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
	"weak"
)

// View shows a Frame sorted, filtered and grouped. The work runs on other
// goroutines; the view keeps the last result until a new one is ready,
// and calls OnChange then. Rows appended to the frame join the view by
// themselves: at once when the view neither sorts, filters nor groups,
// otherwise a moment later.
//
// The methods other than Busy and the OnChange callback are for the
// window's goroutine.
type View struct {
	f *Frame
	// OnChange, if set, is called from another goroutine when a new
	// result or progress is ready; set it to the window's Invalidate,
	// before other goroutines append to the frame.
	OnChange func()

	mu        sync.Mutex
	req       request
	cancel    context.CancelFunc // ends the computation under way, if any
	stale     bool               // rows were appended since the last one began
	waiting   bool               // startLater is about to compute for them
	lastStart time.Time
	closed    bool

	// The last result, and what the computation under way is doing. A
	// computation stores them with mu held and only while its context
	// lives, so a later request has the last word, and a view without
	// work under way has its result.
	cur  atomic.Pointer[result]
	busy atomic.Pointer[busyState]

	// The window's copy, set by Sync.
	ui       *result
	snap     *Snapshot
	expanded map[string]bool
	vis      []int // prefix sums of visible rows per group
	visFor   *result
}

// Agg is an aggregate of a column over each group.
type Agg struct {
	Op  AggOp
	Col int
}

// AggOp is an aggregate function.
type AggOp uint8

const (
	// Sum adds the values.
	Sum AggOp = iota
	// Mean averages them.
	Mean
	// Min and Max find the smallest and largest.
	Min
	Max
)

func (o AggOp) String() string {
	return [...]string{"Sum", "Mean", "Min", "Max"}[o]
}

type request struct {
	sortCol  int
	desc     bool
	filter   Filter
	groupCol int
	aggs     []Agg
}

func (r request) identity() bool { return r.sortCol < 0 && r.filter == nil && r.groupCol < 0 }

type result struct {
	snap *Snapshot
	req  request
	// rows lists frame rows in order; nil with an identity request
	// means every row of snap in frame order.
	rows   []int32
	groups []*Group
}

type busyState struct {
	what     string
	progress atomic.Uint64 // math.Float64bits
}

// NewView returns a view of every row of f in frame order.
func NewView(f *Frame) *View {
	v := &View{f: f, req: request{sortCol: -1, groupCol: -1}, expanded: map[string]bool{}}
	v.cur.Store(&result{snap: f.Snapshot(), req: v.req})
	f.onAppend(v)
	return v
}

// Close stops the view: it no longer follows rows appended to its frame,
// and work under way stops. A view the program drops without Close is
// freed all the same; Close only makes it stop at once.
func (v *View) Close() {
	v.f.removeHook(v)
	v.mu.Lock()
	defer v.mu.Unlock()
	v.stop()
	v.stale = false
	v.closed = true
}

// Frame returns the view's frame.
func (v *View) Frame() *Frame { return v.f }

// Columns returns the frame's columns.
func (v *View) Columns() []Column { return v.f.cols }

// Sort returns the sort column, or -1, and the direction.
func (v *View) Sort() (col int, desc bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.req.sortCol, v.req.desc
}

// SetSort sorts by col, or keeps frame order for -1.
func (v *View) SetSort(col int, desc bool) {
	v.mu.Lock()
	v.req.sortCol, v.req.desc = col, desc
	v.mu.Unlock()
	v.kick()
}

// SetFilter keeps only the rows f keeps; nil keeps every row.
func (v *View) SetFilter(f Filter) {
	v.mu.Lock()
	v.req.filter = f
	v.mu.Unlock()
	v.kick()
}

// SetGroup groups rows by col, -1 for no groups, with aggregates for
// each group's header. Groups are in the order of their values, and
// start closed.
func (v *View) SetGroup(col int, aggs ...Agg) {
	v.mu.Lock()
	v.req.groupCol, v.req.aggs = col, aggs
	v.mu.Unlock()
	v.kick()
}

// Busy reports the work under way, if any.
func (v *View) Busy() (what string, progress float64, busy bool) {
	b := v.busy.Load()
	if b == nil {
		return "", 0, false
	}
	return b.what, math.Float64frombits(b.progress.Load()), true
}

// Wait blocks until no work is under way or ctx ends, for tests and
// programs without a window.
func (v *View) Wait(ctx context.Context) error {
	for {
		v.mu.Lock()
		idle := v.cancel == nil && !v.stale
		v.mu.Unlock()
		if idle {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
}

// appended runs on the appending goroutine.
func (v *View) appended() {
	v.mu.Lock()
	ident, closed := v.req.identity(), v.closed
	if !ident && !closed {
		v.stale = true
		v.startLater()
	}
	v.mu.Unlock()
	if ident && !closed {
		v.notify()
	}
}

// startLater computes again for rows appended since the last computation
// began, at most a few times a second. v.mu is held.
func (v *View) startLater() {
	if !v.stale || v.waiting || v.cancel != nil {
		return
	}
	v.waiting = true
	wait := 250*time.Millisecond - time.Since(v.lastStart)
	w := weak.Make(v) // a dropped view is freed though rows still come in
	go func() {
		time.Sleep(wait)
		v := w.Value()
		if v == nil {
			return
		}
		v.mu.Lock()
		defer v.mu.Unlock()
		v.waiting = false
		if v.stale && v.cancel == nil {
			v.start()
		}
	}()
}

// kick starts a computation of the current request, cancelling one
// under way.
func (v *View) kick() {
	v.mu.Lock()
	done := v.start()
	v.mu.Unlock()
	if done {
		v.notify()
	}
}

// start is kick with v.mu held. It reports whether the result is there
// at once.
func (v *View) start() bool {
	if v.closed {
		return false
	}
	v.stop()
	v.stale = false
	v.lastStart = time.Now()
	req, prev, snap := v.req, v.cur.Load(), v.f.Snapshot()
	if req.identity() {
		v.cur.Store(&result{snap: snap, req: req})
		return true
	}
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel
	go func() {
		res := v.compute(ctx, snap, req, prev)
		v.mu.Lock()
		if ctx.Err() != nil {
			v.mu.Unlock()
			return
		}
		v.cur.Store(res)
		v.stop()
		v.startLater()
		v.mu.Unlock()
		v.notify()
	}()
	return false
}

// stop ends the computation under way, if any. v.mu is held.
func (v *View) stop() {
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	v.busy.Store(nil)
}

func (v *View) notify() {
	if v.OnChange != nil {
		v.OnChange()
	}
}

// setBusy says what the computation of ctx does.
func (v *View) setBusy(ctx context.Context, what string) *busyState {
	b := &busyState{what: what}
	v.mu.Lock()
	live := ctx.Err() == nil
	if live {
		v.busy.Store(b)
	}
	v.mu.Unlock()
	if live {
		v.notify()
	}
	return b
}

func (b *busyState) set(p float64) { b.progress.Store(math.Float64bits(p)) }

// compute filters, sorts and groups snap. What it returns is of no use
// once ctx has ended.
func (v *View) compute(ctx context.Context, snap *Snapshot, req request, prev *result) *result {
	n := snap.Len()
	res := &result{snap: snap, req: req}
	// Rows appended since prev, with the same request: only the new rows
	// need filtering and sorting; they are merged into prev.
	if prev != nil && prev.rows != nil && prev.groups == nil && req.groupCol < 0 && sameRequest(prev.req, req) && prev.snap.Len() <= n {
		from := prev.snap.Len()
		add := v.filterRange(ctx, snap, req.filter, from, n, nil)
		if ctx.Err() != nil {
			return nil
		}
		v.sortRows(ctx, snap, add, req, nil)
		res.rows = mergeRows(prev.rows, add, func(a, b int32) int { return rowCmp(snap, req, a, b) })
		return res
	}
	var b *busyState
	if req.filter != nil {
		b = v.setBusy(ctx, "Filtering")
	} else {
		b = v.setBusy(ctx, "Sorting")
	}
	rows := v.filterRange(ctx, snap, req.filter, 0, n, b)
	if ctx.Err() != nil {
		return nil
	}
	if req.sortCol >= 0 || req.groupCol >= 0 {
		b = v.setBusy(ctx, "Sorting")
		v.sortRows(ctx, snap, rows, req, b)
		if ctx.Err() != nil {
			return nil
		}
	}
	res.rows = rows
	if req.groupCol >= 0 {
		res.groups = groups(snap, rows, req)
	}
	return res
}

func sameRequest(a, b request) bool {
	return a.sortCol == b.sortCol && a.desc == b.desc && a.groupCol == b.groupCol && sameFilter(a.filter, b.filter)
}

func sameFilter(a, b Filter) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	pa, oka := a.(*filter)
	pb, okb := b.(*filter)
	return oka && okb && pa == pb
}

// filterRange returns the rows in [from, to) that f keeps, using every
// core.
func (v *View) filterRange(ctx context.Context, snap *Snapshot, f Filter, from, to int, b *busyState) []int32 {
	n := to - from
	if f == nil {
		rows := make([]int32, n)
		for i := range rows {
			rows[i] = int32(from + i)
		}
		return rows
	}
	workers := min(runtime.GOMAXPROCS(0), max(1, n/50000))
	parts := make([][]int32, workers)
	var done atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		lo, hi := from+n*w/workers, from+n*(w+1)/workers
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out []int32
			for r := lo; r < hi; r++ {
				if (r-lo)&0xffff == 0 {
					if ctx.Err() != nil {
						return
					}
					if b != nil {
						b.set(float64(done.Add(0x10000)) / float64(n))
						if w == 0 {
							v.notify()
						}
					}
				}
				if f.Keep(snap, r) {
					out = append(out, int32(r))
				}
			}
			parts[w] = out
		}()
	}
	wg.Wait()
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	rows := make([]int32, 0, total)
	for _, p := range parts {
		rows = append(rows, p...)
	}
	return rows
}

// rowCmp orders frame rows by the group column, then the sort column,
// then frame order, so the order is total and the sort stable.
func rowCmp(snap *Snapshot, req request, a, b int32) int {
	if req.groupCol >= 0 {
		if c := snap.compare(int(a), int(b), req.groupCol); c != 0 {
			return c
		}
	}
	if req.sortCol >= 0 {
		c := snap.compare(int(a), int(b), req.sortCol)
		if req.desc && !snap.missing(int(a), int(b), req.sortCol) {
			c = -c
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(a, b)
}

// sortRows sorts rows in place: chunks in parallel, then merges.
func (v *View) sortRows(ctx context.Context, snap *Snapshot, rows []int32, req request, b *busyState) {
	less := cmpFunc(snap, req)
	n := len(rows)
	workers := min(runtime.GOMAXPROCS(0), max(1, n/100000))
	if workers == 1 {
		slices.SortFunc(rows, less)
		return
	}
	chunks := make([][]int32, workers)
	var wg sync.WaitGroup
	var sorted atomic.Int64
	for w := range workers {
		chunks[w] = rows[n*w/workers : n*(w+1)/workers]
		wg.Add(1)
		go func() {
			defer wg.Done()
			sortChunk(ctx, chunks[w], less)
			if b != nil {
				b.set(0.8 * float64(sorted.Add(1)) / float64(workers))
				v.notify()
			}
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return
	}
	// Merge pairs of chunks until one is left.
	buf := make([]int32, n)
	src, dst := rows, buf
	for len(chunks) > 1 {
		next := make([][]int32, 0, (len(chunks)+1)/2)
		off := 0
		var wg sync.WaitGroup
		for i := 0; i < len(chunks); i += 2 {
			if i+1 == len(chunks) {
				out := dst[off : off+len(chunks[i])]
				copy(out, chunks[i])
				next = append(next, out)
				off += len(out)
				continue
			}
			a, c := chunks[i], chunks[i+1]
			out := dst[off : off+len(a)+len(c)]
			off += len(out)
			next = append(next, out)
			wg.Add(1)
			go func() { defer wg.Done(); mergeInto(out, a, c, less) }()
		}
		wg.Wait()
		if ctx.Err() != nil {
			return
		}
		chunks = next
		src, dst = dst, src
	}
	if &src[0] != &rows[0] {
		copy(rows, src)
	}
	if b != nil {
		b.set(1)
	}
}

// sortChunk sorts s, checking for cancellation now and then by sorting
// in blocks first.
func sortChunk(ctx context.Context, s []int32, less func(a, b int32) int) {
	if ctx.Err() != nil {
		return
	}
	slices.SortFunc(s, less)
}

func mergeInto(out, a, b []int32, less func(x, y int32) int) {
	i, j, k := 0, 0, 0
	for i < len(a) && j < len(b) {
		if less(b[j], a[i]) < 0 {
			out[k] = b[j]
			j++
		} else {
			out[k] = a[i]
			i++
		}
		k++
	}
	k += copy(out[k:], a[i:])
	copy(out[k:], b[j:])
}

// mergeRows merges b into a, both sorted. A few rows appended to many,
// as a stream adds them, are each placed by binary search and the rows
// between copied, which takes far fewer comparisons than a merge.
func mergeRows(a, b []int32, less func(x, y int32) int) []int32 {
	out := make([]int32, len(a)+len(b))
	if len(b) > 0 && len(b)*bits.Len(uint(len(a))) < len(a) {
		gallopInto(out, a, b, less)
	} else {
		mergeInto(out, a, b, less)
	}
	return out
}

// gallopInto merges like mergeInto, rows of a before equal rows of b.
func gallopInto(out, a, b []int32, less func(x, y int32) int) {
	i, k := 0, 0
	for _, x := range b {
		j := i + sort.Search(len(a)-i, func(t int) bool { return less(x, a[i+t]) < 0 })
		k += copy(out[k:], a[i:j])
		out[k] = x
		k++
		i = j
	}
	copy(out[k:], a[i:])
}

// cmpFunc returns a comparison of frame rows specialized for the
// columns involved, for speed.
func cmpFunc(snap *Snapshot, req request) func(a, b int32) int {
	if req.groupCol < 0 && req.sortCol >= 0 {
		col, desc := req.sortCol, req.desc
		sign := 1
		if desc {
			sign = -1
		}
		switch snap.Columns()[col].Kind {
		case Float:
			fs := snap.floats[col]
			return func(a, b int32) int {
				x, y := fs[a], fs[b]
				switch {
				case x < y:
					return -sign
				case x > y:
					return sign
				case x == y:
					return cmp.Compare(a, b)
				}
				// At least one is NaN, a missing value.
				return tie(snap, col, a, b)
			}
		case Int, Time:
			is := snap.ints[col]
			return func(a, b int32) int {
				x, y := is[a], is[b]
				switch {
				case x < y:
					return -sign
				case x > y:
					return sign
				}
				return cmp.Compare(a, b)
			}
		case String:
			ss := &snap.strs[col]
			if rank := ss.ranks(); rank != nil {
				codes := ss.codes
				return func(a, b int32) int {
					x, y := rank[codes[a]], rank[codes[b]]
					switch {
					case x < y:
						return -sign
					case x > y:
						return sign
					}
					return cmp.Compare(a, b)
				}
			}
			plain := ss.plain
			return func(a, b int32) int {
				if c := strings.Compare(plain[a], plain[b]); c != 0 {
					return c * sign
				}
				return cmp.Compare(a, b)
			}
		}
	}
	return func(a, b int32) int { return rowCmp(snap, req, a, b) }
}

// tie orders NaNs (missing values) last, whatever the direction, then by
// frame row.
func tie(snap *Snapshot, col int, a, b int32) int {
	x, y := math.IsNaN(snap.floats[col][a]), math.IsNaN(snap.floats[col][b])
	switch {
	case x && !y:
		return 1
	case y && !x:
		return -1
	}
	return cmp.Compare(a, b)
}

// groups splits sorted rows into groups by the group column.
func groups(snap *Snapshot, rows []int32, req request) []*Group {
	var gs []*Group
	col := req.groupCol
	for i := 0; i < len(rows); {
		j := i + 1
		for j < len(rows) && snap.compare(int(rows[i]), int(rows[j]), col) == 0 {
			j++
		}
		g := &Group{Value: snap.Value(int(rows[i]), col), Text: snap.Text(int(rows[i]), col), Count: j - i, start: i}
		for _, a := range req.aggs {
			g.Aggregates = append(g.Aggregates, aggregate(snap, rows[i:j], a))
		}
		gs = append(gs, g)
		i = j
	}
	return gs
}

func aggregate(snap *Snapshot, rows []int32, a Agg) float64 {
	var acc float64
	n := 0
	switch a.Op {
	case Min:
		acc = math.Inf(1)
	case Max:
		acc = math.Inf(-1)
	}
	for _, r := range rows {
		x := snap.Number(int(r), a.Col)
		if math.IsNaN(x) {
			continue
		}
		n++
		switch a.Op {
		case Sum, Mean:
			acc += x
		case Min:
			acc = min(acc, x)
		case Max:
			acc = max(acc, x)
		}
	}
	if n == 0 {
		return math.NaN()
	}
	if a.Op == Mean {
		acc /= float64(n)
	}
	return acc
}

// Sync takes the newest result for the next frame. Grid calls it.
func (v *View) Sync() {
	res := v.cur.Load()
	if res.req.identity() {
		// Every row of the frame, including rows appended just now.
		if s := v.f.Snapshot(); s != res.snap {
			all := &result{snap: s, req: res.req}
			if v.cur.CompareAndSwap(res, all) {
				res = all
			} else {
				res = v.cur.Load() // a result came meanwhile
			}
		}
	}
	v.ui = res
	v.snap = res.snap
	if res.groups != nil && v.visFor != res {
		v.visFor = res
		for _, g := range res.groups {
			g.Expanded = v.expanded[g.Text]
		}
		v.layoutGroups()
	}
}

func (v *View) layoutGroups() {
	gs := v.ui.groups
	v.vis = v.vis[:0]
	total := 0
	for _, g := range gs {
		v.vis = append(v.vis, total)
		total++
		if g.Expanded {
			total += g.Count
		}
	}
	v.vis = append(v.vis, total)
}

func (v *View) state() *result {
	if v.ui == nil {
		v.Sync()
	}
	return v.ui
}

// Len returns the number of rows to show: data rows, and group headers
// with the rows of open groups when grouping.
func (v *View) Len() int {
	r := v.state()
	if r.groups != nil {
		return v.vis[len(v.vis)-1]
	}
	if r.rows == nil {
		return r.snap.Len()
	}
	return len(r.rows)
}

// Count returns the number of data rows that pass the filter.
func (v *View) Count() int {
	r := v.state()
	if r.rows == nil {
		return r.snap.Len()
	}
	return len(r.rows)
}

// Groups returns the groups of the last result, or nil.
func (v *View) Groups() []*Group { return v.state().groups }

// locate returns the group of visible row i and the frame row, or -1 for
// the group's header.
func (v *View) locate(i int) (g int, frameRow int) {
	r := v.state()
	if r.groups == nil {
		if r.rows == nil {
			return -1, i
		}
		return -1, int(r.rows[i])
	}
	g, _ = slices.BinarySearch(v.vis[:len(v.vis)-1], i+1)
	g--
	off := i - v.vis[g]
	if off == 0 {
		return g, -1
	}
	return g, int(r.rows[r.groups[g].start+off-1])
}

// Row describes visible row i.
func (v *View) Row(i int) Row {
	g, fr := v.locate(i)
	if fr < 0 {
		return Row{Kind: GroupRow, Key: -int64(g) - 1, Group: v.ui.groups[g]}
	}
	return Row{Kind: DataRow, Key: int64(fr)}
}

// FrameRow returns the frame row of visible row i, or -1 for a header.
func (v *View) FrameRow(i int) int {
	_, fr := v.locate(i)
	return fr
}

// AppendText appends the text of a cell of visible row i.
func (v *View) AppendText(dst []byte, i, col int) []byte {
	fr := v.FrameRow(i)
	if fr < 0 {
		return dst
	}
	return v.snap.AppendText(dst, fr, col)
}

// Toggle opens or closes the group whose header is visible row i.
func (v *View) Toggle(i int) {
	g, fr := v.locate(i)
	if g < 0 || fr >= 0 {
		return
	}
	gr := v.ui.groups[g]
	gr.Expanded = !gr.Expanded
	v.expanded[gr.Text] = gr.Expanded
	v.layoutGroups()
}

// ExpandAll opens or closes every group.
func (v *View) ExpandAll(open bool) {
	for _, g := range v.state().groups {
		g.Expanded = open
		v.expanded[g.Text] = open
	}
	if v.ui.groups != nil {
		v.layoutGroups()
	}
}

// Index returns the visible row showing frame row key, or -1. It takes
// time proportional to the rows, so a grid calls it only when the
// selection must be found again.
func (v *View) Index(key int64) int {
	for i, n := 0, v.Len(); i < n; i++ {
		if r := v.Row(i); r.Kind == DataRow && r.Key == key {
			return i
		}
	}
	return -1
}

// GroupHeader returns the text of a group's header: the value, the
// number of rows and the aggregates, using the columns' formats.
func (v *View) GroupHeader(g *Group) string {
	var b []byte
	b = append(b, g.Text...)
	if g.Text == "" {
		b = append(b, "—"...)
	}
	b = append(b, " · "...)
	b = appendGrouped(b, strconv.AppendInt(nil, int64(g.Count), 10))
	if g.Count == 1 {
		b = append(b, " row"...)
	} else {
		b = append(b, " rows"...)
	}
	r := v.state()
	for k, a := range r.req.aggs {
		if k >= len(g.Aggregates) {
			break
		}
		c := v.f.cols[a.Col]
		b = append(b, " · "...)
		b = append(b, a.Op.String()...)
		b = append(b, ' ')
		b = append(b, c.Name...)
		b = append(b, ' ')
		val := Value{Kind: Float, Float: g.Aggregates[k]}
		if c.Formatter != nil {
			b = c.Formatter(b, val)
		} else {
			b = Fixed(2)(b, val)
		}
	}
	return string(b)
}

// Filter keeps or drops rows of a view.
type Filter interface {
	Keep(s *Snapshot, row int) bool
}

type filter struct {
	keep func(s *Snapshot, row int) bool
}

func (f *filter) Keep(s *Snapshot, row int) bool { return f.keep(s, row) }

// Func returns a filter that keeps the rows keep reports true for. It is
// called from several goroutines at once.
func Func(keep func(s *Snapshot, row int) bool) Filter { return &filter{keep} }

// Contains keeps rows where the text of one of cols (every column if
// none) contains text, ignoring case.
func Contains(text string, cols ...int) Filter {
	needle := strings.ToLower(text)
	ascii := isASCII(needle)
	return &filter{func(s *Snapshot, row int) bool {
		cs := cols
		if len(cs) == 0 {
			cs = allCols(len(s.f.cols))
		}
		for _, c := range cs {
			var hay string
			if s.f.cols[c].Kind == String && s.f.cols[c].Formatter == nil {
				hay = s.strs[c].at(row)
			} else {
				hay = s.Text(row, c)
			}
			if ascii && containsFoldASCII(hay, needle) || !ascii && strings.Contains(strings.ToLower(hay), needle) {
				return true
			}
		}
		return false
	}}
}

var allColsCache sync.Map

func allCols(n int) []int {
	if v, ok := allColsCache.Load(n); ok {
		return v.([]int)
	}
	cs := make([]int, n)
	for i := range cs {
		cs[i] = i
	}
	allColsCache.Store(n, cs)
	return cs
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// containsFoldASCII reports whether hay contains the lowercase ASCII
// needle, ignoring ASCII case in hay.
func containsFoldASCII(hay, needle string) bool {
	if needle == "" {
		return true
	}
	n := len(needle)
	first := needle[0]
	for i := 0; i+n <= len(hay); i++ {
		c := hay[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != first {
			continue
		}
		j := 1
		for ; j < n; j++ {
			d := hay[i+j]
			if 'A' <= d && d <= 'Z' {
				d += 'a' - 'A'
			}
			if d != needle[j] {
				break
			}
		}
		if j == n {
			return true
		}
	}
	return false
}

// Equals keeps rows whose text in col is exactly text.
func Equals(col int, text string) Filter {
	return &filter{func(s *Snapshot, row int) bool { return s.Text(row, col) == text }}
}

// Between keeps rows whose number in col is between lo and hi,
// inclusive.
func Between(col int, lo, hi float64) Filter {
	return &filter{func(s *Snapshot, row int) bool {
		x := s.Number(row, col)
		return x >= lo && x <= hi
	}}
}

// And keeps rows that every filter keeps.
func And(fs ...Filter) Filter {
	return &filter{func(s *Snapshot, row int) bool {
		for _, f := range fs {
			if !f.Keep(s, row) {
				return false
			}
		}
		return true
	}}
}

// Or keeps rows that any filter keeps.
func Or(fs ...Filter) Filter {
	return &filter{func(s *Snapshot, row int) bool {
		for _, f := range fs {
			if f.Keep(s, row) {
				return true
			}
		}
		return false
	}}
}
