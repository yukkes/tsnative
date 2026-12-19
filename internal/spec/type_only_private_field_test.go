package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const typeOnlyPrivateField = "class Example {\n" +
	" private first = 'initial';\n readonly second = 'two';\n private unset: string;\n" +
	" constructor(){ console.log(this.first); this.first='updated'; }\n" +
	" read(){ return this.first; }\n" +
	"}\nconst v = new Example();\nconsole.log(v.read());\nconsole.log(Object.keys(v).join(','));\n"

func TestTypeOnlyPrivateFieldHasOrdinaryRuntimePresence(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(typeOnlyPrivateField), 0600)
	t.Setenv("NODE_OPTIONS", "")
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), typeOnlyPrivateField))
	if ref != (result{stdout: "initial\nupdated\nfirst,second,unset\n"}) || ref != got {
		t.Fatalf("Node=%#v native=%#v", ref, got)
	}
}

func TestTypeOnlyPrivateFieldDoesNotBroadenOtherClassForms(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, source, reason string }{
		{"hash private", "class Example { #secret = 'hidden'; read(){ return this.#secret; } }\nconst v = new Example();\n", "input.ts:1:17: unsupported class member"},
		{"parameter property", "class Example { private field = 1; constructor(private parameter: number) {} }\nconst v = new Example(2);\n", "unsupported constructor parameter property"},
		{"decorated private field", "class Example { @decorate private field = 'not erased'; }\nconst v = new Example();\n", "unsupported class field modifiers or name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.source), 0600)
			dest := filepath.Join(dir, "app")
			write(t, dest, []byte("unchanged"), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			b, e := os.ReadFile(dest)
			if e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}
