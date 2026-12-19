package spec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDebuggerProfileMatchesNodeWithoutInspector(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	cli := compiler(t)
	for _, tc := range []struct{ name, src, want, diagnostic string }{
		{"module", "console.log(\"before\");\ndebugger;\nconsole.log(\"after debugger\");\n",
			"before\nafter debugger\n", "input.ts:2:1: unsupported statement: debugger\n"},
		{"runtime helper", "function helper(){\n console.log(\"before helper\");\n debugger;\n console.log(\"after helper\");\n}\n" +
			"console.log(\"begin\");\nif (Object.is(1,1)) helper();\nif (Object.is(1,2)) helper();\nconsole.log(\"end\");",
			"begin\nbefore helper\nafter helper\nend\n", "input.ts:3:2: unsupported statement: debugger\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input, output := filepath.Join(dir, "input.ts"), filepath.Join(dir, "app")
			write(t, input, []byte(tc.src), 0600)
			write(t, output, []byte("previous mode"), 0600)
			if got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); got != (result{status: 1, stderr: tc.diagnostic}) {
				t.Fatal(got)
			}
			b, e := os.ReadFile(output)
			if e != nil || string(b) != "previous mode" {
				t.Fatalf("destination modified on failure: %q %v", b, e)
			}
			ref := execute(t, dir, false, "node", "input.ts")
			if ref != (result{stdout: tc.want}) {
				t.Fatal(ref)
			}
			if got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--debugger=ignore"); got != (result{}) {
				t.Fatal(got)
			}
			if e := compare(ref, execute(t, t.TempDir(), true, output)); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestDebuggerProfileDoesNotBypassOtherChecks(t *testing.T) {
	dir := t.TempDir()
	cli := compiler(t)
	write(t, filepath.Join(dir, "input.ts"), []byte("debugger;\nthrow \"taken\";"), 0600)
	if got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--debugger=invalid"); got.status != 2 || got.stdout != "" {
		t.Fatal(got)
	}
	if got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--debugger=ignore"); got != (result{status: 1, stderr: "input.ts:2:1: unsupported statement: throw (expected a direct Error constructor)\n"}) {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
