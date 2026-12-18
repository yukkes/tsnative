package rt

import "math"

// Keep insertion order separate from the object's own properties.
// The compact linear representation also handles NaN without hashing it.
type mapEntry struct{ key, value Value }

func NewMap() Value { return Plain() }
func mapIndex(m, k Value) int {
	for i, e := range m.object.entries {
		if e.key == k || (k.kind == NumberKind && e.key.kind == NumberKind && math.IsNaN(k.number) && math.IsNaN(e.key.number)) {
			return i
		}
	}
	return -1
}
func MapSize(m Value) Value { return Number(float64(len(m.object.entries))) }
func MapGet(m, k Value) Value {
	if i := mapIndex(m, k); i >= 0 {
		return m.object.entries[i].value
	}
	return Undefined
}
func MapHas(m, k Value) Value { return Boolean(mapIndex(m, k) >= 0) }
func MapSet(m, k, v Value) Value {
	if i := mapIndex(m, k); i >= 0 {
		m.object.entries[i].value = v
	} else {
		if k.kind == NumberKind && k.number == 0 {
			k = Number(0)
		}
		m.object.entries = append(m.object.entries, mapEntry{k, v})
	}
	return m
}
func MapDelete(m, k Value) Value {
	i := mapIndex(m, k)
	if i < 0 {
		return Boolean(false)
	}
	entries := m.object.entries
	copy(entries[i:], entries[i+1:])
	entries[len(entries)-1] = mapEntry{}
	m.object.entries = entries[:len(entries)-1]
	return Boolean(true)
}
