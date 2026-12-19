package spec

import (
	"path/filepath"
	"testing"

	"github.com/yukkes/tsnative/internal/build"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/ir"
	"github.com/yukkes/tsnative/internal/lower"
)

func TestRuntimeLoopIR(t *testing.T) {
	const source = `
 function walk(mode, items) {
   for (let i=0; (console.log("check", i, items.length), i<items.length); (console.log("post", i), i++)) {
     if (i===0) { items.push("second"); continue; }
     console.log("item", items[i]);
     if (mode==="break") break;
     if (mode==="return") return "early";
   }
   console.log("end");
   return "normal";
 }
 console.log(walk("normal", ["first"]));
 console.log(walk("break", ["first"]));
 console.log(walk("return", ["first"]));
 console.log(walk("empty", []));`
	var p ir.Program
	next := func() ir.ValueID { return ir.ValueID(len(p)) }
	add := func(op ir.Operation) { p = append(p, op) }
	apply := func(code ir.Builtin, args ...ir.ValueID) ir.ValueID {
		id := next()
		add(ir.Apply{Code: code, ID: id, Args: args})
		return id
	}
	text := func(x string) ir.ValueID { id := next(); add(ir.Apply{Code: ir.Text, ID: id, Literal: x}); return id }
	print := func(args ...ir.ValueID) { add(ir.Output{Args: args}) }
	slot := func(initial ir.ValueID) ir.ValueID { id := next(); add(ir.Slot{ID: id, Initial: initial}); return id }
	load := func(s ir.ValueID) ir.ValueID { id := next(); add(ir.Load{ID: id, Slot: s}); return id }
	for _, mode := range []string{"normal", "break", "return", "empty"} {
		zero, one := apply(ir.ToNumber, text("0")), apply(ir.ToNumber, text("1"))
		items := apply(ir.List)
		if mode != "empty" {
			apply(ir.Push, items, text("first"))
		}
		modeValue := text(mode)
		i, result := slot(zero), slot(text("normal"))
		add(ir.Region{})
		add(ir.Loop{})
		idx, l := load(i), apply(ir.Length, items)
		print(text("check"), idx, l)
		add(ir.LoopCheck{Condition: apply(ir.NumberLT, idx, l)})
		add(ir.If{Condition: apply(ir.Equal, idx, zero)})
		apply(ir.Push, items, text("second"))
		add(ir.Continue{})
		add(ir.EndIf{})
		print(text("item"), apply(ir.Read, items, idx))
		add(ir.If{Condition: apply(ir.Equal, modeValue, text("break"))})
		add(ir.Break{})
		add(ir.EndIf{})
		add(ir.If{Condition: apply(ir.Equal, modeValue, text("return"))})
		add(ir.Store{Slot: result, Value: text("early")})
		add(ir.Leave{})
		add(ir.EndIf{})
		add(ir.LoopPost{})
		print(text("post"), idx)
		add(ir.Store{Slot: i, Value: apply(ir.Add, idx, one)})
		add(ir.EndLoop{})
		print(text("end"))
		add(ir.EndRegion{})
		print(load(result))
	}
	g, e := lower.Go(p)
	if e != nil {
		t.Fatal(e)
	}
	goSource, e := emit.Source(g)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "app")
	if e := build.Build(goSource, path); e != nil {
		t.Fatal(e)
	}
	ref := execute(t, t.TempDir(), false, "node", "-e", source)
	if ref != (result{stdout: "check 0 1\npost 0\ncheck 1 2\nitem second\npost 1\ncheck 2 2\nend\nnormal\ncheck 0 1\npost 0\ncheck 1 2\nitem second\nend\nnormal\ncheck 0 1\npost 0\ncheck 1 2\nitem second\nearly\ncheck 0 0\nend\nnormal\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, path)); e != nil {
		t.Fatal(e)
	}
}
