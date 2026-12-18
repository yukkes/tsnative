package gir_test

import (
	"github.com/yukkes/tsnative/internal/ir"
	"github.com/yukkes/tsnative/internal/lower"
	"testing"
)

func TestLowerString(t *testing.T) {
	p, e := lower.Go(ir.Program{ir.String{ID: 3, Text: "hello"}, ir.LogLine{Value: 3}})
	if e != nil || len(p) != 2 || p[0].Origin != 0 || p[1].Origin != 1 || p[1].Operand != 3 {
		t.Fatal(p, e)
	}
	if _, e = lower.Go(ir.Program{ir.LogLine{Value: 2}}); e == nil {
		t.Fatal("undefined")
	}
}
