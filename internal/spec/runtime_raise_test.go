package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeUncaughtError(t *testing.T) {
	for _, tc := range []struct{ name, src, stdout, message string }{
		{"conditional", `let x = "detail"; if(Object.is(1,1)){console.log("before"); throw new Error(x ? ` + "`" + `bad: ${x}` + "`" + ` : "bad");} console.log("after");`, "before\n", "Error: bad: detail"},
		{"undefined", `throw new TypeError(undefined);`, "", "TypeError"},
		{"null", `throw new RangeError(null);`, "", "RangeError: null"},
		{"negative zero", `throw new Error(-0);`, "", "Error: 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			ref := execute(t, dir, false, "node", "input.ts")
			if ref.status != 1 || ref.stdout != tc.stdout || !strings.Contains(ref.stderr, "\n"+tc.message+"\n") {
				t.Fatal(ref)
			}
			got := execute(t, t.TempDir(), true, native(t, compiler(t), tc.src))
			if got != (result{stdout: ref.stdout, stderr: tc.message + "\n", status: ref.status}) {
				t.Fatal(ref, got)
			}
		})
	}
}

func TestRuntimeUncaughtErrorBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, diagnostic string }{
		{"catch", `function f(){try { throw new Error("not unhandled"); } catch(e) { console.log("caught"); }} f();`, "unsupported catch"},
		{"finally", `function f(){try { throw new Error("not unhandled"); } finally { console.log("cleanup"); }} f();`, "unsupported throw through try/finally"},
		{"shadow", `const Error="custom"; if(Object.is(1,1)) throw new Error("not builtin");`, "unsupported dynamic branch effect"},
		{"object conversion", `const payload={x:1}; throw new Error(payload);`, "unsupported error message conversion"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.diagnostic) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}

func TestRuntimeConditionalRaiseUntaken(t *testing.T) {
	dir := t.TempDir()
	src := `if (Object.is(1,2)) throw new Error("wrong"); else console.log("safe");`
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "safe\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeErrorUsesLexicalNamespaceHelper(t *testing.T) {
	const src = `function fail() { throw new Error("outer"); }
namespace Diagnostics {
	function fail() { throw new Error("inner"); }
	export function run() { fail(); }
}
Diagnostics.run();`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	if ref.status != 1 || ref.stdout != "" || !strings.Contains(ref.stderr, "\nError: inner\n") ||
		got != (result{status: ref.status, stdout: ref.stdout, stderr: "Error: inner\n"}) {
		t.Fatal(ref, got)
	}
}

func TestRuntimeErrorUnknownFailureHelperRemainsRejected(t *testing.T) {
	const src = `function fail() { throw new Error("outer"); }
namespace Diagnostics {
	function fail() { throw new Error("inner"); }
	export function assert(ok: boolean) { if (!ok) fail(); }
}
Diagnostics.assert(Object.is(0,1));`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if ref.status != 1 || ref.stdout != "" || !strings.Contains(ref.stderr, "\nError: inner\n") ||
		got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic branch effect") {
		t.Fatal(ref, got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
