package rt

// Object keeps aliases on one shared set of own properties.
type Object struct {
	keys  map[string]int
	slots []Value
	free  []int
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
	}
	o.slots[i] = value
}
func (o *Object) Delete(key string) {
	if i, ok := o.keys[key]; ok {
		delete(o.keys, key)
		o.slots[i] = Undefined
		o.free = append(o.free, i)
	}
}
