package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendRuntimeIf(t *testing.T) {
	src := `let calls = 0;
const label = "outside";
function probe(text: string) {
  calls++;
  console.log("condition", text);
  return Number(text);
}
if (probe("0")) {
  console.log("not taken");
} else {
  const label = "inside";
  if (!Object.is(1, 2)) console.log(label);
}
if (probe("2")) console.log("taken");
console.log(label, calls);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "condition 0\ninside\ncondition 2\ntaken\noutside 2\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestFrontendRuntimeIfBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, diagnostic string }{
		{"return", `function f() { if (Object.is(1,1)) return 2; } console.log(f());`, "unsupported dynamic branch completion"},
		{"outer type change", `let a = 0; if (Object.is(1,1)) a = "text"; console.log(a);`, "unsupported dynamic binding type change"},
		{"local mutable", `if (Object.is(1,1)) { let a = 2; console.log(a); }`, "unsupported dynamic branch declaration"},
		{"getter", `const a={get value(){ return 2; }}; if (Object.is(1,1)) console.log(a.value);`, "unsupported dynamic branch effect"},
		{"builtin shadow", `let x=0; const hook={is(){x++;return true;}}; if(Object.is(1,1)){const Object=hook; if(Object.is(1,1)) console.log("not safe");} console.log(x);`, "unsupported dynamic branch declaration"},
		{"escape", `if (Object.is(1,1)) { const a = 2; } console.log(a);`, "unknown name a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.diagnostic) {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatalf("rejected build left an artifact: %v", err)
			}
		})
	}
}
