package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConstructorIf(t *testing.T) {
	src := `let visits = 0;
function probe(value: string | number): string | number { visits++; return value; }
class Entry {
 static zero = new Entry(0);
 start = visits;
 label = "initial";
 constructor(value: string | number) {
   if (typeof probe(value) === "string") {
     const tag = "text";
     this.label = tag + ":" + value;
     return;
   } else if ("number" !== typeof value) {
     throw "unreachable";
   } else {
     this.label = "num:" + value;
   }
   try {
     if (true) return;
   } finally {
     this.label = this.label + "!";
   }
   throw "unreachable";
 }
}
const second = new Entry("s");
if (false) throw "not selected";
console.log(Entry.zero.label, Entry.zero.start, second.label, second.start, visits);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "num:0! 0 text:s 1 2\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestConstructorIfBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, reason string }{
		{"dynamic", `class E { constructor() { if (Object.is(1, 1)) return; } } const instance = new E()`, "unsupported dynamic branch completion"},
		{"selected unsupported", `class E { constructor() { if (typeof 1 === "number") throw "taken"; } } const instance = new E()`, "unsupported statement: throw"},
		{"replacement", `class E { constructor() { if (true) return {}; } } const instance = new E()`, "unsupported constructor return"},
		{"scoped local", `class E { constructor() { if (true) { const hidden = "x"; } console.log(hidden); } } const instance = new E()`, "unknown name hidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if tc.name == "selected unsupported" && !strings.HasPrefix(got.stderr, "input.ts:1:54: ") {
				t.Fatal("missing source location for rejected throw", got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatalf("rejected build left an artifact: %v", err)
			}
		})
	}
}
