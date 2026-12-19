package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendRuntimeFor(t *testing.T) {
	src := `const items = [1];
 let total = Number("0");
 const i = "outside";
 for (let i = 0; i < items.length; i++) {
   console.log("visit", i, items.length);
   if (i === 0) { items.push(2); continue; }
   total = Number(items[i]);
   if (i === 1) break;
   console.log("unreachable");
 }
 for (let j = 0; j < 0; ++j) console.log("unreachable");
 console.log(total, items.length, i);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "visit 0 1\nvisit 1 2\n2 2 outside\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestFrontendRuntimeForBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, message string }{
		{"complex update", `for(let i=0;i<1;i=i+1) console.log(i);`, "unsupported for update"},
		{"object return", `function f(){for(let i=0;i<1;i++){return {};}return 0;} console.log(f());`, "unsupported dynamic branch completion"},
		{"arbitrary callback", `function f(x:number){console.log(x);} let callback=f; for(let i=0;i<1;i++){callback(i);}`, "unsupported dynamic branch effect"},
		{"unrelated mutation", `const o={x:0}; for(let i=0;i<1;i++) o.x=i;`, "unsupported dynamic branch effect"},
		{"label", `for(let i=0;i<1;i++) { break other; }`, "unsupported labeled break"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.message) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
