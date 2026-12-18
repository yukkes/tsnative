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
