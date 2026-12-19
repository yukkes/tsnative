package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeConditionalTemplate(t *testing.T) {
	src := `let seen=0;
 function check(text:string) { seen++; console.log("condition",text); return Number(text); }
 const first = check("1") ? ` + "`" + `A[${console.log("then")}], ${-0}, ${false}, ${null}` + "`" + ` : ` + "`" + `B[${console.log("wrong first")}]` + "`" + `;
 const second = check("0") ? ` + "`" + `A[${console.log("wrong second")}]` + "`" + ` : ` + "`" + `B[${console.log("else")}], ${undefined}` + "`" + `;
 const hetero = Object.is(1,1) ? 42 : "text";
 let message = "message";
 if (Object.is(1, 1)) {
   message = message ? ` + "`" + `False expression: ${message}` + "`" + ` : "False expression.";
   console.log(message);
 }
 if (Object.is(1, 2)) console.log("untaken failure");
 console.log(first, second, typeof hetero, seen);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "condition 1\nthen\ncondition 0\nelse\nFalse expression: message\nA[undefined], 0, false, null B[undefined], undefined number 2\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRuntimeConditionalTemplateBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, src, message string }{
		{"mutation", `let x=0; console.log(Object.is(1,1) ? (x=2) : x);`, "unsupported dynamic conditional effect"},
		{"object", `const x={a:1}; console.log(Object.is(1,1) ? ` + "`" + `${x}` + "`" + ` : "safe");`, "unsupported template conversion"},
		{"nullish mix", `console.log((Object.is(1,1) ? null : "safe") ?? "fallback");`, "unsupported mixed nullish dynamic conditional"},
		{"failure kept", `if (Object.is(1,1)) {throw "not dropped";}`, "unsupported dynamic branch effect"},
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
