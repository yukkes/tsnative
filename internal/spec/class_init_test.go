package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticClassInitialization(t *testing.T) {
	src := `let calls = 0;
function stamp(v: number): number { calls++; return v; }
class Version {
 static readonly seed = stamp(3);
 static readonly zero = new Version(stamp(Version.seed), ["0"]);
 static readonly alias = this.zero;
 readonly startedAt = calls;
 readonly major: number;
 readonly prerelease: string[];
 constructor(major: number, prerelease?: string[]);
 constructor(major: number, prerelease: string[] = ["default"]) {
  this.major = major;
  this.prerelease = prerelease;
 }
}
const alias = Version.alias;
const other = new Version(stamp(7));
console.log(alias === Version.zero, alias.major, alias.prerelease[0], other.major, other.prerelease[0], alias.startedAt, other.startedAt, calls, typeof Version);
`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "true 3 0 7 default 2 3 3 function\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestUnsupportedConstructorForms(t *testing.T) {
	for _, tc := range []struct{ name, source, message string }{
		{"derived", "class A {} class B extends A { constructor() { super(); } } new B()", "unsupported derived constructor"},
		{"parameter property", "class A { constructor(readonly value: number) {} } new A(1)", "unsupported constructor parameter property"},
		{"early static read", "class A { static early=A.later; static later=1; }", "unknown field later"},
		{"explicit return", "class A { constructor(){ return {x: 'replacement'}; } } const a=new A()", "unsupported constructor return"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.source), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.HasPrefix(got.stderr, "input.ts:1:") ||
				!strings.Contains(got.stderr, tc.message) {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatalf("rejected build left an artifact: %v", err)
			}
		})
	}
}
