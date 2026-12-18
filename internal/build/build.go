package build

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
)

func Build(src []byte, output string) error {
	dest, e := filepath.Abs(output)
	if e != nil {
		return e
	}
	stage, e := os.MkdirTemp(filepath.Dir(dest), ".tsnative-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(stage)
	dir, e := os.MkdirTemp("", "tsnative-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	module := "module generated\n\ngo 1.27.5\n"
	// Only runtime-linked builds need the development checkout.
	if file, err := parser.ParseFile(token.NewFileSet(), "main.go", src, parser.ImportsOnly); err == nil {
		for _, imp := range file.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if path == "github.com/yukkes/tsnative/rt" {
				_, here, _, ok := runtime.Caller(0)
				if !ok || !filepath.IsAbs(here) {
					return fmt.Errorf("runtime build needs an untrimmed compiler checkout")
				}
				root := filepath.Dir(filepath.Dir(filepath.Dir(here)))
				module += fmt.Sprintf("\nrequire github.com/yukkes/tsnative v0.0.0\nreplace github.com/yukkes/tsnative => %q\n", root)
				break
			}
		}
	}
	if e = os.WriteFile(filepath.Join(dir, "go.mod"), []byte(module), 0600); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "main.go"), src, 0600); e != nil {
		return e
	}
	bin := filepath.Join(stage, "program")
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", bin, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local")
	if out, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("go build: %w\n%s", e, out)
	}
	info, e := os.Lstat(bin)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("%s: expected executable", bin)
	}
	return os.Rename(bin, dest)
}
