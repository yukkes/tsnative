package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const performanceMarkSource = `const perf = require('node:perf_hooks').performance;
const other = require('perf_hooks').performance;
console.log('methods', typeof perf.mark, perf.mark === other.mark, typeof perf.clearMarks, perf.clearMarks !== perf.mark);
let reads = 0;
function name() { reads++; console.log('name', reads); return 'same'; }
const from = perf.now();
const first = globalThis.performance.mark(name());
const second = other.mark(name());
const alias = first;
const to = perf.now();
console.log('entry', first.name, first.entryType, typeof first.startTime, first.duration, first.detail === null);
console.log('own', Object.keys(first).length, Object.hasOwn(first, 'name'), Object.hasOwn(first, 'detail'));
console.log('timing', first.startTime >= from, second.startTime >= first.startTime, to >= second.startTime);
console.log('identity', reads, alias === first, Object.is(first, second), first !== second);
console.log('clear', typeof perf.clearMarks(name()), typeof perf.clearMarks(undefined), typeof perf.clearMarks());
console.log('retained', alias.name, alias === first, reads);`

const performanceMarkThrowSource = `const perf = require('perf_hooks').performance;
function source() { console.log('before throw'); throw new Error('name failed'); return 'name'; }
perf.mark(source());
console.log('not reached');`

func TestNodePerformanceMarkMatchesStockNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cts"), []byte(performanceMarkSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cts")
	if ref != (result{stdout: "methods function true function true\nname 1\nname 2\nentry same mark number 0 true\nown 0 false false\ntiming true true true\nidentity 2 true false true\nname 3\nclear undefined undefined undefined\nretained same true 3\n"}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(performanceMarkSource), 0600)
	built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if built != (result{}) {
		t.Fatal(built)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestNodePerformanceMarkOperandThrow(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cts"), []byte(performanceMarkThrowSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cts")
	if ref.status != 1 || ref.stdout != "before throw\n" || !strings.Contains(ref.stderr, "Error: name failed") {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(performanceMarkThrowSource), 0600)
	if built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs"); built != (result{}) {
		t.Fatal(built)
	}
	got := execute(t, t.TempDir(), true, filepath.Join(dir, "app"))
	if got.status != ref.status || got.stdout != ref.stdout || !strings.Contains(got.stderr, "Error: name failed") {
		t.Fatal(got)
	}
}

func TestNodePerformanceMarkBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct {
		name, suffix, reason string
	}{
		{"missing name", "perf.mark();", "expects one string name and no options"},
		{"options", "perf.mark('x', {});", "expects one string name and no options"},
		{"number coercion", "perf.mark(123);", "expects a proven string name"},
		{"null coercion", "perf.mark(null);", "expects a proven string name"},
		{"undefined name", "perf.mark(undefined);", "expects a proven string name"},
		{"object coercion", "perf.mark({toString(){return 'x';}});", "expects a proven string name"},
		{"clear null coercion", "perf.clearMarks(null);", "expects a proven string name or undefined"},
		{"clear arity", "perf.clearMarks('x','y');", "expects at most one name"},
		{"detached", "const mark=perf.mark; mark('x');", "unsupported non-callable value"},
		{"optional", "perf?.mark('x');", "unsupported Node perf_hooks call mark"},
		{"entry inspection", "console.log(perf.mark('x'));", "unsupported object display"},
		{"entry serialization", "JSON.stringify(perf.mark('x'));", "unsupported Node perf_hooks serialization"},
		{"unknown member", "console.log(perf.mark('x').toJSON);", "unsupported Node perf_hooks field toJSON"},
		{"entry write", "const mark=perf.mark('x'); mark.name='y';", "unsupported expression"},
		{"observer", "perf.getEntriesByType('mark');", "unsupported Node perf_hooks call getEntriesByType"},
		{"measure options", "perf.measure('x',{start:0});", "expects a proven user mark name or undefined"},
		{"measure clear coercion", "perf.clearMeasures(null);", "expects a proven string name or undefined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte("const perf=require('perf_hooks').performance;\n"+tc.suffix), 0600)
			write(t, filepath.Join(dir, "app"), []byte("unchanged"), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--host=node-cjs")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:2:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if data, err := os.ReadFile(filepath.Join(dir, "app")); err != nil || string(data) != "unchanged" {
				t.Fatalf("destination modified: %q %v", data, err)
			}
		})
	}
}

func TestNodePerformanceMarkReservedNamesMatchNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	for _, method := range []string{"mark", "clearMarks"} {
		t.Run(method, func(t *testing.T) {
			const name = "loopStart"
			const message = "The argument 'name' is invalid. Received '" + name + "'"
			src := "const perf=require('perf_hooks').performance;\nfunction arg(){console.log('arg');return '" + name + "';}\nperf." + method + "(arg());\nconsole.log('not reached');\n"
			dir := t.TempDir()
			write(t, filepath.Join(dir, "oracle.cjs"), []byte(src), 0600)
			ref := execute(t, dir, false, "node", "oracle.cjs")
			if ref.status != 1 || ref.stdout != "arg\n" || !strings.Contains(ref.stderr, "TypeError [ERR_INVALID_ARG_VALUE]: "+message) {
				t.Fatal(ref)
			}
			write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
			built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
			if built != (result{}) {
				t.Fatal(built)
			}
			got := execute(t, t.TempDir(), true, filepath.Join(dir, "app"))
			if got != (result{status: ref.status, stdout: ref.stdout, stderr: "TypeError: " + message + "\n"}) {
				t.Fatal(got)
			}
		})
	}
}
