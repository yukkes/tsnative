package emit

import (
	"github.com/yukkes/tsnative/internal/gir"
	"testing"
)

func TestLoopEmissionRejectsMalformedControl(t *testing.T) {
	yes := gir.Node{Kind: gir.RuntimeCall, ID: 0, Callee: "TrueValue"}
	for _, p := range []gir.Program{
		{yes, {Kind: gir.Loop}, {Kind: gir.EndLoop}},
		{yes, {Kind: gir.Loop}, {Kind: gir.Continue}},
		{yes, {Kind: gir.Loop}, {Kind: gir.LoopCheck, Operand: 12}},
		{yes, {Kind: gir.Loop}, {Kind: gir.LoopCheck, Operand: 0}, {Kind: gir.LoopPost}, {Kind: gir.Break}},
		{yes, {Kind: gir.Leave}},
	} {
		if got, e := Source(p); e == nil {
			t.Fatalf("accepted malformed loop: %s", got)
		}
	}
}
