package spec

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var namedCapturedFrames = regexp.MustCompile(`(?m)^    at (leaf|bridge|outer|fail|assert) \((?:.*[/\\])?input\.ts:([0-9]+):([0-9]+)\)$`)

func capturedFrames(s string) []string {
	var frames []string
	for _, match := range namedCapturedFrames.FindAllStringSubmatch(s, -1) {
		frames = append(frames, strings.Join(match[1:], ":"))
	}
	return frames
}

func TestCaptureStackTraceConfinedTarget(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	cli := compiler(t)
	for _, tc := range []struct{ name, sentinel, want string }{
		{"omitted", "", "leaf,bridge,outer"},
		{"current", ",leaf", "bridge,outer"},
		{"ancestor", ",bridge", "outer"},
		{"inactive", ",absent", ""},
		{"nonfunction", ",42", "leaf,bridge,outer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "function absent() {}\nfunction leaf(){\n" +
				" const err = new Error(\"captured\");\n" +
				" console.log(typeof Error.captureStackTrace);\n" +
				" if ((Error as any).captureStackTrace) Error.captureStackTrace(err" + tc.sentinel + ");\n" +
				" console.log(err.stack);\n throw err;\n}\n" +
				"function bridge(){  leaf(); }\nfunction outer(){  bridge(); }\nouter();"
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
			ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
			if ref.status != 1 || !strings.HasPrefix(ref.stdout, "function\nError: captured\n") ||
				!strings.Contains(ref.stderr, "\nError: captured\n") && !strings.Contains(ref.stderr, "\n[Error: captured]\n") {
				t.Fatalf("Node %#v", ref)
			}
			want := capturedFrames(ref.stdout)
			names := make([]string, 0, len(want))
			for _, frame := range want {
				names = append(names, strings.SplitN(frame, ":", 2)[0])
			}
			if strings.Join(names, ",") != tc.want || !reflect.DeepEqual(want, capturedFrames(ref.stderr)) {
				t.Fatalf("unexpected Node frames %v: %s", want, ref.stderr)
			}
			got := execute(t, t.TempDir(), true, native(t, cli, src))
			if got.status != 1 || !strings.HasPrefix(got.stdout, "function\nError: captured\n") ||
				!strings.HasPrefix(got.stderr, "Error: captured\n") ||
				!reflect.DeepEqual(want, capturedFrames(got.stdout)) || !reflect.DeepEqual(want, capturedFrames(got.stderr)) {
				t.Fatalf("named frames Node=%v native stdout=%v stderr=%v; Node=%d native=%d", want, capturedFrames(got.stdout), capturedFrames(got.stderr), ref.status, got.status)
			}
		})
	}
}

func TestCaptureStackTraceFailureArm(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	src := "function fail(sentinel){\n const e = new Error(\"taken\");\n" +
		" if ((Error as any).captureStackTrace) (Error as any).captureStackTrace(e, sentinel || fail);\n" +
		" throw e;\n}\nfunction assert(ok){ if (!ok) fail(assert); }\n" +
		"function outer(){ assert(Object.is(1,2)); }\nouter();"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	want := capturedFrames(ref.stderr)
	if ref.status != 1 || got.status != 1 || ref.stdout != "" || got.stdout != "" ||
		len(want) != 1 || !strings.HasPrefix(want[0], "outer:") || !reflect.DeepEqual(want, capturedFrames(got.stderr)) ||
		!strings.HasPrefix(got.stderr, "Error: taken\n") {
		t.Fatalf("Node %#v, native %#v", ref, got)
	}
}

func TestCaptureStackTraceBoundaries(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	cli := compiler(t)
	for _, tc := range []struct{ name, src, reason string }{
		{"primitive target", "function f(){ Error.captureStackTrace(1); } f();", "unsupported captureStackTrace target"},
		{"escaped plain object", "function f(){ const e={}; Error.captureStackTrace(e); console.log(e.stack); } f();", "unsupported captureStackTrace target"},
		{"conditional owner", "function f(){ const e = new Error(\"e\"); if(Object.is(1,1)) Error.captureStackTrace(e); throw e; } f();", "unsupported captureStackTrace target"},
		{"general API value", "console.log(Error.captureStackTrace);", "unknown name Error"},
		{"shadow", "function f(){ const Error={captureStackTrace:1}; Error.captureStackTrace({}); } f();", "unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			got := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:") || !strings.Contains(got.stderr, tc.reason) {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}

func TestCaptureStackTraceArrowFrameNames(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "function leaf(){\n const e = new Error('arrow');\n Error.captureStackTrace(e, leaf);\n console.log(e.stack);\n}\n" +
		"const named = () => leaf();\n" +
		"function invoke(cb){ cb(); }\n" +
		"named();\n" +
		"invoke(() => leaf());"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	frames := regexp.MustCompile(`(?m)^    at (named \(|invoke \()?(?:.*[/\\])?input\.ts:([0-9]+):([0-9]+)\)?$`)
	parse := func(s string) []string {
		var keep []string
		for _, m := range frames.FindAllStringSubmatch(s, -1) {
			// Ignore the module's synthetic CommonJS frame in Node versus the
			// source-only top frame of a standalone native executable.
			if m[2] == "8" || m[2] == "9" && m[3] == "1" {
				continue
			}
			keep = append(keep, strings.Join(m[1:], ":"))
		}
		return keep
	}
	want := parse(ref.stdout)
	if ref.status != 0 || got.status != 0 || ref.stderr != "" || got.stderr != "" ||
		len(want) != 3 || !strings.HasPrefix(want[0], "named ") || !strings.HasPrefix(want[1], ":9:") ||
		!strings.HasPrefix(want[2], "invoke ") || !reflect.DeepEqual(want, parse(got.stdout)) {
		t.Fatalf("Node %v (%#v), native %v (%#v)", want, ref, parse(got.stdout), got)
	}
}

// The diagnostic must identify the unsupported constructor frame and retain
// the original capture site, not claim an anonymous function or hide a frame.
func TestCaptureStackTraceDoesNotInferAliasedConstructor(t *testing.T) {
	const src = "function fail(sentinel) {\n" +
		" const e = new Error('constructor');\n" +
		" Error.captureStackTrace(e, sentinel);\n" +
		" throw e;\n" +
		"}\n" +
		"function assert(ok) { if (!ok) fail(assert); }\n" +
		"class Example {\n" +
		" constructor(n: number) { assert(Object.is(n, 1)); }\n" +
		"}\n" +
		"const Alias = Example;\n" +
		"const instance = new Alias(0);\n"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	target := filepath.Join(dir, "app")
	write(t, target, []byte("keep"), 0600)
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" {
		t.Fatal(got)
	}
	for _, detail := range []string{
		"input.ts:3:2: unsupported source frame in captureStackTrace: non-direct-call",
		"definition Constructor at input.ts:8:2 (ClassDeclaration>SourceFile)",
		"call NewExpression at input.ts:11:18 (VariableDeclaration>VariableDeclarationList>VariableStatement>SourceFile)",
	} {
		if !strings.Contains(got.stderr, detail) {
			t.Fatalf("missing %q: %s", detail, got.stderr)
		}
	}
	if b, e := os.ReadFile(target); e != nil || string(b) != "keep" {
		t.Fatalf("destination modified: %q %v", b, e)
	}
}

func TestCaptureStackTraceNamedConstructor(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "function fail(sentinel) {\n const e = new TypeError('ctor');\n Error.captureStackTrace(e, sentinel);\n console.log(\"captured\");\n throw e;\n}\n" +
		"function assert(ok) { if (!ok) fail(assert); }\n" +
		"class Example {\n constructor(n: number) { assert(Object.is(n, 1)); }\n}\nconst instance = new Example(0);"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	const label = "    at new Example ("
	constructor := func(s string) string {
		for _, line := range strings.Split(s, "\n") {
			i := strings.LastIndex(line, "input.ts:")
			if strings.HasPrefix(line, label) && i >= 0 {
				return line[i:]
			}
		}
		return ""
	}
	want := constructor(ref.stderr)
	if ref.status != 1 || got.status != 1 ||
		ref.stdout != "captured\n" || got.stdout != ref.stdout ||
		!strings.HasPrefix(got.stderr, "TypeError: ctor\n") || !strings.HasPrefix(want, "input.ts:9:") ||
		constructor(got.stderr) != want ||
		strings.Contains(got.stderr, "at assert (") || strings.Contains(got.stderr, "at fail (") {
		t.Fatalf("Node=%#v native=%#v", ref, got)
	}
}

func TestCaptureStackTraceRealStaticInitializer(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const src = "function fail(sentinel) {\n const e = new Error('field');\n Error.captureStackTrace(e, sentinel);\n console.log(e.stack);\n throw e;\n}\n" +
		"function init(){ fail(init); }\n" +
		"class Example {\n static readonly field: string = init();\n}\n"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	const label = "    at Example.<static_initializer> ("
	initializer := func(s string) string {
		for _, line := range strings.Split(s, "\n") {
			i := strings.LastIndex(line, "input.ts:")
			if strings.HasPrefix(line, label) && i >= 0 {
				return line[i:]
			}
		}
		return ""
	}
	want := initializer(ref.stdout)
	if ref.status != 1 || got.status != 1 || !strings.HasPrefix(want, "input.ts:9:") ||
		initializer(ref.stderr) != want || initializer(got.stdout) != want || initializer(got.stderr) != want ||
		!strings.HasPrefix(ref.stdout, "Error: field\n") || !strings.HasPrefix(got.stdout, "Error: field\n") ||
		!strings.HasPrefix(got.stderr, "Error: field\n") ||
		strings.Count(got.stderr, "\n    at ") != 1 || strings.Contains(got.stderr, "at init (") || strings.Contains(got.stderr, "at fail (") {
		t.Fatalf("Node=%#v native=%#v", ref, got)
	}
}
