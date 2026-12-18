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
func TestPresence(t *testing.T) {
	o := Plain()
	k := String("key")
	Write(o, k, Undefined)
	if HasOwn(o, k) != Boolean(true) {
		t.Fatal("lost undefined")
	}
	Delete(o, k)
	Delete(o, k)
	if HasOwn(o, k) != Boolean(false) || Read(o, k) != Undefined {
		t.Fatal("still present")
	}
}
func TestUnits(t *testing.T) {
	s := String("a😀")
	if Length(s) != Number(3) || CharCode(s, Number(2)) != Number(56832) || IsNaN(CharCode(s, Number(-1))) != Boolean(true) {
		t.Fatal("units")
	}
	a := List()
	SpreadString(a, s)
	if Length(a) != Number(2) || Read(a, Number(1)) != String("😀") {
		t.Fatal("iteration")
	}
	if HasOwn(a, String("01")) != Boolean(false) {
		t.Fatal("noncanonical key")
	}
}

func TestSurrogateBoundary(t *testing.T) {
	hi, lo := String("\xed\xa0\xbd"), String("\xed\xb8\x80")
	if Length(hi) != Number(1) || CharCode(lo, Number(0)) != Number(56832) {
		t.Fatal("lone unit lost")
	}
	if Add(hi, lo) != String("😀") || Add(Add(hi, String(" ")), lo).Display() != "� �" {
		t.Fatal("surrogate boundary")
	}
	if Stringify(hi) != String(`"\ud83d"`) {
		t.Fatal("JSON escape")
	}
}
