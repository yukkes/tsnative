package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ambientPerformanceSource = `declare const performance: unknown;
const clock=require('node:perf_hooks').performance;
console.log('stock',typeof performance,performance===clock,globalThis.performance===clock);
const before=clock.now();
const after=globalThis.performance.now();
console.log('clock',typeof performance.timeOrigin,after>=before);
function lexical(){
    const performance={number:42};
    console.log('lexical',performance.number,performance===clock,globalThis.performance===clock);
}
lexical();
function realm(globalThis){
    console.log('lexical receiver',globalThis.performance===clock,typeof globalThis.performance);
}
realm({performance:undefined});`

func TestNodeAmbientPerformanceMatchesStockNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cts"), []byte(ambientPerformanceSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cts")
	if ref != (result{stdout: "stock object true true\nclock number true\nlexical 42 false true\nlexical receiver false undefined\n"}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(ambientPerformanceSource), 0600)
	built := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if built != (result{}) {
		t.Fatal(built)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestNodeAmbientPerformanceBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct {
		name, file, src, reason string
		options                 []string
	}{
		{"default", "input.ts", "console.log(typeof performance);", "unknown name performance", []string{}},
		{"explicit ESM", "input.mts", "console.log(typeof performance);", "Node CJS profile does not accept an explicit ES module", nil},
		{"TDZ name", "input.ts", "function f(){ console.log(typeof performance); const performance=0; } f();", "unknown name performance", nil},
		{"TDZ receiver", "input.ts", "function f(){ console.log(typeof globalThis.performance); const globalThis={}; } f();", "unknown name globalThis", nil},
		{"arbitrary receiver", "input.ts", "const realm=globalThis; console.log(realm.performance);", "unknown name globalThis", nil},
		{"different global", "input.ts", "console.log(typeof globalThis.crypto);", "unknown name globalThis", nil},
		{"override", "input.ts", "globalThis.performance={now:()=>1};", "unknown name globalThis", nil},
		{"override unqualified", "input.ts", "performance={now:()=>1};", "expected mutable binding", nil},
		{"delete", "input.ts", "delete globalThis.performance;", "unknown name globalThis", nil},
		{"define getter", "input.ts", "Object.defineProperty(globalThis,'performance',{get:()=>42});", "unknown name Object", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, tc.file), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			opts := tc.options
			if opts == nil {
				opts = []string{"--host=node-cjs"}
			}
			r := execute(t, dir, false, cli, append([]string{"build", tc.file, "-o", "app"}, opts...)...)
			if r.status != 1 || r.stdout != "" || !strings.Contains(r.stderr, tc.file+":") || !strings.Contains(r.stderr, tc.reason) {
				t.Fatal(r)
			}
			if data, err := os.ReadFile(out); err != nil || string(data) != "unchanged" {
				t.Fatalf("destination modified: %q %v", data, err)
			}
		})
	}
}
