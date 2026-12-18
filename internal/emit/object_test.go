package emit_test

import (
	"bytes"
	"github.com/yukkes/tsnative/internal/build"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/front"
	"github.com/yukkes/tsnative/internal/lower"
	"os/exec"
	"testing"
)

func TestObject(t *testing.T) {
	p, e := front.Lower("a.ts", `const a={x:"first"};const b:any=a;b.x="second";console.log(a.x)`)
	if e != nil {
		t.Fatal(e)
	}
	g, e := lower.Go(p)
	if e != nil {
		t.Fatal(e)
	}
	src, e := emit.Source(g)
	if e != nil || bytes.Count(src, []byte("rt.NewObject()")) != 1 || bytes.Count(src, []byte(".Set(")) != 2 {
		t.Fatal(e, string(src))
	}
	path := t.TempDir() + "/test"
	if e = build.Build(src, path); e != nil {
		t.Fatal(e)
	}
	if b, e := exec.Command(path).Output(); e != nil || string(b) != "second\n" {
		t.Fatal(e, string(b))
	}
}
