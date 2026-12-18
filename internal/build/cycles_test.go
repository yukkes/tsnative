package build

import (
	"reflect"
	"testing"
)

func TestCycles(t *testing.T) {
	graph := map[string][]string{"b": {"a", "leaf"}, "a": {"b"}, "leaf": nil}
	want := []Group{{[]string{"leaf"}, nil}, {[]string{"a", "b"}, []int{0}}}
	for range 10 {
		got := Packages(graph)
		if !reflect.DeepEqual(got, want) {
			t.Fatal(got)
		}
		for i, g := range got {
			for _, dep := range g.Imports {
				if dep >= i {
					t.Fatal("cyclic import")
				}
			}
		}
	}
}
