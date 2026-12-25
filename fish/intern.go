// SPDX-License-Identifier: Apache-2.0

package fish

import "time"

// interned maps composite keys, such as a struct of a pointer and a
// string, to stable pointers. A pointer makes an interface key that costs
// no allocation, where the struct itself would be allocated each frame.
// Keys that are no longer used are forgotten after a while.
type interned[K comparable] struct {
	cur, old map[K]*K
	since    time.Time // when cur was started
}

func (m *interned[K]) get(now time.Time, k K) *K {
	if p, ok := m.cur[k]; ok {
		return p
	}
	if len(m.cur) >= 64 && now.Sub(m.since) >= time.Minute {
		m.old, m.cur = m.cur, nil
	}
	if m.cur == nil {
		m.cur = make(map[K]*K)
		m.since = now
	}
	p, ok := m.old[k]
	if !ok {
		p = new(K)
		*p = k
	}
	m.cur[k] = p
	return p
}
