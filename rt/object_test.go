package rt

import "testing"

func TestObject(t *testing.T) {
	a := NewObject()
	b := a
	a.Set("x", String("first"))
	if b.Get("x") != (Lookup{String("first"), true}) {
		t.Fatal("alias read")
	}
	b.Set("x", Undefined)
	if a.Get("x") != (Lookup{Undefined, true}) {
		t.Fatal("missing undefined")
	}
	for range 2 {
		a.Delete("x")
		if b.Get("x").Present {
			t.Fatal("delete")
		}
	}
}
