package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrictTagCondition(t *testing.T) {
	src := `let calls = 0;
function left() { calls++; console.log("left"); return [0]; }
function right() { calls++; console.log("right"); return undefined; }
if (left() !== right()) console.log("array");
if (null !== {}) console.log("object");
if (null === null) console.log("null");
if (undefined === undefined) console.log("missing");
console.log(calls);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "left\nright\narray\nobject\nnull\nmissing\n2\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestStrictTagConditionUnknownRead(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`let x = "empty"; const box = {item: 0}; console.log(box.item !== undefined ? (x = "not empty") : x);`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic conditional effect") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
		t.Fatalf("rejected build left an artifact: %v", err)
	}
}
