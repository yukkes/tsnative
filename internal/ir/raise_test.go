package ir

import "testing"

func TestRaiseValidation(t *testing.T) {
	msg := Apply{ID: 0, Code: Text, Literal: "message"}
	for _, p := range []Program{
		{Raise{Name: "Error", Message: 0}},
		{msg, Raise{Name: "Other", Message: 0}},
		{msg, If{Condition: 0}, Apply{ID: 1, Code: Text}, EndIf{}, Raise{Name: "Error", Message: 1}},
	} {
		if e := p.Validate(); e == nil {
			t.Fatalf("accepted invalid raise: %#v", p)
		}
	}
	if e := (Program{msg, Raise{Name: "Error", Message: 0}}).Validate(); e != nil {
		t.Fatal(e)
	}
}
