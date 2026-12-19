package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeErrorValueCapturesMessageAtCreation(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	cli := compiler(t)
	for _, tc := range []struct{ name, src, stdout, exception string }{
		{"constructor message side effects once", "function make(){\n const err=new TypeError(console.log(\"init\"));\n console.log(\"after init\");\n throw err;\n}\nif (Object.is(1,1)) make(); console.log(\"after raise\");",
			"init\nafter init\n", "TypeError"},
		{"selected helper value", "function make(detail:string){\n const err=new Error(detail ? \"bad: \"+detail : \"bad\");\n console.log(\"before raise\");\n throw err;\n}\nif (Object.is(1,2)) make(\"wrong\");\nif (Object.is(1,1)) make(\"original\");\nconsole.log(\"after raise\");",
			"before raise\n", "Error: bad: original"},
		{"snapshot a mutable message", "function make(){ let msg=\"saved\"; const err=new Error(msg); msg=\"later\"; throw err; } make();",
			"", "Error: saved"},
		{"untaken runtime error", "function make(){ const err=new RangeError(console.log(\"wrong\")); throw err; }\nif(Object.is(1,2)) make();\nconsole.log(\"safe\");",
			"safe\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
			got := execute(t, t.TempDir(), true, native(t, cli, tc.src))
			if tc.exception == "" {
				if ref != (result{stdout: tc.stdout}) || got != ref {
					t.Fatal(ref, got)
				}
			} else {
				if ref.status != 1 || ref.stdout != tc.stdout || !strings.Contains(ref.stderr, "\n"+tc.exception+"\n") {
					t.Fatal(ref)
				}
				// No JS stack compatibility claim.
				if got != (result{status: 1, stdout: tc.stdout, stderr: tc.exception + "\n"}) {
					t.Fatal(ref, got)
				}
			}
		})
	}
}

func TestRuntimeErrorValueRejectsUnprovenForms(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, src string }{
		{"shadowed constructor", "function f(){const Error=\"custom\"; const e=new Error(\"bad\"); throw e;}\nif(Object.is(1,1)) f();"},
		{"mutable error", "function f(){let e=new Error(\"bad\"); e=new Error(\"different\"); throw e;}\nif(Object.is(1,1)) f();"},
		{"throw arbitrary scalar", "function f(){const e=\"bad\"; throw e;}\nif(Object.is(1,1)) f();"},
		{"escaping catch binding", "function f(){const e=new Error(\"bad\"); try {throw e;} catch(other) {console.log(other);}} f();"},
		{"finally", "function f(){const e=new Error(\"bad\"); try {throw e;} finally {console.log(\"cleanup\");}} f();"},
		{"helper default", "function f(x=console.log(\"default\")){const e=new Error(x); throw e;} if(Object.is(1,1)) f();"},
		{"value escape", "function f(){const e=new Error(\"bad\"); return e;} f();"},
		{"conditional stack capture", "function f(){const e=new Error(\"bad\"); if(Object.is(1,1)) Error.captureStackTrace(e,f); throw e;}\nif(Object.is(1,1)) f();"},
		{"reflection", "function f(){const e=new Error(\"bad\"); console.log(e.stack); throw e;}\nif(Object.is(1,1)) f();"},
		{"object conversion", "function f(){const e=new Error({toString(){console.log(\"effect\"); return \"error\";}}); throw e;}\nif(Object.is(1,1)) f();"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if r.status != 1 || r.stdout != "" || !strings.Contains(r.stderr, "input.ts:") || !strings.Contains(r.stderr, "unsupported") {
				t.Fatal(r)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
