package ir

import "testing"

func TestValidate(t *testing.T) {
	s := String{ID: 1}
	l := LogLine{Value: 1}
	if (Program{s, l}).Validate() != nil || (Program{l}).Validate() == nil || (Program{s, s}).Validate() == nil {
		t.Fatal("invalid definition checks")
	}
}
func TestObjectOps(t *testing.T) {
	p := Program{NewObject{ID: 0}, String{ID: 1}, Set{Object: 0, Value: 1, Key: "x"}, Get{ID: 2, Object: 0, Key: "x"}, LogLine{Value: 2}}
	if e := p.Validate(); e != nil {
		t.Fatal(e)
	}
	p[2] = Set{Object: 5, Value: 1}
	if p.Validate() == nil {
		t.Fatal("unknown receiver")
	}
}
func TestApply(t *testing.T) {
	for _, op := range []Apply{{Code: "unknown"}, {Code: Add}, {Code: Negate, Args: []ValueID{1}}} {
		if (Program{op}).Validate() == nil {
			t.Fatal(op)
		}
	}
}
