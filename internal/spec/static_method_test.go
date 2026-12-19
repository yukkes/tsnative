package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticMethodDispatch(t *testing.T) {
	src := `class Base {
 static label = "base";
 static combine(n = 1) { return this.label + n; }
}
class Child extends Base {
 static label = "child";
 static inherited = super.label;
 static made = this.combine(3);
 static callParent(n: number) { return super.combine(n); }
 static plain() { return "plain"; }
}
class Grand extends Child {}
const Alias = Child;
const detached = Child.plain;
console.log(Base.combine(), Alias.combine(2), Child.made, Child.callParent(4), Child.inherited, Child.combine === Base.combine);
console.log(Grand.label, Grand.combine(5), Grand.callParent(6), detached());`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	want := execute(t, dir, false, "node", "input.ts")
	if want != (result{stdout: "base1 child2 child3 child4 base true\nchild child5 child6 plain\n"}) {
		t.Fatal(want)
	}
	if err := compare(want, execute(t, t.TempDir(), true, native(t, compiler(t), src))); err != nil {
		t.Fatal(err)
	}
}

func TestRejectUnsupportedStaticMethodForms(t *testing.T) {
	tests := []struct{ source, diagnostic string }{
		{"class A { static get x(){ return 1; } } console.log(A.x)", "unsupported class member"},
		{"class A { static async x(){ return 1; } } console.log(A.x())", "unsupported function"},
		{"class A { static label='a'; static read(){ return this.label; } } const read=A.read; console.log(read())", "unsupported expression"},
	}
	for _, tc := range tests {
		t.Run(tc.diagnostic, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.source), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.HasPrefix(got.stderr, "input.ts:1:") ||
				!strings.Contains(got.stderr, tc.diagnostic) {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatalf("rejected build left an artifact: %v", err)
			}
		})
	}
}
