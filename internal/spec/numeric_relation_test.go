package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNumericRelation(t *testing.T) {
	src := `let calls = 0;
function first(): number { calls++; console.log("left"); return 2; }
function second(): number { calls++; console.log("right"); return 3; }
if (first() >= second()) throw "not executed";
const chars = "abc";
const nan = Number("not a number");
console.log(-0 >= 0, -5 < -4, 9 > 9, 9 <= 9, calls);
console.log(chars.length >= 2, 0 < chars.length, nan >= 0, nan <= 0, nan < 0, nan > 0);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "left\nright\ntrue true false true 2\ntrue true false false false false\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestNumericRelationBoundaries(t *testing.T) {
	for _, tc := range []struct{ source, reason string }{
		{`console.log("3" >= 2)`, "unsupported non-number relational operands"},
		{`let x = "no"; const s = "ab"; console.log(s.length >= 0 ? (x = "yes") : x)`, "unsupported dynamic conditional effect"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.source), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatalf("rejected build left an artifact: %v", err)
			}
		})
	}
}
