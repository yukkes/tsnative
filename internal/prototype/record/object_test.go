package record

import (
	"github.com/yukkes/tsnative/rt"
	"testing"
)

func TestIdentity(t *testing.T) {
	a := New()
	b := a
	a.Write("first")
	if b.Get("x") != rt.String("first") {
		t.Fatal("typed write")
	}
	b.Set("x", rt.Null)
	if a.Read() != rt.Null {
		t.Fatal("null")
	}
	a.Write("next")
	if b.Get("x") != rt.String("next") {
		t.Fatal("stale override")
	}
	b.Set("x", rt.String("last"))
	if a.Read() != rt.String("last") {
		t.Fatal("dynamic write")
	}
}

var result rt.Value

func BenchmarkAlternate(b *testing.B) {
	a := New()
	alias := a
	for b.Loop() {
		a.Write("first")
		result = alias.Get("x")
		alias.Set("x", rt.String("next"))
		result = a.Read()
	}
}
