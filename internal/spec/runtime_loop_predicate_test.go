package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeLoopRegExpPredicate(t *testing.T) {
	src := `const pattern = /x/g;
 function every(values: string[], test: (s: string, i: number) => boolean) {
   for (let i=0;i<values.length;i++) {
     console.log("visit", i, values[i]);
     if (!test(values[i], i)) return false;
   }
   return true;
 }
 console.log(every(["x","x","x"], s => pattern.test(s)), pattern.lastIndex);
 console.log(every(["x"], s => pattern.test(s)), pattern.lastIndex);
 console.log(every([], s => pattern.test(s)), pattern.lastIndex);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "visit 0 x\nvisit 1 x\nfalse 0\nvisit 0 x\ntrue 1\ntrue 1\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}
func TestRuntimeLoopUnknownPredicateRejected(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(`function each(test: (x: number)=>boolean){for(let i=0;i<1;i++){if(!test(i)) return false;}return true;} console.log(each(i=>{console.log(i);return true;}));`), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unsupported dynamic branch effect") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
