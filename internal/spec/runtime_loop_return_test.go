package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendRuntimeLoopReturn(t *testing.T) {
	src := `function probe(values: number[]) {
   for (let i = 0; i < values.length; i++) {
     console.log("visit", i, values[i]);
     if (Object.is(values[i], 2)) return "early";
   }
   console.log("tail");
   return "normal";
 }
 console.log(probe([1,2,3]));
 console.log(probe([3]));
 console.log(probe([]));
 console.log("caller");`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "visit 0 1\nvisit 1 2\nearly\nvisit 0 3\ntail\nnormal\ntail\nnormal\ncaller\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestFrontendRuntimeLoopReturnWithFinallyRejected(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`function f(){try{for(let i=0;i<1;i++){return i;}}finally{console.log("cleanup");}return 0;} console.log(f());`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported try in a runtime return activation") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
