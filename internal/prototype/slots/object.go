package slots

import "github.com/yukkes/tsnative/rt"

type Object struct {
	values []rt.Value
	keys   map[string]int
}

func New() *Object               { return &Object{[]rt.Value{rt.Undefined}, map[string]int{"x": 0}} }
func (o *Object) Read() rt.Value { return o.values[0] }
func (o *Object) Write(s string) { o.values[0] = rt.String(s) }
func (o *Object) Get(k string) rt.Value {
	if i, ok := o.keys[k]; ok {
		return o.values[i]
	}
	return rt.Undefined
}
func (o *Object) Set(k string, v rt.Value) {
	if i, ok := o.keys[k]; ok {
		o.values[i] = v
		return
	}
	panic("unknown prototype field")
}
