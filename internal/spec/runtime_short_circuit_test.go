package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeShortCircuit(t *testing.T) {
	src := `let count = 0;
function left(v: string) { count++; console.log("left",v); return Number(v); }
if (left("0") && console.log("wrong and")) console.log("bad");
if (left("1") || console.log("wrong or")) console.log("chosen");
if (left("1") && !console.log("right and")) console.log("and done");
if (left("0") || !console.log("right or")) { const message = "or done"; console.log(message); }
if (Object.is(1, 1) && (Object.is(1, 2) || !console.log("nested"))) console.log("nested done");
console.log(count);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "left 0\nleft 1\nchosen\nleft 1\nright and\nand done\nleft 0\nright or\nor done\nnested\nnested done\n4\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeShortCircuitRejectsConditionalMutation(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`let value = 0; if (Object.is(1,1) && (value = 2)) console.log(value);`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported short-circuit effect") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
		t.Fatalf("rejected build left an artifact: %v", err)
	}
}
