package ir

import "testing"

func TestCatchReturnBoundaryValidation(t *testing.T) {
	if e := (Program{Region{}, Try{Caught: 1}, ReturnTry{Caught: 1}, Catch{}, Leave{}, EndCatch{}, EndRegion{}}).Validate(); e != nil {
		t.Fatal(e)
	}
	for _, p := range []Program{
		{ReturnTry{Caught: 0}},
		{Try{Caught: 0}, ReturnTry{Caught: 1}, Catch{}, EndCatch{}},
		{Try{Caught: 0}, Catch{}, ReturnTry{Caught: 0}, EndCatch{}},
		{Try{Caught: 0}, Try{Caught: 1}, ReturnTry{Caught: 0}, Catch{}, EndCatch{}, Catch{}, EndCatch{}},
		{Region{}, Try{Caught: 1}, Leave{}, Catch{}, EndCatch{}, EndRegion{}},
	} {
		if e := p.Validate(); e == nil {
			t.Fatalf("accepted malformed catch return IR %#v", p)
		}
	}
}
