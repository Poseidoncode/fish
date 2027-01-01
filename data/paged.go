// SPDX-License-Identifier: Apache-2.0

package data

import (
	"context"
	"sync"
	"time"
)

// Source is data too large or too slow to load at once, such as a
// database table or a web API, read a page of rows at a time.
type Source interface {
	Columns() []Column
	// Len returns the number of rows.
	Len(ctx context.Context) (int, error)
	// Load returns the cell texts of rows [offset, offset+limit), fewer
	// at the end. It is called from other goroutines, several at once.
	Load(ctx context.Context, offset, limit int) ([][]string, error)
}

// SortedSource is a Source that sorts on its side, as a database does
// with ORDER BY. Paged sorts by a column's header only with one.
type SortedSource interface {
	Source
	LoadSorted(ctx context.Context, offset, limit, col int, desc bool) ([][]string, error)
}

// Paged is a Model of a Source: it loads the pages of rows in view and
// around them in the background, and keeps the most recent pages. Rows
// not loaded yet show as LoadingRow.
type Paged struct {
	src Source
	// PageSize is the number of rows loaded at once; 200 if zero.
	PageSize int
	// MaxPages is the number of pages kept; 50 if zero.
	MaxPages int
	// OnChange, if set, is called from other goroutines when rows
	// arrive, or their number once the program has asked for it. Set it
	// to the window's Invalidate before the model is used.
	OnChange func()

	mu    sync.Mutex
	n     int
	known bool
	err   error
	// asked is whether the program has read what a count changes. Until
	// then the count that NewPaged starts must leave OnChange alone: the
	// program sets it meanwhile.
	asked   bool
	pages   map[int][][]string
	used    map[int]uint64
	loading map[int]bool
	// failed holds when each page that failed may be asked for again.
	failed  map[int]time.Time
	clock   uint64
	gen     int
	sortCol int
	desc    bool
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewPaged returns a model of src and starts counting its rows.
func NewPaged(src Source) *Paged {
	p := &Paged{src: src, sortCol: -1}
	p.reset(false)
	return p
}

// reset forgets the pages and counts the rows again. If sameRows, only
// their order changed, and the number known so far stays meanwhile.
func (p *Paged) reset(sameRows bool) {
	p.mu.Lock()
	if p.cancel != nil {
		p.cancel()
	}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.pages, p.used, p.loading = map[int][][]string{}, map[int]uint64{}, map[int]bool{}
	p.failed = map[int]time.Time{}
	p.gen++
	gen, ctx := p.gen, p.ctx
	p.known, p.err = p.known && sameRows, nil
	p.mu.Unlock()
	go func() {
		n, err := p.src.Len(ctx)
		p.mu.Lock()
		if gen == p.gen {
			p.n, p.known, p.err = n, err == nil, err
		}
		asked := p.asked
		p.mu.Unlock()
		if asked {
			p.notify()
		}
	}()
}

// Reload forgets every page and counts the rows again, after the source
// changed.
func (p *Paged) Reload() { p.reset(false) }

// Err returns the last error of the source, if any, until pages load
// again.
func (p *Paged) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = true
	return p.err
}

func (p *Paged) notify() {
	if p.OnChange != nil {
		p.OnChange()
	}
}

func (p *Paged) pageSize() int {
	if p.PageSize > 0 {
		return p.PageSize
	}
	return 200
}

// Columns returns the source's columns.
func (p *Paged) Columns() []Column { return p.src.Columns() }

// Len returns the number of rows, 0 until the source has counted them.
func (p *Paged) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = true
	return p.n
}

// Row describes row i.
func (p *Paged) Row(i int) Row {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.pages[i/p.pageSize()]; ok {
		return Row{Kind: DataRow, Key: int64(i)}
	}
	return Row{Kind: LoadingRow, Key: int64(i)}
}

// AppendText appends a cell of a loaded row.
func (p *Paged) AppendText(dst []byte, i, col int) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	ps := p.pageSize()
	pg, ok := p.pages[i/ps]
	if !ok {
		return dst
	}
	p.clock++
	p.used[i/ps] = p.clock
	if r := i % ps; r < len(pg) && col < len(pg[r]) {
		return append(dst, pg[r][col]...)
	}
	return dst
}

// retryAfter is how long Paged waits before loading a failed page again.
const retryAfter = 2 * time.Second

// Want loads the pages of rows first to last, and one page on each side.
func (p *Paged) Want(first, last int) {
	ps := p.pageSize()
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.known {
		return
	}
	for pg := max(0, first/ps-1); pg <= min((p.n-1)/ps, last/ps+1); pg++ {
		if _, ok := p.pages[pg]; ok || p.loading[pg] {
			continue
		}
		if at, ok := p.failed[pg]; ok && time.Now().Before(at) {
			continue
		}
		p.loading[pg] = true
		gen, ctx, col, desc := p.gen, p.ctx, p.sortCol, p.desc
		go p.load(ctx, gen, pg, col, desc)
	}
}

func (p *Paged) load(ctx context.Context, gen, pg, col int, desc bool) {
	ps := p.pageSize()
	var rows [][]string
	var err error
	if s, ok := p.src.(SortedSource); ok && col >= 0 {
		rows, err = s.LoadSorted(ctx, pg*ps, ps, col, desc)
	} else {
		rows, err = p.src.Load(ctx, pg*ps, ps)
	}
	p.mu.Lock()
	if gen != p.gen {
		p.mu.Unlock()
		return
	}
	delete(p.loading, pg)
	if err != nil {
		if ctx.Err() == nil {
			p.err = err
			// Wait before asking for the page again, or every frame
			// would ask while the source keeps failing.
			p.failed[pg] = time.Now().Add(retryAfter)
		}
	} else {
		delete(p.failed, pg)
		if len(p.failed) == 0 {
			p.err = nil // the source works again
		}
		p.pages[pg] = rows
		p.clock++
		p.used[pg] = p.clock
		p.evict()
	}
	p.mu.Unlock()
	p.notify()
}

// evict drops the least recently used pages over MaxPages; p.mu is held.
func (p *Paged) evict() {
	limit := p.MaxPages
	if limit <= 0 {
		limit = 50
	}
	for len(p.pages) > limit {
		oldest, at := -1, ^uint64(0)
		for pg, t := range p.used {
			if t < at {
				oldest, at = pg, t
			}
		}
		delete(p.pages, oldest)
		delete(p.used, oldest)
	}
}

// Busy reports pages being loaded.
func (p *Paged) Busy() (string, float64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = true
	if !p.known && p.err == nil {
		return "Counting", -1, true
	}
	if len(p.loading) > 0 {
		return "Loading", -1, true
	}
	return "", 0, false
}

// Sort returns the sort column, or -1, and the direction.
func (p *Paged) Sort() (int, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sortCol, p.desc
}

// SetSort sorts on the source's side, if it is a SortedSource, and
// loads the rows again.
func (p *Paged) SetSort(col int, desc bool) {
	if _, ok := p.src.(SortedSource); !ok {
		return
	}
	p.mu.Lock()
	p.sortCol, p.desc = col, desc
	p.mu.Unlock()
	p.reset(true)
}
