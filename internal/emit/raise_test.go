package emit

import (
	"github.com/yukkes/tsnative/internal/gir"
	"testing"
)

func TestRaiseEmissionRejectsUnknownMessageOrType(t *testing.T) {
	msg := gir.Node{Kind: gir.RuntimeCall, ID: 0, Callee: "String", Text: "message"}
	for _, p := range []gir.Program{
		{{Kind: gir.Raise, Text: "Error", Operand: 0}},
		{msg, {Kind: gir.Raise, Text: "Other", Operand: 0}},
	} {
		if got, e := Source(p); e == nil {
			t.Fatalf("accepted invalid raise: %s", got)
		}
	}
}
