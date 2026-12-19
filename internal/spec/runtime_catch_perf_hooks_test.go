package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const caughtPerfNodeSource = `const outside = require('node:perf_hooks').performance;
function check(flag) {
  const performance = 'outer';
  try {
    console.log('start',flag);
    if (Object.is(flag,true)) throw new Error('before binding');
    const {performance} = require('perf_hooks');
    const alias = performance;
    console.log('initialized',typeof performance,alias===outside);
  } catch (e) {
    console.log('caught',e.name,e.message);
  }
  console.log('end',performance);
}
function opposite() {
  const outside = require('perf_hooks').performance;
  try {
    const {performance} = require('node:perf_hooks');
    console.log('prefixed',performance===outside);
  } catch { console.log('unexpected'); }
}
check(true); check(false); opposite();`

func TestRuntimeCatchPerfHooksIdentityAndPaths(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(caughtPerfNodeSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref != (result{stdout: "start true\ncaught Error before binding\nend outer\nstart false\ninitialized object true\nend outer\nprefixed true\n"}) {
		t.Fatal(ref)
	}
	src := strings.Replace(caughtPerfNodeSource, "const {performance} = require('perf_hooks');",
		"const {performance} = (require('perf_hooks') as any);", 1)
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if built != (result{}) {
		t.Fatal(built)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCatchPerfHooksBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct {
		name, src, reason string
		opts              []string
	}{
		{"parameter shadow", `function f(require){try {const {performance}=require("perf_hooks");}catch {}} f(()=>42);`, "unsupported effect inside catch region", nil},
		{"local TDZ", `function f(){try {const {performance}=require("perf_hooks"); const require=0; } catch{}} f();`, "unsupported dynamic const object binding", nil},
		{"handler shadow", `function f(){try {throw new Error("x");} catch(require){const {performance}=require("perf_hooks");}} f();`, "unsupported effect inside catch region", nil},
		{"other module", `function f(){try {const {performance}=require("node:fs");}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"computed specifier", `function f(){const id="perf_hooks";try {const {performance}=require(id);}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"same prefix only", `function f(){try {const {performance}=require("node:node:perf_hooks");}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"aliased loader", `function f(){const r=require;try {const {performance}=r("perf_hooks");}catch {}} f();`, "unknown name require", nil},
		{"renamed property", `function f(){try {const {performance:p}=require("perf_hooks");}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"additional property", `function f(){try {const {performance,foo}=require("perf_hooks");}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"mutable property", `function f(){try {let {performance}=require("perf_hooks");}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"capture", `function f(){try {const {performance}=require("perf_hooks");const capture=()=>performance;}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"no return merge", `function f(){try {const {performance}=require("perf_hooks");if(performance){return {performance};}}catch {}} f();`, "unsupported abrupt completion across catch", nil},
		{"no general call", `function f(){try {const {performance}=require("perf_hooks");performance.now();}catch {}} f();`, "unsupported effect inside catch region", nil},
		{"default host", `function f(){try {const {performance}=require("perf_hooks");}catch {}} f();`, "unsupported effect inside catch region", []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			opts := tc.opts
			if opts == nil {
				opts = []string{"--host=node-cjs"}
			}
			got := execute(t, dir, false, cli, append([]string{"build", "input.ts", "-o", "app"}, opts...)...)
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if data, err := os.ReadFile(out); err != nil || string(data) != "unchanged" {
				t.Fatalf("destination modified: %q %v", data, err)
			}
		})
	}
}
