package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const catchControlSource = `function route(n) {
    const error='outer';
    try {
        console.log('start',n);
        if (Object.is(n,1)) throw new TypeError(console.log('init'));
        console.log('normal');
    } catch(error) {
        console.log('handler',error.name,error.message === '');
    }
    console.log('after',error);
}
route(0); route(1);
function lexical() {
    const e = new Error('bound');
    try {throw e;} catch(other) {console.log('bound',other.message);}
}
lexical();
try {
    try {throw new Error('first');}
    catch {console.log('inner'); throw new RangeError('second');}
} catch(last) {console.log('outer',last.name,last.message);}
try {
    try {throw new TypeError(null);}
    catch(original) {console.log('rethrow',original.message); throw original;}
} catch(same) {console.log('same',same.name,same.message);}
console.log('end');`

func TestRuntimeCatchMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(catchControlSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref != (result{stdout: "start 0\nnormal\nafter outer\nstart 1\ninit\nhandler TypeError true\nafter outer\nbound bound\ninner\nouter RangeError second\nrethrow null\nsame TypeError null\nend\n"}) {
		t.Fatal(ref)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), catchControlSource))); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCatchUnhandledReplacement(t *testing.T) {
	const src = `try {throw new Error("old");} catch(e) {console.log(e.message); throw new TypeError("replacement");}
console.log("not reached");`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref.status != 1 || ref.stdout != "old\n" || !strings.Contains(ref.stderr, "\nTypeError: replacement\n") {
		t.Fatal(ref)
	}
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	if got != (result{status: 1, stdout: ref.stdout, stderr: "TypeError: replacement\n"}) {
		t.Fatal(got)
	}
}

func TestRuntimeCatchBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, src, reason string }{
		{"return", `function f(){try {return {x:1};} catch {} } f();`, "unsupported mixed catch-return result tags"},
		{"finally", `try {console.log("t");} catch {} finally {console.log("finally");}`, "unsupported catch with finally"},
		{"throw non-error", `try { throw {bad:true}; } catch(e) {console.log(e.name);}`, "unsupported throw inside catch region"},
		{"shadow constructor", `const TypeError=42; try { throw new TypeError("x"); } catch(e) {console.log(e.name);}`, "unsupported throw inside catch region"},
		{"unknown method", `try {throw new Error("x");} catch(e) {console.log(e.stack);}`, "unsupported effect inside catch region"},
		{"binding escape", `try {throw new Error("x");} catch(e) {console.log(e);}`, "unsupported escaped catch binding"},
		{"binding scope", `try {throw new Error("x");} catch(e) {console.log(e.message);} console.log(e);`, "unknown name e"},
		{"outer mutable store", `let n=0; try {n=1;} catch {} console.log(n);`, "unsupported effect inside catch region"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if b, e := os.ReadFile(out); e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}
