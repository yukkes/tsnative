package spec

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestNativeCatalog keeps rejected programs in the denominator. A compiler
// crash, tool error or unexpected output must never become "unsupported".
func TestNativeCatalog(t *testing.T) {
	f, err := os.Open("../../spec/catalog.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ids, err := Coverage(f, strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	cli := compiler(t)
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		t.Run(id, func(t *testing.T) {
			raw, e := os.ReadFile("../../spec/" + id + ".txtar")
			if e != nil {
				t.Fatal(e)
			}
			files, e := archive(string(raw))
			if e != nil {
				t.Fatal(e)
			}
			dir := stageFiles(t, files)
			build := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			path := filepath.Join(dir, "app")
			if build.status == 1 && build.stdout == "" && strings.HasPrefix(build.stderr, "input.ts:") {
				if _, e := os.Lstat(path); !os.IsNotExist(e) {
					t.Fatal("artifact after rejection", e)
				}
				t.Logf("NATIVE %s unsupported %s", id, strings.TrimSpace(build.stderr))
				return
			}
			if build != (result{}) {
				t.Fatalf("build: %#v", build)
			}
			got := execute(t, t.TempDir(), true, path)
			if got != (result{stdout: files["stdout"]}) {
				t.Fatalf("want %q, got %#v", files["stdout"], got)
			}
			t.Logf("NATIVE %s pass", id)
		})
	}
}
