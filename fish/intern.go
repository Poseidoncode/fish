// SPDX-License-Identifier: Apache-2.0

package fish

// interned maps composite keys, such as a struct of a pointer and a
// string, to stable pointers. A pointer makes an interface key that costs
// no allocation, where the struct itself would be allocated each frame.
type interned[K comparable] map[K]*K

func (m *interned[K]) get(k K) *K {
	if p, ok := (*m)[k]; ok {
		return p
	}
	if *m == nil {
		*m = make(interned[K])
	}
	p := new(K)
	*p = k
	(*m)[k] = p
	return p
}
