package analysis

import (
	"github.com/yukkes/tsnative/internal/ir"
	"testing"
)

func TestAliasFlow(t *testing.T) {
	f := Analyze(ir.Program{ir.NewObject{ID: 0}, ir.NewObject{ID: 3}, ir.Set{Object: 2, Value: 4}}, []Edge{{2, 1}, {1, 0}, {0, 2}}, nil)
	for _, id := range []ir.ValueID{0, 1, 2} {
		if len(f.Points[id]) != 1 || !f.Points[id][0] || !f.Written[0] || f.Written[3] {
			t.Fatal(f)
		}
	}
}
func TestEscape(t *testing.T) {
	f := Analyze(ir.Program{ir.NewObject{ID: 0}, ir.NewObject{ID: 1}, ir.NewObject{ID: 2}, ir.Set{Object: 0, Value: 1}}, []Edge{{3, 0}}, []ir.ValueID{3})
	if !f.Escaped[0] || !f.Escaped[1] || !f.Written[1] || f.Escaped[2] {
		t.Fatal(f)
	}
}
func TestGenericOrder(t *testing.T) {
	f := Analyze(ir.Program{ir.NewObject{ID: 1}, ir.NewObject{ID: 2}, ir.NewObject{ID: 3}}, []Edge{{4, 1}, {4, 2}}, nil)
	observed := f.ObserveKeys(4)
	if !observed[1] || !observed[2] || observed[3] {
		t.Fatal(observed)
	}
}
