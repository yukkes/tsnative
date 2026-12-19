package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeIfSkipsProvenMissingArm(t *testing.T) {
	src := `let effects=0;
 function helper(){effects++; console.log("wrong");}
 function run(verbose?: string) {
   if (Object.is(1,1)) {
     if (verbose) helper();
     console.log("reachable");
     if (!verbose) console.log("missing");
   }
 }
 run();
 run(undefined);
 console.log(effects);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "reachable\nmissing\nreachable\nmissing\n0\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeIfDoesNotSkipUnprovenArm(t *testing.T) {
	for _, tc := range []struct{ name, body, arg string }{
		{"provided", `if(verbose) helper();`, `"yes"`},
		{"runtime dependent", `if(verbose) helper();`, `(Object.is(1,1) ? "yes" : "")`},
		{"written first", `verbose="yes"; if(verbose) helper();`, `""`},
		{"lexically shadowed", `{const verbose="yes";if(verbose) helper();}`, `undefined`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := `let effects=0; function helper(){effects++;console.log("effect");} function run(verbose?:string){ if(Object.is(1,1)){ ` + tc.body + ` } } run(` + tc.arg + `);`
			write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
			ref := execute(t, dir, false, "node", "input.ts")
			if ref != (result{stdout: "effect\n"}) {
				t.Fatal(ref)
			}
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic branch") {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
