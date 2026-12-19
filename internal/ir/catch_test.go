package ir

import "testing"

func TestCatchRegionValidation(t *testing.T) {
	start := Try{Caught: 0}
	read := CaughtField{ID: 1, Caught: 0, Name: "message"}
	good := Program{start, Catch{}, read, Output{Args: []ValueID{1}}, Rethrow{Caught: 0}, EndCatch{}}
	if e := good.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, p := range []Program{
		{Catch{}},
		{start, read, Catch{}, EndCatch{}},
		{start, Catch{}, Catch{}, EndCatch{}},
		{start, Catch{}, CaughtField{ID: 1, Caught: 0, Name: "stack"}, EndCatch{}},
		{start, Catch{}, read, EndCatch{}, Output{Args: []ValueID{1}}},
		{start, Catch{}, EndCatch{}, Rethrow{Caught: 0}},
		{Region{}, start, Leave{}, Catch{}, EndCatch{}, EndRegion{}},
		{start, Catch{}},
	} {
		if e := p.Validate(); e == nil {
			t.Fatalf("accepted malformed catch IR %#v", p)
		}
	}
}
