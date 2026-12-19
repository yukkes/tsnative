package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeCallKnownClosureOrder(t *testing.T) {
	src := `function emit(first: unknown, second: unknown) {
   const label = "helper";
   console.log(label, first, second);
 }
 if (Object.is(1,1)) {
   emit(console.log("arg one"), console.log("arg two"), console.log("extra"));
   emit("A","B");
 }
 if (Object.is(1,2)) emit(console.log("wrong"), "branch");
 console.log("done");`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "arg one\narg two\nextra\nhelper undefined undefined\nhelper A B\ndone\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}
func TestRuntimeCallRejectsUnprovenClosureEffects(t *testing.T) {
	for _, tc := range []struct{ name, src, reason string }{
		{"mutable callee", `function f(){console.log("user");} let helper=f; if(Object.is(1,1)) helper();`, "unsupported dynamic branch effect"},
		{"captured write", `let counter="old"; function f(){counter="new";} if(Object.is(1,1)) f(); console.log(counter);`, "unsupported write in runtime helper"},
		{"default side effect", `function f(x=console.log("default")){console.log(x);} if(Object.is(1,1)) f();`, "unsupported dynamic branch effect"},
		{"indirect getter", `const o={get helper(){return ()=>console.log("dynamic");}}; if(Object.is(1,1)) o.helper();`, "unsupported dynamic branch effect"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
