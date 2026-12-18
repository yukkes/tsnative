package front

import (
	"github.com/yukkes/tsnative/internal/ir"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	if Parse("a.ts", "console.log('ok')") != nil || Parse("a.ts", "const =") == nil {
		t.Fatal("syntax")
	}
}
func TestLower(t *testing.T) {
	p, e := Lower("a.ts", "console /* x */ .log(('a\\nb'))\nconsole.log('c')")
	if e != nil || len(p) != 4 || p[0].(ir.String).Text != "a\nb" || p[3].(ir.LogLine).Value != 1 {
		t.Fatal(p, e)
	}
	for _, s := range []string{"debugger;", "console.log(1)", "console?.log('x')", "console.log<string>('x')", "console['log']('x')", ";", "console.log('a','b')"} {
		if _, e := Lower("a.ts", "console.log('x');\n"+s); e == nil || !strings.Contains(e.Error(), "a.ts:2:") {
			t.Error(s, e)
		}
	}
}

func TestDiagnostics(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"debugger;\nconst =", ":2:7: syntax error"},
		{"console.log('x'); const console = 0", ":1:1: uninitialized local console"},
		{"console.log('😀'); /*ok*/ debugger;", ":1:27: unsupported statement: debugger"},
		{"console.log('x');\r\n  ;", ":2:3: unsupported statement: empty"},
		{"\xff", ":1:1: invalid UTF-8"},
	} {
		p, e := Lower("source.ts", tc.src)
		if p != nil || e == nil || !strings.Contains(e.Error(), tc.want) {
			t.Errorf("%q: %v, want %s", tc.src, e, tc.want)
		}
	}
}
func TestAlias(t *testing.T) {
	p, e := Lower("a.ts", `const a={x:"first"};const b:any=a;b.x="second";console.log(a.x)`)
	if e != nil || len(p) != 7 || p[4].(ir.Set).Object != p[0].(ir.NewObject).ID || p[5].(ir.Get).Object != 0 {
		t.Fatal(p, e)
	}
	if e = p.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, src := range []string{"const b=missing", "const a={x:'a'};console.log(a.y)", "let a={x:'x'}", "const a={x:'1',y:'2'}", "const a={__proto__:'x'}", "const a={x:'1'};a.x=1"} {
		if _, e := Lower("a.ts", src); e == nil || !strings.Contains(e.Error(), "a.ts:1:") {
			t.Error(src, e)
		}
	}
}

func TestRawTemplate(t *testing.T) {
	p, e := Lower("raw.ts", "console.log(String.raw /* gap */ `a\\n\\`b\r\nc`)")
	if e != nil || len(p) != 2 || p[0].(ir.String).Text != "a\\n\\`b\nc" {
		t.Fatal(p, e)
	}
	for _, src := range []string{"console.log(String.raw`a${x}`)", "console.log(tag`x`)", "console.log(String.raw`x`);const String={raw:'x'}", "console.log(`x`)"} {
		if _, e := Lower("raw.ts", src); e == nil {
			t.Error(src)
		}
	}
}

func TestBuiltinShadow(t *testing.T) {
	for _, src := range []string{
		"console.log(Number('1')); const Number={x:1}",
		"const Object={}; console.log(Object.is(1,1))",
		"console.log(undefined);const undefined=1",
		"const a=[1]; console.log(a?.length)",
	} {
		if p, e := Compile("x.ts", src); p != nil || e == nil {
			t.Fatal(src, p, e)
		}
	}
}

func TestCallBoundary(t *testing.T) {
	for _, src := range []string{
		"const n=1; console.log(++n)",
		"function again(){return again()} again()",
		"const f=(...args: number[])=>1; f({x:1})",
		"const f=()=>x; f(); const x=1",
	} {
		if p, e := Compile("calls.ts", src); e == nil || p != nil {
			t.Fatal(src, p, e)
		}
	}
}

func TestControlBoundaries(t *testing.T) {
	for _, src := range []string{
		"class X extends Missing {}",
		"const x={f(){return 1}};x.f=42;x.f()",
		"function f(){try{return 1}catch(e){return 2}} f()",
		"function* g(){yield 1} const x=g()",
		"Promise.resolve().then(42)",
	} {
		if p, e := Compile("control.ts", src); p != nil || e == nil {
			t.Fatal(src, p, e)
		}
	}
}
