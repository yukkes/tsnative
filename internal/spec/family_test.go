package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stageFiles(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for k, data := range files {
		if k != "stdout" {
			path := filepath.Join(dir, k)
			if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
				t.Fatal(e)
			}
			write(t, path, []byte(data), 0600)
		}
	}
	return dir
}
func replay(t *testing.T, cli, id string) {
	b, e := os.ReadFile("../../spec/" + id + ".txtar")
	if e != nil {
		t.Fatal(e)
	}
	files, e := archive(string(b))
	if e != nil {
		t.Fatal(e)
	}
	ref := execute(t, stageFiles(t, files), false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	if ref != (result{stdout: files["stdout"]}) {
		t.Fatal(ref)
	}
	dir := stageFiles(t, files)
	if r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatalf("unexpected compiler result %+v", r)
	}
	got := execute(t, t.TempDir(), true, filepath.Join(dir, "app"))
	if e := compare(ref, got); e != nil {
		t.Fatal(e)
	}
}
func unsupported(r result) bool {
	return r.status == 1 && r.stdout == "" && strings.Contains(r.stderr, "input.ts:") && strings.Contains(r.stderr, "unsupported")
}
func TestDeletion(t *testing.T) {
	for _, name := range []string{"../file.ts", "/tmp/file.ts", "input.ts", "a/../file.ts"} {
		if _, e := archive("P3 | test\n-- input.ts --\nx\n-- " + name + " --\ny\n-- stdout --\n"); e == nil {
			t.Fatal(name)
		}
	}
	if !unsupported(result{status: 1, stderr: "input.ts:1:1: unsupported statement"}) {
		t.Fatal("lost rejection")
	}
	src, want := fixture(t, "objects/delete-optional")
	got := execute(t, t.TempDir(), true, native(t, compiler(t), src))
	if got != (result{stdout: want}) {
		t.Fatal(got)
	}
}
func TestOrderFamily(t *testing.T) {
	cli := compiler(t)
	for _, id := range []string{"objects/generic-record-order", "objects/generic-options-order", "objects/spread-into-index-signature-order", "bindings/package-observes-keys"} {
		t.Run(id, func(t *testing.T) { replay(t, cli, id) })
	}
}
