package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const catchRecordSource = `const clock = require('node:perf_hooks').performance;
function bomb() { console.log('operand'); throw new TypeError('record field'); }
function pick(mode) {
    try {
        if (Object.is(mode,'bad')) return {enabled:false, seen:bomb(), performance:clock};
        if (Object.is(mode,'normal')) return {enabled:false, seen:undefined, performance:clock};
    } catch(e) {
        console.log('handler',e.name,e.message);
        return {performance:clock, seen:undefined, enabled:true};
    }
    console.log('outer fallback',mode);
    return {enabled:true, seen:undefined, performance:clock};
}
function inspect(record) {
    const {enabled,performance}=record;
    console.log('shape',Object.keys(record).join(','),enabled,performance===clock);
}
const a=pick('normal'); const b=pick('bad'); const c=pick('fallback');
inspect(a); inspect(b); inspect(c);
console.log('identity',a!==b,b!==c,a.performance===b.performance);
const alias=a;
console.log('own before',Object.hasOwn(alias,'seen'),a.seen===undefined);
alias.seen=false;
console.log('stored',a.seen,Object.hasOwn(b,'seen'),b.seen===undefined);
delete alias.seen;
console.log('own after',Object.hasOwn(a,'seen'),Object.hasOwn(b,'seen'));`

func TestCatchReturnRecordMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(catchRecordSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	const expected = "operand\nhandler TypeError record field\nouter fallback fallback\nshape enabled,seen,performance false true\nshape performance,seen,enabled true true\nshape enabled,seen,performance true true\nidentity true true true\nown before true true\nstored false true true\nown after false true\n"
	if ref != (result{stdout: expected}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(catchRecordSource), 0600)
	built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if built != (result{}) {
		t.Fatal(built)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestCatchReturnRecordBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, src, reason string }{
		{"undefined join", `function f(x) {try {if(Object.is(x,1)) return {a:1};} catch{} return undefined;} f(1);`, "unsupported mixed catch-return result tags"},
		{"different key", `function f(x) {try {if(Object.is(x,1)) return {a:1};} catch{} return {b:1};} f(1);`, "incompatible catch-return record shapes"},
		{"missing key versus undefined", `function f(x) {try {if(Object.is(x,1)) return {a:1,b:undefined};} catch{} return {a:1};} f(1);`, "incompatible catch-return record shapes"},
		{"different field tag", `function f(x) {try {if(Object.is(x,1)) return {a:1};} catch{} return {a:false};} f(1);`, "incompatible catch-return record shapes"},
		{"unknown alias", `function f(){const r={a:1};try{return r;}catch{}return {a:2};}f();`, "unsupported non-scalar catch return"},
		{"shape getter", `function f(){try{return {get a(){return 1;}};}catch{}return {a:1};} f();`, "unsupported catch-return operand"},
		{"record spread", `function f(){const r={a:1};try{return {...r};}catch{}return {a:1};} f();`, "unsupported catch-return operand"},
		{"nested object", `function f(){try{return {a:{x:1}};}catch{} return {a:{x:1}};} f();`, "unsupported catch-return operand"},
		{"unknown host alias", `const clock={timeOrigin:0};function f(k){try{if(Object.is(k,1))return {performance:clock};}catch{}return {performance:clock};}f(1);`, "unsupported catch-return record field performance"},
		{"computed property", `function f(){try{return {['a']:1};}catch{} return {a:1};} f();`, "unsupported catch-return operand"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--host=node-cjs")
			if r.status != 1 || r.stdout != "" || !strings.Contains(r.stderr, "input.ts:") || !strings.Contains(r.stderr, tc.reason) {
				t.Fatal(r)
			}
			if b, e := os.ReadFile(out); e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}
