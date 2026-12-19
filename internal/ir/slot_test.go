package ir

import "testing"

func TestSlotValidation(t *testing.T) {
	v := Apply{ID: 0, Code: TrueValue}
	s := Slot{ID: 1, Initial: 0}
	l := Load{ID: 2, Slot: 1}
	for _, p := range []Program{
		{v, s, Store{Slot: 0, Value: 0}},
		{v, s, Store{Slot: 1, Value: 1}},
		{v, Slot{ID: 1, Initial: 2}},
		{v, If{Condition: 0}, s, Else{}, l, EndIf{}},
		{v, If{Condition: 0}, s, EndIf{}, l},
		{v, s, If{Condition: 0}, l, EndIf{}, Output{Args: []ValueID{2}}},
	} {
		if e := p.Validate(); e == nil {
			t.Fatalf("accepted invalid slot: %#v", p)
		}
	}
	if e := (Program{v, s, If{Condition: 0}, Store{Slot: 1, Value: 0}, EndIf{}, l}).Validate(); e != nil {
		t.Fatal(e)
	}
}
