package front

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleID(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "state.ts"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(dir, "input.ts")
	a, e := ModuleID(file, "./state.ts", 2, 3)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ModuleID(file, "./lib/../state.ts", 2, 3)
	if e != nil || a != b {
		t.Fatal(a, b, e)
	}
	if _, e = ModuleID(file, "./missing.ts", 2, 3); e == nil || !strings.Contains(e.Error(), "input.ts:2:3:") {
		t.Fatal(e)
	}
}

func TestModuleCycle(t *testing.T) {
	dir := t.TempDir()
	src := "import {y} from './b.ts'; export const x={}"
	for name, data := range map[string]string{"a.ts": src, "b.ts": "import {x} from './a.ts';export const y=x"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := Compile(filepath.Join(dir, "a.ts"), src); e == nil || !strings.Contains(e.Error(), "cycle") {
		t.Fatal(e)
	}
	if _, e := Compile("app.ts", "import {foo} from 'unmapped'"); e == nil || !strings.Contains(e.Error(), "unmapped") {
		t.Fatal(e)
	}
}

func TestAmbiguousStar(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"a.ts":     "export const x=1",
		"b.ts":     "export const x=2",
		"index.ts": "export * from './a.js';export * from './b.js'",
	} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, src := range []string{
		"import {x} from './index.js'",
		"import * as a from './a.js'; a.x=3",
		"import * as a from './a.js'; delete a.x",
	} {
		if p, e := Compile(filepath.Join(dir, "entry.ts"), src); p != nil || e == nil {
			t.Fatal(src, p, e)
		}
	}
}
