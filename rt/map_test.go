package rt

import (
	"math"
	"testing"
)

func TestMapKeys(t *testing.T) {
	m := NewMap()
	k := Number(math.NaN())
	MapSet(m, k, Undefined)
	if MapHas(m, k) != Boolean(true) || MapGet(m, k) != Undefined {
		t.Fatal("missing NaN")
	}
	MapSet(m, Number(math.Float64frombits(0x7ff8000000000002)), Number(2))
	if MapSize(m) != Number(1) || MapGet(m, k) != Number(2) {
		t.Fatal("duplicate NaN")
	}
	if MapDelete(m, k) != Boolean(true) || MapDelete(m, k) != Boolean(false) {
		t.Fatal("delete")
	}
}
