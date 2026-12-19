package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nodePerfClockSrc = `const bare = require('perf_hooks');
const named = require('node:perf_hooks');
function scoped() {
    const { performance } = (require('node:perf_hooks'));
    return performance;
}
const p = bare.performance;
const q = scoped();
const start = p.now();
const end = q.now();
console.log(typeof require, bare === named, p === q, typeof p.now, p.now === q.now);
console.log(typeof p.timeOrigin, p.timeOrigin === q.timeOrigin, p.timeOrigin > 0);
console.log(start >= 0, end >= start);
function shade(require) {return require('perf_hooks');}
console.log(shade((name) => name));`

func TestNodePerfHooksClockMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(nodePerfClockSrc), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref != (result{stdout: "function true true function true\nnumber true true\ntrue true\nperf_hooks\n"}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(nodePerfClockSrc), 0600)
	built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if built != (result{}) {
		t.Fatal(built)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestNodePerfHooksBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct {
		name, source, reason string
	}{
		{"alias", "const r=require; r('perf_hooks');", "unknown name require"},
		{"dynamic", "const id='perf_hooks'; require(id);", "expects one built-in string literal"},
		{"extra", "require('perf_hooks', 'unused');", "expects one built-in string literal"},
		{"spread", "require(...['perf_hooks']);", "expects one built-in string literal"},
		{"space", "require(' perf_hooks');", "unsupported Node CJS built-in specifier"},
		{"not exact", "require('node:node:perf_hooks');", "unsupported Node CJS built-in specifier"},
		{"path", "require('./perf_hooks');", "unsupported Node CJS built-in specifier"},
		{"npm", "require('source-map-support');", "unsupported Node CJS built-in specifier"},
		{"prefix only", "require('node:test');", "unsupported Node CJS built-in specifier"},
		{"mutation", "require('perf_hooks').performance.now = () => 0;", "unsupported expression"},
		{"reflect", "console.log(JSON.stringify({p:require('perf_hooks').performance}));", "unsupported Node perf_hooks serialization"},
		{"detached", "const f=require('perf_hooks').performance.now; f();", "unsupported non-callable value"},
		{"timeline query", "console.log(typeof require('perf_hooks').performance.getEntries);", "unsupported Node perf_hooks field getEntries"},
		{"overload", "require('perf_hooks').performance.now(1);", "unsupported Node perf_hooks call now"},
		{"lexical TDZ", "function f(){ console.log(typeof require); const require=()=>1; } f();", "unknown name require"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.source), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--host=node-cjs")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if b, err := os.ReadFile(out); err != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, err)
			}
		})
	}
	t.Run("explicit ESM", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.mts"), []byte("console.log(typeof require);"), 0600)
		got := execute(t, dir, false, cli, "build", "input.mts", "-o", "app", "--host=node-cjs")
		if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "Node CJS profile does not accept an explicit ES module") {
			t.Fatal(got)
		}
	})
	t.Run("default", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.ts"), []byte("console.log(typeof require);"), 0600)
		got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
		if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "unknown name require") {
			t.Fatal(got)
		}
	})
}
