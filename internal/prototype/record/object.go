package record

import "github.com/yukkes/tsnative/rt"

type Object struct {
	x        string
	override rt.Value
	dynamic  bool
}

func New() *Object { return &Object{dynamic: true} }
func (o *Object) Read() rt.Value {
	if o.dynamic {
		return o.override
	}
	return rt.String(o.x)
}
func (o *Object) Write(s string) { o.x = s; o.override = rt.Undefined; o.dynamic = false }
func (o *Object) Get(k string) rt.Value {
	if k == "x" {
		return o.Read()
	}
	return rt.Undefined
}
func (o *Object) Set(k string, v rt.Value) {
	if k != "x" {
		panic("unknown prototype field")
	}
	if v.Kind() == rt.StringKind {
		o.Write(v.Text())
		return
	}
	o.x = ""
	o.override = v
	o.dynamic = true
}
