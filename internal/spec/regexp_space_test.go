package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegexpWhitespaceUsesECMAScriptCodeUnits(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	var source strings.Builder
	var want strings.Builder
	source.WriteString("const plain = /^\\s+$/; const folded = /^[\\sA-Z]$/i; const inverted = /^[^\\s]$/;\n")
	for _, u := range []rune{0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x20, 0xA0, 0x1680, 0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF} {
		fmt.Fprintf(&source, "console.log(plain.test(\"\\u%04x\"), folded.test(\"\\u%04x\"), inverted.test(\"\\u%04x\"));\n", u, u, u)
		want.WriteString("true true false\n")
	}
	for _, u := range []rune{0x00, 0x85, 0x180E, 0x200B, 0x2060, 0xD800, 0xFFFE} {
		fmt.Fprintf(&source, "console.log(plain.test(\"\\u%04x\"), folded.test(\"\\u%04x\"), inverted.test(\"\\u%04x\"));\n", u, u, u)
		want.WriteString("false false true\n")
	}
	source.WriteString("console.log(folded.test('z'), folded.test('\\u212A'));\n")
	want.WriteString("true false\n")
	source.WriteString("const g = /\\s+/g; console.log(g.test('\\uD83D\\uDCA1\\uFEFF\\tX'), g.lastIndex); console.log(g.test('\\uD83D\\uDCA1\\uFEFF\\tX'), g.lastIndex);\n")
	want.WriteString("true 4\nfalse 0\n")
	source.WriteString("console.log(/\\\\s+/.test('\\\\ss'), /\\\\s+/.test('\\t'));\n")
	want.WriteString("true false\n")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(source.String()), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: want.String()}) {
		t.Fatal(ref)
	}
	got := execute(t, t.TempDir(), true, native(t, compiler(t), source.String()))
	if e := compare(ref, got); e != nil {
		t.Fatal(e)
	}
}

func TestRegexpWhitespaceKeepsUnsupportedForms(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ lit, diagnostic string }{
		{"/\\S/", "unsupported regexp pattern"},
		{"/[a-\\s]/", "unsupported regexp pattern"},
		{"/[\\s-z]/", "unsupported regexp pattern"},
		{"/\\s/u", "unsupported regexp flags"},
		{"/\\s/ig", "unsupported regexp flags"},
		{"/(?<=x)\\s/", "unsupported regexp pattern"},
	} {
		t.Run(tc.lit, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte("console.log("+tc.lit+".test('a'));"), 0600)
			r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if r.status != 1 || r.stdout != "" || !strings.Contains(r.stderr, "input.ts:1:13: "+tc.diagnostic) {
				t.Fatal(r)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
