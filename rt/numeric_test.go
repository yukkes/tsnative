package rt

import (
	"math"
	"testing"
)

func TestNumbers(t *testing.T) {
	for _, tc := range []struct{ input, want string }{{"-0", "-0"}, {"0", "0"}, {"Infinity", "Infinity"}, {"-Infinity", "-Infinity"}, {" \ufeff ", "0"}, {"0b101", "5"}, {"0x10", "16"}, {"1_0", "NaN"}, {"1e-7", "1e-7"}, {"1e-6", "0.000001"}, {"1e20", "100000000000000000000"}, {"1e21", "1e+21"}, {"bad", "NaN"}} {
		if got := ToNumber(String(tc.input)).Display(); got != tc.want {
			t.Errorf("%q => %q", tc.input, got)
		}
	}
	n := Number(math.NaN())
	z := Number(0)
	neg := Negate(z)
	if SameValue(z, neg) != Boolean(false) || Equal(z, neg) != Boolean(true) || SameValue(n, n) != Boolean(true) || Equal(n, n) != Boolean(false) {
		t.Fatal("numeric comparison")
	}
}
