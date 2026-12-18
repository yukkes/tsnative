package lower

import (
	"github.com/yukkes/tsnative/internal/gir"
	"github.com/yukkes/tsnative/internal/ir"
	"testing"
)

func TestLowerObject(t *testing.T) {
	p, e := Go(ir.Program{ir.NewObject{ID: 2}, ir.String{ID: 1}, ir.Set{Object: 2, Value: 1, Key: "x"}, ir.Get{ID: 3, Object: 2, Key: "x"}})
	if e != nil || len(p) != 4 || p[0].Kind != gir.Allocate || p[2].Kind != gir.Set || p[2].Object != 2 || p[3].Kind != gir.Get {
		t.Fatal(p, e)
	}
}
func TestClosedObject(t *testing.T) {
	p := ir.Program{ir.NewObject{ID: 0}, ir.String{ID: 1, Text: "first"}, ir.Set{Object: 0, Value: 1, Key: "x"}, ir.Set{Object: 0, Value: 1, Key: "y"}, ir.String{ID: 2, Text: "second"}, ir.Set{Object: 0, Value: 2, Key: "x"}, ir.Get{ID: 3, Object: 0, Key: "x"}, ir.LogLine{Value: 3}}
	for _, escaped := range []bool{false, true} {
		var unknown []ir.ValueID
		if escaped {
			unknown = []ir.ValueID{0}
		}
		g, e := Optimized(p, unknown)
		if e != nil || (g[0].Kind == gir.Allocate) != escaped {
			t.Fatal(g, e)
		}
	}
}
