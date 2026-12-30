// SPDX-License-Identifier: Apache-2.0

package data

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"weak"
)

// Kind is the type of a column's values.
type Kind uint8

const (
	// Int columns hold int64 values.
	Int Kind = iota
	// Float columns hold float64 values; NaN is a missing value.
	Float
	// String columns hold text.
	String
	// Time columns hold instants, stored as Unix nanoseconds.
	Time
)

func (k Kind) String() string {
	switch k {
	case Int:
		return "int"
	case Float:
		return "float"
	case String:
		return "string"
	case Time:
		return "time"
	}
	return "kind(" + strconv.Itoa(int(k)) + ")"
}

// Column describes one column of a Frame: its name, kind and how its
// values are shown.
type Column struct {
	Name string
	Kind Kind
	// Formatter turns a value into the text the grid and CSV export
	// show; nil uses the kind's default.
	Formatter func(dst []byte, v Value) []byte
	// Width and Weight size the column in a Grid, as in fish.TableColumn.
	Width  float32
	Weight float32
	// End aligns the column's cells to the end; numbers default to it.
	End bool
}

// Col returns a column description.
func Col(name string, kind Kind) Column {
	return Column{Name: name, Kind: kind, End: kind == Int || kind == Float}
}

// Format returns c with a formatter.
func (c Column) Format(f func(dst []byte, v Value) []byte) Column {
	c.Formatter = f
	return c
}

// Sized returns c with a fixed width in dp.
func (c Column) Sized(width float32) Column {
	c.Width = width
	return c
}

// Weighted returns c with a share of the remaining width.
func (c Column) Weighted(weight float32) Column {
	c.Weight = weight
	return c
}

// Value is one cell: the field that matches the column's kind is set.
type Value struct {
	Kind  Kind
	Int   int64
	Float float64
	Str   string
}

// Time returns the instant of a Time value.
func (v Value) Time() time.Time { return time.Unix(0, v.Int) }

// Fixed formats numbers with n decimals and thousands separators.
func Fixed(n int) func(dst []byte, v Value) []byte {
	return func(dst []byte, v Value) []byte {
		f := v.Float
		if v.Kind == Int {
			f = float64(v.Int)
		}
		if math.IsNaN(f) {
			return dst
		}
		return appendGrouped(dst, strconv.AppendFloat(nil, f, 'f', n, 64))
	}
}

// TimeLayout formats Time values with a time.Format layout, in loc
// (nil for UTC).
func TimeLayout(layout string, loc *time.Location) func(dst []byte, v Value) []byte {
	if loc == nil {
		loc = time.UTC
	}
	return func(dst []byte, v Value) []byte {
		return time.Unix(0, v.Int).In(loc).AppendFormat(dst, layout)
	}
}

// appendGrouped appends a decimal number with commas between thousands.
func appendGrouped(dst, num []byte) []byte {
	neg := len(num) > 0 && num[0] == '-'
	if neg {
		dst = append(dst, '-')
		num = num[1:]
	}
	intPart := len(num)
	for i, c := range num {
		if c == '.' {
			intPart = i
			break
		}
	}
	for i := 0; i < intPart; i++ {
		if i > 0 && (intPart-i)%3 == 0 {
			dst = append(dst, ',')
		}
		dst = append(dst, num[i])
	}
	return append(dst, num[intPart:]...)
}

// AppendText appends the default text of v.
func AppendText(dst []byte, v Value) []byte {
	switch v.Kind {
	case Int:
		return appendGrouped(dst, strconv.AppendInt(nil, v.Int, 10))
	case Float:
		if math.IsNaN(v.Float) {
			return dst
		}
		return strconv.AppendFloat(dst, v.Float, 'g', -1, 64)
	case Time:
		return time.Unix(0, v.Int).UTC().AppendFormat(dst, time.DateTime)
	}
	return append(dst, v.Str...)
}

// Frame is a table of rows stored by column. Any goroutine may append
// rows while others read: readers see a consistent snapshot of the rows
// that were complete when they took it. Rows are never changed or
// removed once appended, which is what keeps reading cheap.
type Frame struct {
	cols []Column

	mu      sync.Mutex // serializes appends
	n       atomic.Int64
	ints    [][]int64   // per column, Int and Time
	floats  [][]float64 // per column, Float
	strs    []strCol    // per column, String
	snap    atomic.Pointer[Snapshot]
	version atomic.Uint64
	// hooks are the views told after rows are appended. They are held
	// weakly, so a view the program drops is freed, and dropped from
	// the list at the next append.
	hooks atomic.Pointer[[]weak.Pointer[View]]
}

// NewFrame returns an empty frame with these columns.
func NewFrame(cols ...Column) *Frame {
	f := &Frame{cols: cols}
	f.ints = make([][]int64, len(cols))
	f.floats = make([][]float64, len(cols))
	f.strs = make([]strCol, len(cols))
	f.mu.Lock()
	f.publish()
	f.mu.Unlock()
	return f
}

// Columns returns the frame's columns.
func (f *Frame) Columns() []Column { return f.cols }

// Len returns the number of rows.
func (f *Frame) Len() int { return int(f.n.Load()) }

// Version changes each time rows are appended.
func (f *Frame) Version() uint64 { return f.version.Load() }

// Grow makes room for n more rows, to avoid copying while appending a
// known number of rows.
func (f *Frame) Grow(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, c := range f.cols {
		switch c.Kind {
		case Int, Time:
			f.ints[i] = grow(f.ints[i], n)
		case Float:
			f.floats[i] = grow(f.floats[i], n)
		case String:
			f.strs[i].grow(n)
		}
	}
}

func grow[T any](s []T, n int) []T {
	if cap(s)-len(s) >= n {
		return s
	}
	t := make([]T, len(s), len(s)+n)
	copy(t, s)
	return t
}

// Append adds one row. Values come in column order: int64 (or int) for
// Int, float64 for Float, string for String, time.Time for Time. It
// panics on a wrong number or type of values.
func (f *Frame) Append(values ...any) {
	if len(values) != len(f.cols) {
		panic(fmt.Sprintf("data: Append got %d values for %d columns", len(values), len(f.cols)))
	}
	f.mu.Lock()
	for i, c := range f.cols {
		v := values[i]
		switch c.Kind {
		case Int:
			switch x := v.(type) {
			case int64:
				f.ints[i] = append(f.ints[i], x)
			case int:
				f.ints[i] = append(f.ints[i], int64(x))
			default:
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q wants int64, got %T", c.Name, v))
			}
		case Time:
			x, ok := v.(time.Time)
			if !ok {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q wants time.Time, got %T", c.Name, v))
			}
			f.ints[i] = append(f.ints[i], x.UnixNano())
		case Float:
			switch x := v.(type) {
			case float64:
				f.floats[i] = append(f.floats[i], x)
			case int:
				f.floats[i] = append(f.floats[i], float64(x))
			default:
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q wants float64, got %T", c.Name, v))
			}
		case String:
			x, ok := v.(string)
			if !ok {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q wants string, got %T", c.Name, v))
			}
			f.strs[i].add(x)
		}
	}
	f.n.Add(1)
	f.version.Add(1)
	f.mu.Unlock()
	f.changed()
}

// AppendColumns adds rows given column by column: each argument is a
// []int64, []float64, []string or []time.Time for its column, all of
// the same length. It is the fast way to load many rows.
func (f *Frame) AppendColumns(cols ...any) {
	if len(cols) != len(f.cols) {
		panic(fmt.Sprintf("data: AppendColumns got %d columns for %d", len(cols), len(f.cols)))
	}
	n := -1
	f.mu.Lock()
	for i, c := range f.cols {
		var l int
		switch x := cols[i].(type) {
		case []int64:
			if c.Kind != Int {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q is %v, got []int64", c.Name, c.Kind))
			}
			f.ints[i] = append(f.ints[i], x...)
			l = len(x)
		case []time.Time:
			if c.Kind != Time {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q is %v, got []time.Time", c.Name, c.Kind))
			}
			for _, t := range x {
				f.ints[i] = append(f.ints[i], t.UnixNano())
			}
			l = len(x)
		case []float64:
			if c.Kind != Float {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q is %v, got []float64", c.Name, c.Kind))
			}
			f.floats[i] = append(f.floats[i], x...)
			l = len(x)
		case []string:
			if c.Kind != String {
				f.mu.Unlock()
				panic(fmt.Sprintf("data: column %q is %v, got []string", c.Name, c.Kind))
			}
			for _, v := range x {
				f.strs[i].add(v)
			}
			l = len(x)
		default:
			f.mu.Unlock()
			panic(fmt.Sprintf("data: column %q: unsupported %T", c.Name, cols[i]))
		}
		if n >= 0 && l != n {
			f.mu.Unlock()
			panic("data: AppendColumns got columns of different lengths")
		}
		n = l
	}
	f.n.Add(int64(n))
	f.version.Add(1)
	f.mu.Unlock()
	f.changed()
}

// publish stores a snapshot of the current rows; f.mu is held.
func (f *Frame) publish() {
	s := &Snapshot{f: f, n: int(f.n.Load())}
	s.ints = make([][]int64, len(f.cols))
	s.floats = make([][]float64, len(f.cols))
	s.strs = make([]strSnap, len(f.cols))
	for i := range f.cols {
		s.ints[i] = f.ints[i][:len(f.ints[i]):len(f.ints[i])]
		s.floats[i] = f.floats[i][:len(f.floats[i]):len(f.floats[i])]
		s.strs[i] = f.strs[i].snap()
	}
	f.snap.Store(s)
}

func (f *Frame) changed() {
	if hs := f.hooks.Load(); hs != nil {
		gone := false
		for _, h := range *hs {
			if v := h.Value(); v != nil {
				v.appended()
			} else {
				gone = true
			}
		}
		if gone {
			f.removeHook(nil)
		}
	}
}

func (f *Frame) onAppend(v *View) {
	for {
		old := f.hooks.Load()
		var hs []weak.Pointer[View]
		if old != nil {
			hs = append(hs, *old...)
		}
		hs = append(hs, weak.Make(v))
		if f.hooks.CompareAndSwap(old, &hs) {
			return
		}
	}
}

// removeHook drops v's hook, and those of views already freed.
func (f *Frame) removeHook(v *View) {
	for {
		old := f.hooks.Load()
		if old == nil {
			return
		}
		var hs []weak.Pointer[View]
		for _, h := range *old {
			if w := h.Value(); w != nil && w != v {
				hs = append(hs, h)
			}
		}
		if f.hooks.CompareAndSwap(old, &hs) {
			return
		}
	}
}

// Snapshot returns the rows appended so far. It never changes, and
// reading it needs no lock.
func (f *Frame) Snapshot() *Snapshot {
	if s := f.snap.Load(); s.n == int(f.n.Load()) {
		return s
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if s := f.snap.Load(); s.n == int(f.n.Load()) {
		return s
	}
	f.publish()
	return f.snap.Load()
}

// Snapshot is a frame's rows at one moment.
type Snapshot struct {
	f      *Frame
	n      int
	ints   [][]int64
	floats [][]float64
	strs   []strSnap
}

// Len returns the number of rows.
func (s *Snapshot) Len() int { return s.n }

// Columns returns the columns.
func (s *Snapshot) Columns() []Column { return s.f.cols }

// Int returns an Int or Time value.
func (s *Snapshot) Int(row, col int) int64 { return s.ints[col][row] }

// Float returns a Float value.
func (s *Snapshot) Float(row, col int) float64 { return s.floats[col][row] }

// Str returns a String value.
func (s *Snapshot) Str(row, col int) string { return s.strs[col].at(row) }

// Number returns the value of a numeric or Time column as a float64.
func (s *Snapshot) Number(row, col int) float64 {
	switch s.f.cols[col].Kind {
	case Float:
		return s.floats[col][row]
	case Int, Time:
		return float64(s.ints[col][row])
	}
	return math.NaN()
}

// Value returns a cell.
func (s *Snapshot) Value(row, col int) Value {
	k := s.f.cols[col].Kind
	v := Value{Kind: k}
	switch k {
	case Int, Time:
		v.Int = s.ints[col][row]
	case Float:
		v.Float = s.floats[col][row]
	case String:
		v.Str = s.strs[col].at(row)
	}
	return v
}

// AppendText appends the cell's text, formatted as its column says.
func (s *Snapshot) AppendText(dst []byte, row, col int) []byte {
	c := &s.f.cols[col]
	if c.Kind == String && c.Formatter == nil {
		return append(dst, s.strs[col].at(row)...)
	}
	v := s.Value(row, col)
	if c.Formatter != nil {
		return c.Formatter(dst, v)
	}
	return AppendText(dst, v)
}

// Text returns the cell's text.
func (s *Snapshot) Text(row, col int) string {
	if c := &s.f.cols[col]; c.Kind == String && c.Formatter == nil {
		return s.strs[col].at(row)
	}
	return string(s.AppendText(nil, row, col))
}

// compare orders rows a and b by column col: -1, 0 or 1. Missing floats
// sort last.
func (s *Snapshot) compare(a, b, col int) int {
	switch s.f.cols[col].Kind {
	case Int, Time:
		x, y := s.ints[col][a], s.ints[col][b]
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	case Float:
		x, y := s.floats[col][a], s.floats[col][b]
		xn, yn := math.IsNaN(x), math.IsNaN(y)
		switch {
		case xn && yn:
			return 0
		case xn:
			return 1
		case yn:
			return -1
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	sc := &s.strs[col]
	if sc.codes != nil && sc.codes[a] == sc.codes[b] {
		return 0
	}
	x, y := sc.at(a), sc.at(b)
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

// missing reports whether row a or b has a missing (NaN) value in a
// Float column; missing values sort last in both directions.
func (s *Snapshot) missing(a, b, col int) bool {
	if s.f.cols[col].Kind != Float {
		return false
	}
	return math.IsNaN(s.floats[col][a]) || math.IsNaN(s.floats[col][b])
}

// dictLimit is the most distinct values a String column keeps in a
// dictionary. Most columns of data applications repeat a few values:
// categories, names, states. They are stored as a 4-byte code per row,
// which leaves the garbage collector one small slice of strings to scan
// instead of one string per row; that keeps frames smooth while it
// runs. A column with more distinct values stores its strings directly.
const dictLimit = 1 << 16

// strCol is a String column: codes into a dictionary, or plain strings.
type strCol struct {
	codes []uint32
	dict  []string
	index map[string]uint32
	plain []string
	// isPlain is set once the dictionary grew too large.
	isPlain bool
}

func (c *strCol) grow(n int) {
	if c.isPlain {
		c.plain = grow(c.plain, n)
	} else {
		c.codes = grow(c.codes, n)
	}
}

func (c *strCol) add(v string) {
	if c.isPlain {
		c.plain = append(c.plain, v)
		return
	}
	if c.index == nil {
		c.index = map[string]uint32{}
	}
	code, ok := c.index[v]
	if !ok {
		if len(c.dict) >= dictLimit {
			// Too many distinct values: store strings directly. Old
			// snapshots keep the codes they took.
			plain := make([]string, len(c.codes), max(cap(c.codes), len(c.codes)+1))
			for i, k := range c.codes {
				plain[i] = c.dict[k]
			}
			c.plain, c.codes, c.dict, c.index, c.isPlain = plain, nil, nil, nil, true
			c.plain = append(c.plain, v)
			return
		}
		code = uint32(len(c.dict))
		c.dict = append(c.dict, v)
		c.index[v] = code
	}
	c.codes = append(c.codes, code)
}

func (c *strCol) snap() strSnap {
	if c.isPlain {
		return strSnap{plain: c.plain[:len(c.plain):len(c.plain)]}
	}
	return strSnap{codes: c.codes[:len(c.codes):len(c.codes)], dict: c.dict[:len(c.dict):len(c.dict)]}
}

// strSnap is a String column in a Snapshot.
type strSnap struct {
	codes []uint32
	dict  []string
	plain []string
}

func (s *strSnap) at(row int) string {
	if s.codes != nil {
		return s.dict[s.codes[row]]
	}
	return s.plain[row]
}

// ranks returns, for a dictionary column, each code's position in the
// sorted order of the values, so rows sort by comparing integers.
func (s *strSnap) ranks() []uint32 {
	if s.codes == nil {
		return nil
	}
	order := make([]uint32, len(s.dict))
	for i := range order {
		order[i] = uint32(i)
	}
	slices.SortFunc(order, func(a, b uint32) int { return strings.Compare(s.dict[a], s.dict[b]) })
	r := make([]uint32, len(s.dict))
	for pos, code := range order {
		r[code] = uint32(pos)
	}
	return r
}
