package emit

import (
	"testing"

	"github.com/yukkes/tsnative/internal/gir"
)

func TestBranchEmissionRejectsBrokenScope(t *testing.T) {
	yes := gir.Node{Kind: gir.RuntimeCall, ID: 0, Callee: "TrueValue"}
	branch := gir.Node{Kind: gir.If, Operand: 0}
	local := gir.Node{Kind: gir.RuntimeCall, ID: 1, Callee: "Missing"}
	print := gir.Node{Kind: gir.Display, Args: []uint32{1}}
	for _, p := range []gir.Program{
		{branch, {Kind: gir.EndIf}},
		{yes, {Kind: gir.Else}},
		{yes, branch, {Kind: gir.Else}, {Kind: gir.Else}, {Kind: gir.EndIf}},
		{yes, branch, local, {Kind: gir.EndIf}, print},
		{yes, branch, local, {Kind: gir.Else}, print, {Kind: gir.EndIf}},
		{yes, branch},
	} {
		if got, e := Source(p); e == nil {
			t.Fatalf("accepted malformed control: %s", got)
		}
	}
}
