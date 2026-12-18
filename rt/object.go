package rt

import (
	"slices"
	"strconv"
)

// Object keeps aliases on one shared set of own properties.
type Object struct {
	re      *regexpState
	entries []mapEntry
	order   []string
	keys    map[string]int
	slots   []Value
	free    []int
}

func NewObject() *Object { return &Object{keys: make(map[string]int)} }
func (o *Object) Get(key string) Lookup {
	i, ok := o.keys[key]
	if !ok {
		return Lookup{}
	}
	return Lookup{o.slots[i], true}
}
func (o *Object) Set(key string, value Value) {
	i, ok := o.keys[key]
	if !ok {
		if n := len(o.free); n > 0 {
			i = o.free[n-1]
			o.free = o.free[:n-1]
		} else {
			i = len(o.slots)
			o.slots = append(o.slots, Undefined)
		}
		o.keys[key] = i
		o.order = append(o.order, key)
	}
	o.slots[i] = value
}
func (o *Object) Delete(key string) {
	if i, ok := o.keys[key]; ok {
		delete(o.keys, key)
		pos := slices.Index(o.order, key)
		o.order = slices.Delete(o.order, pos, pos+1)
		o.slots[i] = Undefined
		o.free = append(o.free, i)
	}
}

// Keys returns a snapshot independent of slot reuse and Go map order.
func (o *Object) Keys() []string {
	var indices []uint32
	var names []string
	for _, key := range o.order {
		if i, ok := index(key); ok {
			indices = append(indices, i)
		} else {
			names = append(names, key)
		}
	}
	slices.Sort(indices)
	result := make([]string, 0, len(o.order))
	for _, i := range indices {
		result = append(result, strconv.FormatUint(uint64(i), 10))
	}
	return append(result, names...)
}
