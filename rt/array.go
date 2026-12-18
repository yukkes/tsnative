package rt

type Array struct {
	length uint32
	items  map[uint32]Value
}

func NewArray(length uint32) *Array  { return &Array{length, make(map[uint32]Value)} }
func (a *Array) Length() uint32      { return a.length }
func (a *Array) Get(i uint32) Lookup { v, ok := a.items[i]; return Lookup{v, ok} }
func (a *Array) Set(i uint32, v Value) {
	a.items[i] = v
	// 2^32-1 is a property name outside the array index range.
	if i >= a.length && i != ^uint32(0) {
		a.length = i + 1
	}
}
