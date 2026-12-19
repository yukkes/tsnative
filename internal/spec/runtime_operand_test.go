package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticValueShortCircuitKeepsOperand(t *testing.T) {
	src := `function chosen(){return "call";}
 const f = undefined || chosen;
 const value = {x:"object"};
 const kept = value || console.log("untaken");
 const left = console.log("first") || "fallback";
 const right = "take" && (console.log("second") || "done");
 const missing = false && console.log("untaken again");
 console.log(f===chosen, f(), kept===value, kept.x, left, right, missing);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "first\nsecond\ntrue call true object fallback done false\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestDynamicValueShortCircuitIsNotCoercedToBoolean(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`console.log(Object.is(1,2) || "left");`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic short-circuit value") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
