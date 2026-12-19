package ir

import "testing"

func TestLoopValidation(t *testing.T) {
	yes := Apply{ID: 0, Code: TrueValue}
	local := Apply{ID: 1, Code: FalseValue}
	check := LoopCheck{Condition: 0}
	for _, p := range []Program{
		{yes, Loop{}, EndLoop{}},
		{yes, Loop{}, Break{}, check, LoopPost{}, EndLoop{}},
		{yes, Loop{}, check, LoopPost{}, Continue{}, EndLoop{}},
		{yes, Loop{}, LoopCheck{Condition: 10}, LoopPost{}, EndLoop{}},
		{yes, Loop{}, check, local, LoopPost{}, Output{Args: []ValueID{1}}, EndLoop{}},
		{yes, Loop{}, check, If{Condition: 0}, LoopPost{}, EndLoop{}},
		{yes, Loop{}, check, Region{}, Break{}, EndRegion{}, LoopPost{}, EndLoop{}},
		{yes, Leave{}}, {yes, Region{}, EndLoop{}}, {yes, Loop{}, check, EndRegion{}},
	} {
		if e := p.Validate(); e == nil {
			t.Fatalf("accepted invalid loop: %#v", p)
		}
	}
	if e := (Program{yes, Region{}, Loop{}, check, Leave{}, LoopPost{}, EndLoop{}, EndRegion{}}).Validate(); e != nil {
		t.Fatal(e)
	}
}
