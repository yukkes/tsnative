package emit

import (
	"github.com/yukkes/tsnative/internal/gir"
	"testing"
)

func TestSlotEmissionRejectsHiddenSlot(t *testing.T) {
	v := gir.Node{Kind: gir.RuntimeCall, ID: 0, Callee: "TrueValue"}
	s := gir.Node{Kind: gir.Slot, ID: 1, Operand: 0}
	l := gir.Node{Kind: gir.Load, ID: 2, Object: 1}
	for _, p := range []gir.Program{
		{v, s, {Kind: gir.Store, Object: 0, Operand: 0}},
		{v, s, {Kind: gir.Store, Object: 1, Operand: 1}},
		{v, {Kind: gir.If, Operand: 0}, s, {Kind: gir.Else}, l, {Kind: gir.EndIf}},
		{v, {Kind: gir.If, Operand: 0}, s, {Kind: gir.EndIf}, l},
	} {
		if got, e := Source(p); e == nil {
			t.Fatalf("accepted malformed slot: %s", got)
		}
	}
}
