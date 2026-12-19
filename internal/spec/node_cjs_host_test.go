package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nodeCJSQueueSource = "function track(x){ console.log(x); return x; }\n" +
	"let captured = 'old';\n" +
	"console.log(typeof process, typeof process.nextTick, typeof process.browser);\n" +
	"if (typeof process === 'object' && !!process.nextTick && !process.browser) console.log('capability');\n" +
	"Promise.resolve().then(() => { track('micro1'); process.nextTick(() => track('tick from micro')); Promise.resolve().then(() => track('micro child')); });\n" +
	"process.nextTick((x,y) => { console.log('tick1', x, y, captured); process.nextTick(() => track('tick child')); Promise.resolve().then(() => track('micro from tick')); }, track('arg1'), track('arg2'));\n" +
	"process.nextTick(() => track('tick2'));\n" +
	"captured = 'late';\ntrack('sync end');\n"

func buildNodeCJS(t *testing.T, cli, src string) (result, string, string) {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--host=node-cjs")
	if got != (result{}) {
		t.Fatal(got)
	}
	return ref, dir, filepath.Join(dir, "app")
}

func TestNodeCJSNextTickQueueMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	ref, _, app := buildNodeCJS(t, compiler(t), nodeCJSQueueSource)
	want := result{stdout: "object function undefined\ncapability\narg1\narg2\nsync end\ntick1 arg1 arg2 late\ntick2\ntick child\nmicro1\nmicro from tick\nmicro child\ntick from micro\n"}
	if ref != want {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, app)); e != nil {
		t.Fatal(e)
	}
}

func TestNodeCJSNextTickArgumentExceptionDoesNotRunCallback(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "function fail() { console.log('arg'); throw new Error('stop'); }\nprocess.nextTick(() => console.log('incorrect'), fail());\nconsole.log('late');"
	ref, _, app := buildNodeCJS(t, compiler(t), src)
	got := execute(t, t.TempDir(), true, app)
	if ref.status != 1 || ref.stdout != "arg\n" || !strings.Contains(ref.stderr, "Error: stop") ||
		got != (result{status: 1, stdout: "arg\n", stderr: "Error: stop\n"}) {
		t.Fatal(ref, got)
	}
}

func TestNodeCJSNextTickRespectsLexicalProcess(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "const process={nextTick(f){f();}};\nprocess.nextTick(() => console.log('local'));\nconsole.log('after');"
	ref, _, app := buildNodeCJS(t, compiler(t), src)
	if ref != (result{stdout: "local\nafter\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, app)); e != nil {
		t.Fatal(e)
	}
}

func TestNodeCJSNextTickBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct {
		name, file, src, reason string
		opts                    []string
	}{
		{"default", "input.ts", "console.log(typeof process);", "unknown name process", nil},
		{"lexical TDZ", "input.ts", "function f(){ console.log(typeof process); const process={}; } f();", "unknown name process", []string{"--host=node-cjs"}},
		{"unimplemented require", "input.ts", "console.log(typeof require);", "unsupported Node CJS host binding require", []string{"--host=node-cjs"}},
		{"unknown name", "input.ts", "console.log(typeof unboundHostName);", "unknown name unboundHostName", []string{"--host=node-cjs"}},
		{"ambient host", "input.ts", "declare const unboundHostName: any; console.log(typeof unboundHostName);", "unknown name unboundHostName", []string{"--host=node-cjs"}},
		{"ESM extension", "input.mts", "process.nextTick(()=>console.log('bad'));", "Node CJS profile does not accept an explicit ES module", []string{"--host=node-cjs"}},
		{"ESM syntax", "input.ts", "export {}; process.nextTick(()=>console.log('bad'));", "requires a synchronous CJS entry", []string{"--host=node-cjs"}},
		{"opaque callback", "input.ts", "process.nextTick('bad');", "unsupported process.nextTick callback", []string{"--host=node-cjs"}},
		{"property mutation", "input.ts", "process.browser=true;", "unknown name process", []string{"--host=node-cjs"}},
		{"dynamic schedule", "input.ts", "if(Object.is(1,1)) process.nextTick(()=>console.log('bad'));", "unsupported dynamic branch effect", []string{"--host=node-cjs"}},
		{"unbounded jobs", "input.ts", "function spin(){process.nextTick(spin);} process.nextTick(spin);", "unsupported unbounded job queue", []string{"--host=node-cjs"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, tc.file), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			args := append([]string{"build", tc.file, "-o", "app"}, tc.opts...)
			got := execute(t, dir, false, cli, args...)
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.file+":") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if b, e := os.ReadFile(out); e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}

func TestNodeCJSProcessTypeOnlyCastDoesNotChangeReceiver(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	const nodeSrc = "if (!process.browser && typeof process.nextTick === 'function') process.nextTick(() => console.log('tick'));\nconsole.log('sync');"
	const tsSrc = "if (!(process as any).browser && typeof (process as any).nextTick === 'function') (process as any).nextTick(() => console.log('tick'));\nconsole.log('sync');"
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(nodeSrc), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref != (result{stdout: "sync\ntick\n"}) {
		t.Fatal(ref)
	}
	write(t, filepath.Join(dir, "input.ts"), []byte(tsSrc), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
	if got != (result{}) {
		t.Fatal(got)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
		t.Fatal(e)
	}
}

func TestNodeCJSAssertionDoesNotReplaceEvaluatedReceiver(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	for _, tc := range []struct {
		name, js, ts string
		want         result
	}{
		{"normal",
			"function f(){console.log('receiver'); return {browser:false};}\nconsole.log(typeof f().browser);",
			"function f(){console.log('receiver'); return {browser:false};}\nconsole.log(typeof (f() as any).browser);",
			result{stdout: "receiver\nboolean\n"}},
		{"throws",
			"function f(){console.log('receiver'); throw new Error('boundary'); return {browser:false};}\nconsole.log(f().browser);",
			"function f(){console.log('receiver'); throw new Error('boundary'); return {browser:false};}\nconsole.log((f() as any).browser);",
			result{stdout: "receiver\n", stderr: "Error: boundary\n", status: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "oracle.cjs"), []byte(tc.js), 0600)
			ref := execute(t, dir, false, "node", "oracle.cjs")
			if ref.status != tc.want.status || ref.stdout != tc.want.stdout ||
				tc.want.stderr == "" && ref.stderr != "" || !strings.Contains(ref.stderr, tc.want.stderr) {
				t.Fatal(ref)
			}
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.ts), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app", "--host=node-cjs")
			if got != (result{}) {
				t.Fatal(got)
			}
			if result := execute(t, t.TempDir(), true, filepath.Join(dir, "app")); result != tc.want {
				t.Fatal(result)
			}
		})
	}
}

func TestNodeCJSAssertionStillRejectsUnknownOrTDZ(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ src, reason string }{
		{"console.log(typeof (unknownHost as any).browser);", "unknown name unknownHost"},
		{"function local(){ console.log(typeof (process as any)); const process={browser:true}; } local();", "unknown name process"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
		got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app", "--host=node-cjs")
		if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
			t.Fatal(got)
		}
		if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
			t.Fatal(e)
		}
	}
}
