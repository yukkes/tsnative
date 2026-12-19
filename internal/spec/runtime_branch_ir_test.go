package spec

import (
	"path/filepath"
	"testing"

	"github.com/yukkes/tsnative/internal/build"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/ir"
	"github.com/yukkes/tsnative/internal/lower"
)

func TestRuntimeBranchIR(t *testing.T) {
	const src = `
	const input = "not a number", entries = [];
	console.log("condition");
	if (Number(input)) console.log("unexpected");
	else {
		console.log("else");
		if (entries) console.log("array");
		else console.log("unexpected");
	}
	console.log("exit");`
	text := func(id ir.ValueID, literal string) ir.Apply {
		return ir.Apply{ID: id, Code: ir.Text, Literal: literal}
	}
	print := func(id ir.ValueID) ir.Output { return ir.Output{Args: []ir.ValueID{id}} }
	p := ir.Program{
		text(0, "not a number"), ir.Apply{ID: 1, Code: ir.List},
		text(2, "condition"), print(2), ir.Apply{ID: 4, Code: ir.ToNumber, Args: []ir.ValueID{0}},
		ir.If{Condition: 4},
		text(6, "unexpected"), print(6),
		ir.Else{}, text(9, "else"), print(9),
		ir.If{Condition: 1}, text(12, "array"), print(12),
		ir.Else{}, text(15, "unexpected"), print(15), ir.EndIf{},
		ir.EndIf{}, text(19, "exit"), print(19),
	}
	g, e := lower.Go(p)
	if e != nil {
		t.Fatal(e)
	}
	code, e := emit.Source(g)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "app")
	if e = build.Build(code, path); e != nil {
		t.Fatal(e)
	}
	ref := execute(t, t.TempDir(), false, "node", "-e", src)
	if ref != (result{stdout: "condition\nelse\narray\nexit\n"}) {
		t.Fatal(ref)
	}
	if e = compare(ref, execute(t, t.TempDir(), true, path)); e != nil {
		t.Fatal(e)
	}
}
