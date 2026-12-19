package ir

import "testing"

func TestBranchValidation(t *testing.T) {
	yes := Apply{ID: 0, Code: TrueValue}
	local := Apply{ID: 1, Code: Text, Literal: "arm"}
	branch := If{Condition: 0}
	printLocal := Output{Args: []ValueID{1}}
	for _, p := range []Program{
		{branch, EndIf{}}, // no condition value
		{yes, Else{}}, {yes, EndIf{}}, {yes, branch},
		{yes, branch, Else{}, Else{}, EndIf{}},
		{yes, branch, local, Else{}, printLocal, EndIf{}},
		{yes, branch, local, EndIf{}, printLocal},
		{yes, branch, local, Else{}, local, EndIf{}},
		{yes, branch, String{ID: 1, Text: "legacy"}, EndIf{}},
	} {
		if err := p.Validate(); err == nil {
			t.Fatalf("accepted invalid branch: %#v", p)
		}
	}
	if err := (Program{yes, branch, local, printLocal, Else{}, EndIf{}, Output{Args: []ValueID{0}}}).Validate(); err != nil {
		t.Fatal(err)
	}
}
