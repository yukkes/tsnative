package spec

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestASCIIIgnoreCaseRegexp(t *testing.T) {
	src := `const version = /^(0|[1-9]\d*)(?:\.(0|[1-9]\d*)(?:\.(0|[1-9]\d*)(?:-([a-z0-9-.]+))?(?:\+([a-z0-9-.]+))?)?)?$/i;
const letters = /^[A-Z-]+$/i;
const inverse = /^[^a-z]+$/i;
const escaped = /^\u004B$/i;
const numeric = /^(?:[0-9]+)$/;
console.log(version.test("1.2.3-RC.1+BUILD"), version.test("5"), version.test("2.0.0\n"), version.test("v1.2.3"));
console.log(letters.test("a-Z"), letters.test("K"), letters.test("ſ"));
console.log(inverse.test("Q"), inverse.test("3."), inverse.test("K"), escaped.test("k"), escaped.test("K"), numeric.test("120"));`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "true true false false\ntrue false false\nfalse true true true false true\n"}) {
		t.Fatal(ref)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); err != nil {
		t.Fatal(err)
	}
}

func TestRejectUnsupportedRegexpFolding(t *testing.T) {
	for _, tc := range []struct{ literal, msg string }{
		{"/^k$/iu", "unsupported regexp flags"},
		{"/^a$/gi", "unsupported regexp flags"},
		{"/é/i", "unsupported regexp pattern"},
		{`/\u00e9/i`, "unsupported regexp pattern"},
		{"/^a/g", "unsupported regexp pattern"},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte("const r = "+tc.literal+"; console.log(r.test('a'));"), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.msg) {
				t.Fatal(got)
			}
		})
	}
}
