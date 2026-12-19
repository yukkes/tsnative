package spec

import (
	"path/filepath"
	"testing"
)

func TestDeclareClassFieldHasNoRuntimePresence(t *testing.T) {
	src := "class Item { declare typeOnly: number; visible = 'present'; } const item = new Item(); console.log(Object.hasOwn(item, 'typeOnly'), Object.keys(item).join(','), item.visible);"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	if ref != (result{stdout: "false visible present\n"}) {
		t.Fatal(ref)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); err != nil {
		t.Fatal(err)
	}
}
