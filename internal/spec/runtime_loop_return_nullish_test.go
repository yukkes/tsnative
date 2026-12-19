package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeLoopReturnNullishTypes(t *testing.T) {
	src := `function nullish(n: number) {
   for (let i=0;i<n;i++) return null;
   return null;
 }
 function missing(n: number) {
   for (let i=0;i<n;i++) return;
 }
 function scalar(n: number) {
   for (let i=0;i<n;i++) return "early";
   return 2;
 }
 function defaulted(x="default") { return x; }
 console.log(typeof nullish(1), typeof nullish(0), nullish(1) ?? "fallback", nullish(0) === null);
 console.log(typeof missing(1), typeof missing(0), defaulted(missing(1)), defaulted(missing(0)));
 console.log(typeof scalar(1), typeof scalar(0));`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "object object fallback true\nundefined undefined default default\nstring number\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeLoopReturnMixedNullishRejected(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"coalesce", `function f(n:number){for(let i=0;i<n;i++) return null; return 1;} console.log(f(1) ?? 2);`},
		{"default parameter", `function f(n:number){for(let i=0;i<n;i++) return; return 1;} function use(a=2){return a;} console.log(use(f(1)));`},
		{"implicit fallthrough", `function f(n:number){for(let i=0;i<n;i++) return 1;} console.log(f(0) ?? 2);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported mixed nullish runtime return") {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
