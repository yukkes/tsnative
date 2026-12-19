package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const localConstObjectSource = "function supply(){ console.log('rhs'); return {first:'one', second:{text:'original'}}; }\n" +
	"function run(){\n const {second, first} = supply();\n const alias = second;\n alias.text='changed';\n console.log(first, second.text);\n}\nrun();\n"

func TestLocalConstObjectNodeRHSOnceAndAlias(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(localConstObjectSource), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "rhs\none changed\n"}) {
		t.Fatal(ref)
	}
	got := execute(t, t.TempDir(), true, native(t, compiler(t), localConstObjectSource))
	if e := compare(ref, got); e != nil {
		t.Fatal(e)
	}
}

func TestLocalConstObjectTDZRejectsOuterFallback(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	const src = "const item = {item:'outer'};\nfunction f(){ const {item} = item; console.log(item); }\nf();\n"
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref.status != 1 || ref.stdout != "" || !strings.Contains(ref.stderr, "ReferenceError") {
		t.Fatal(ref)
	}
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:2:30: unknown name item") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}

func TestLocalConstObjectExplicitBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, source, reason string }{
		{"getter", "const p={get a(){console.log('getter'); return 'A';}}; const {a}=p; console.log(a);", "unsupported const object binding member a"},
		{"unknown presence", "const {a}={b:'B'}; console.log(a);", "unsupported const object binding member a"},
		{"null receiver", "const {a}=null; console.log(a);", "expected known plain object in const binding"},
		{"array receiver", "const {a}=['A']; console.log(a);", "expected known plain object in const binding"},
		{"default", "const {a=console.log('default')}={};", "unsupported declaration"},
		{"rest", "const {...rest}={a:'A'};", "unsupported declaration"},
		{"renamed", "const {a:b}={a:'A'};", "unsupported declaration"},
		{"nested", "const {a:{b}}={a:{b:'B'}};", "unsupported declaration"},
		{"mutable", "let {a}={a:'A'};", "unsupported declaration"},
		{"duplicate", "const a='outer'; const {a}={a:'inner'};", "duplicate binding a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte("function f(){ "+tc.source+" }\nf();\n"), 0600)
			dest := filepath.Join(dir, "app")
			write(t, dest, []byte("unchanged"), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:1:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			b, e := os.ReadFile(dest)
			if e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}

func TestLocalConstObjectSnapshotSurvivesAliasWritesAndDelete(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "function run(){\n const object = {kept:'before', explicit:undefined, gone:'remove'};\n" +
		" const alias = object;\n const {kept, explicit} = object;\n alias.kept = 'after'; delete alias.explicit;\n" +
		" console.log(kept, typeof explicit, alias.kept);\n delete alias.gone; alias.gone = 'reborn';\n" +
		" const {gone} = object; console.log(gone);\n" +
		" { const {kept} = alias; console.log(kept); }\n console.log(kept);\n}\nrun();"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	want := result{stdout: "before undefined after\nreborn\nafter\nbefore\n"}
	if ref != want {
		t.Fatal(ref)
	}
	if got := execute(t, t.TempDir(), true, native(t, compiler(t), src)); got != want {
		t.Fatalf("Node=%#v native=%#v", ref, got)
	}
}

func TestLocalConstObjectScopeStaysNarrow(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, src, why string }{
		{"top level", "const {a}={a:'A'}; console.log(a);", "unsupported declaration"},
		{"multiple declarations", "function f(){ const {a}={a:'A'}, b='B'; console.log(a,b); } f();", "unsupported declaration"},
		{"for initializer", "function f(){ for(const {a}={a:1}; a<2;) { console.log(a); break; } } f();", "unsupported for counter"},
		{"deleted own field", "function f(){ const p={a:'A'}; const alias=p; delete alias.a; const {a}=p; console.log(a); } f();", "unsupported const object binding member a"},
		{"inherited fallback after delete", "function f(){ const p={toString:'A'}; const alias=p; delete alias.toString; const {toString}=p; console.log(typeof toString); } f();", "unsupported const object binding member toString"},
		{"potential accessor effects", "function f(){ const p={a:'A',get b(){return 1;}}; const {a}=p; console.log(a); } f();", "unsupported const object provenance"},
		{"spread provenance", "function f(){ const p={...{a:'A'}}; const {a}=p; console.log(a); } f();", "unsupported const object provenance"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:1:") || !strings.Contains(got.stderr, tc.why) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
