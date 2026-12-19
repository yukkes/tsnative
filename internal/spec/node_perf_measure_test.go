package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const performanceMeasureSource = `const p=require('perf_hooks').performance;
const other=require('node:perf_hooks').performance;
const a=p.mark('begin');
const b=p.mark('end');
const c=p.mark('begin');
function aName() { console.log('measure name'); return 'dup'; }
function aStart() { console.log('start name'); return 'begin'; }
function aEnd() { console.log('end name'); return 'end'; }
const backward=p.measure(aName(),aStart(),aEnd());
const forward=other.measure('dup','end','begin');
const alias=backward;
console.log('methods',typeof p.measure,p.measure===other.measure,typeof p.clearMeasures,p.clearMeasures===other.clearMeasures);
console.log('entry',backward.name,backward.entryType,typeof backward.startTime,typeof backward.duration,backward.detail===null);
console.log('own',Object.keys(backward).length,Object.hasOwn(backward,'duration'),Object.hasOwn(backward,'name'));
console.log('identity',backward===alias,forward!==backward,backward.startTime===c.startTime,forward.startTime===b.startTime,backward.duration<=0,forward.duration>=0);
const now=p.now();
const omitted=p.measure('omitted');
const undef=p.measure('undef',undefined,undefined);
const startOnly=p.measure('startOnly','begin');
const endOnly=p.measure('endOnly',undefined,'end');
console.log('optional',omitted.startTime===0,omitted.duration>=now,undef.duration>=omitted.duration,startOnly.startTime===c.startTime,startOnly.duration>=0,endOnly.startTime===0,endOnly.duration===b.startTime);
console.log('clear',typeof p.clearMeasures('dup'),typeof p.clearMeasures(undefined),typeof p.clearMeasures(),backward.name,alias===backward);
console.log('marks intact',p.measure('still works','begin','end').startTime===c.startTime,a.startTime<=c.startTime);`

func TestNodePerformanceMeasureMatchesStockNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	d := t.TempDir()
	write(t, filepath.Join(d, "oracle.cts"), []byte(performanceMeasureSource), 0600)
	ref := execute(t, d, false, "node", "oracle.cts")
	if ref != (result{stdout: "measure name\nstart name\nend name\nmethods function true function true\nentry dup measure number number true\nown 0 false false\nidentity true true true true true true\noptional true true true true true true true\nclear undefined undefined undefined dup true\nmarks intact true true\n"}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(d, "in.ts"), []byte(performanceMeasureSource), 0600)
	if got := execute(t, d, false, compiler(t), "build", "in.ts", "-o", "app", "--host=node-cjs"); got != (result{}) {
		t.Fatal(got)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(d, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestNodePerformanceMeasureLookupExceptionMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	for _, tc := range []struct{ label, setup, start, end, missing string }{
		{"end wins", "", "first", "second", "second"},
		{"start missing", "p.mark('second');", "first", "second", "first"},
		{"cleared", "p.mark('first'); p.mark('second'); p.clearMarks('first');", "first", "second", "first"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			src := "const p=require('node:perf_hooks').performance;\n" + tc.setup + "\nfunction from(){console.log('from');return '" + tc.start + "';}\nfunction to(){console.log('to');return '" + tc.end + "';}\np.measure('failed',from(),to());\nconsole.log('unreachable');"
			want := "The \"" + tc.missing + "\" performance mark has not been set"
			d := t.TempDir()
			write(t, filepath.Join(d, "oracle.cts"), []byte(src), 0600)
			ref := execute(t, d, false, "node", "oracle.cts")
			if ref.status != 1 || ref.stdout != "from\nto\n" || !strings.Contains(ref.stderr, "DOMException [SyntaxError]: "+want) {
				t.Fatal(ref)
			}
			write(t, filepath.Join(d, "in.ts"), []byte(src), 0600)
			if got := execute(t, d, false, compiler(t), "build", "in.ts", "-o", "app", "--host=node-cjs"); got != (result{}) {
				t.Fatal(got)
			}
			if got := execute(t, t.TempDir(), true, filepath.Join(d, "app")); got != (result{status: 1, stdout: ref.stdout, stderr: "SyntaxError: " + want + "\n"}) {
				t.Fatal(got)
			}
		})
	}
}

func TestNodePerformanceMeasureBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ label, src, reason string }{
		{"missing name", "p.measure();", "expects a string name and up to two user mark endpoints"},
		{"name type", "p.measure(42);", "expects a proven string measure name"},
		{"options", "p.measure('x',{start:'foo'});", "expects a proven user mark name or undefined"},
		{"numeric endpoint", "p.measure('x',1);", "expects a proven user mark name or undefined"},
		{"reserved endpoint", "const reserved='nodeStart';p.measure('x',reserved);", "unsupported Node process timing endpoint nodeStart"},
		{"reserved alias end", "const reserved='environment';p.measure('x',undefined,reserved);", "unsupported Node process timing endpoint environment"},
		{"reserved v8Start", "p.measure('x','v8Start');", "unsupported Node process timing endpoint v8Start"},
		{"reserved loopStart", "p.measure('x','loopStart');", "unsupported Node process timing endpoint loopStart"},
		{"reserved loopExit", "p.measure('x','loopExit');", "unsupported Node process timing endpoint loopExit"},
		{"reserved bootstrapComplete", "p.measure('x','bootstrapComplete');", "unsupported Node process timing endpoint bootstrapComplete"},
		{"runtime endpoint", "const endpoint=p.now()>0?'x':'y';p.measure('x',endpoint);", "expects a proven user mark name or undefined"},
		{"query", "console.log(typeof p.getEntriesByName);", "unsupported Node perf_hooks field getEntriesByName"},
		{"reflection", "const m=p.measure('x');console.log(m.constructor);", "unsupported Node perf_hooks field constructor"},
		{"detached", "const f=p.measure;f('x');", "unsupported non-callable value"},
		{"catch reflection", "try{p.measure('x','missing');}catch(e){console.log(e.code);}", "unsupported effect inside catch region"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			d := t.TempDir()
			write(t, filepath.Join(d, "in.ts"), []byte("const p=require('node:perf_hooks').performance;\n"+tc.src), 0600)
			write(t, filepath.Join(d, "app"), []byte("unchanged"), 0600)
			got := execute(t, d, false, cli, "build", "in.ts", "-o", "app", "--host=node-cjs")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "in.ts:2:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if bytes, err := os.ReadFile(filepath.Join(d, "app")); err != nil || string(bytes) != "unchanged" {
				t.Fatalf("destination modified: %q %v", bytes, err)
			}
		})
	}
}
