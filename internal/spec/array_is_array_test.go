package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArrayIsArray(t *testing.T) {
	src := `let calls = 0;
const classify = (x: unknown) => Array.isArray(x) ? "array" : "other";
function probe() { calls++; return [1]; }
function shadow(Array: {isArray(x: unknown): boolean}) { return Array.isArray([0]); }
const holder = {items: [3]};
console.log(classify(probe()), classify({length: 1}), calls);
console.log(Array.isArray(holder.items), Array.isArray(Object.keys({a: 1})));
console.log(Array.isArray(null), Array.isArray("text"), Array.isArray(), Array.isArray([0], probe()), calls);
console.log(shadow({isArray(_x) { return false; }}));`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "array other 1\ntrue true\nfalse false false true 2\nfalse\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestArrayIsArrayUnknownBranch(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`let x = "other"; const holder = {items: [3]}; console.log(Array.isArray(holder.items) ? (x = "array") : x);`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic conditional effect") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
		t.Fatalf("rejected build left an artifact: %v", err)
	}
}
