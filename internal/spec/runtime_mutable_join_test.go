package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeMutableJoin(t *testing.T) {
	src := `let label = "old";
let visits = 0;
function condition(value: string) { visits++; console.log("condition", value); return Number(value); }
function observe() { return label; }
if (condition("0")) label = "wrong"; else {
  const next = "chosen";
  label = next;
  if (Object.is(1, 1)) console.log(label);
}
if (condition("0")) label = "still wrong";
console.log(label, observe(), visits);
if (condition("2")) { label = "taken"; }
console.log(typeof label, observe(), visits);
label = "after";
console.log(label);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "condition 0\nchosen\ncondition 0\nchosen chosen 2\ncondition 2\nstring taken 3\nafter\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}
func TestRuntimeMutableJoinBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, message string }{
		{"later type change", `let n=0; if(Object.is(1,1)) n=2; n="text"; console.log(n);`, "unsupported dynamic binding type change"},
		{"object alias", `const obj={value:"old"}; if(Object.is(1,1)) obj.value="new"; console.log(obj.value);`, "unsupported dynamic branch effect"},
		{"opaque increment", `let n=0; if(Object.is(1,1)) n=2; n++; console.log(n);`, "unsupported increment of a dynamic binding"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.message) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
