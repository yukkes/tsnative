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
func TestKeyOrder(t *testing.T) {
	o := NewObject()
	for _, key := range []string{"b", "01", "4294967295", "a", "10", "2", "4294967294"} {
		o.Set(key, Null)
	}
	o.Set("01", Undefined)
	o.Delete("b")
	o.Set("b", Null)
	got := Join(Keys(Reference(o)), String(","))
	if got != String("2,10,4294967294,01,4294967295,a,b") {
		t.Fatal(got)
	}
}
func TestCloneGraph(t *testing.T) {
	root := Plain()
	child := List()
	Hole(child)
	Push(child, root)
	Write(root, String("a"), child)
	Write(root, String("b"), child)
	copy := Clone(root)
	a := Read(copy, String("a"))
	if copy == root || a == child || a != Read(copy, String("b")) || Read(a, Number(1)) != copy || HasOwn(a, Number(0)) != Boolean(false) {
		t.Fatal("broken graph")
	}
}
