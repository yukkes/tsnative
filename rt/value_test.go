package rt

import "testing"

func TestLookupStates(t *testing.T) {
	seen := map[Lookup]bool{}
	for _, state := range []Lookup{{}, {Undefined, true}, {Null, true}, {String(""), true}} {
		if seen[state] {
			t.Fatal("collapsed lookup", state)
		}
		seen[state] = true
	}
}
