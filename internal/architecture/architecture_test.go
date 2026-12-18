package architecture

import (
	"bytes"
	"fmt"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/front"
	"github.com/yukkes/tsnative/internal/lower"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImports(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		ok       bool
	}{{"front", "ir", true}, {"rt", "front", false}, {"emit", "ir", false}} {
		e := imports(tc.from, "", fmt.Sprintf("package p; import \"github.com/yukkes/tsnative/internal/%s\"", tc.to))
		if (e == nil) != tc.ok || e != nil && (!strings.Contains(e.Error(), tc.from) || !strings.Contains(e.Error(), tc.to)) {
			t.Fatal(tc, e)
		}
	}
	for _, root := range []string{"..", "../../rt"} {
		e := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
			if e != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return e
			}
			if root == "../../rt" {
				return imports("rt", path, nil)
			}
			return imports(strings.Split(filepath.ToSlash(path), "/")[1], path, nil)
		})
		if e != nil {
			t.Fatal(e)
		}
	}
}
func TestDeterminism(t *testing.T) {
	compile := func(dir string) []byte {
		path := filepath.Join(dir, "hello.ts")
		if e := os.WriteFile(path, []byte("console.log('hello')"), 0600); e != nil {
			t.Fatal(e)
		}
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		p, e := front.Lower(path, string(data))
		if e != nil {
			t.Fatal(e)
		}
		g, e := lower.Go(p)
		if e != nil {
			t.Fatal(e)
		}
		b, e := emit.Source(g)
		if e != nil || bytes.Contains(b, []byte(dir)) {
			t.Fatal(e, string(b))
		}
		return b
	}
	a, b := compile(t.TempDir()), compile(t.TempDir())
	if !bytes.Equal(a, b) {
		t.Fatal("unstable output")
	}
	b[0] ^= 1
	if bytes.Equal(a, b) {
		t.Fatal("missed changed byte")
	}
}
