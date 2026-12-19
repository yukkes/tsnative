package main

import (
	"fmt"
	"github.com/yukkes/tsnative/internal/build"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/front"
	"github.com/yukkes/tsnative/internal/lower"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }
func run(args []string, stderr io.Writer) int {
	ignoreDebugger := len(args) == 5 && args[4] == "--debugger=ignore"
	if ignoreDebugger {
		args = args[:4]
	}
	if len(args) != 4 || args[0] != "build" || args[2] != "-o" || args[1] == "" || args[3] == "" || strings.HasPrefix(args[1], "-") || strings.HasPrefix(args[3], "-") {
		fmt.Fprintln(stderr, "usage: tsnative build INPUT -o OUTPUT [--debugger=ignore]")
		return 2
	}
	if e := compile(args[1], args[3], ignoreDebugger); e != nil {
		fmt.Fprintln(stderr, e)
		return 1
	}
	return 0
}
func compile(path, output string, ignoreDebugger bool) error {
	input, e := filepath.Abs(path)
	if e != nil {
		return e
	}
	dest, e := filepath.Abs(output)
	if e != nil {
		return e
	}
	src, e := os.Stat(input)
	if e != nil {
		return e
	}
	dst, e := os.Stat(dest)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	if dst != nil {
		if dst.IsDir() {
			return fmt.Errorf("%s: destination is a directory", output)
		}
		if input == dest || os.SameFile(src, dst) {
			return fmt.Errorf("%s: cannot overwrite input", output)
		}
	}
	data, e := os.ReadFile(input)
	if e != nil {
		return e
	}
	p, e := front.CompileWithOptions(path, string(data), front.CompileOptions{
		KeyAdapter: os.Getenv("TSNATIVE_KEY_ADAPTER"), IgnoreDebugger: ignoreDebugger,
	})
	if e != nil {
		return e
	}
	nodes, e := lower.Go(p)
	if e != nil {
		return e
	}
	code, e := emit.Source(nodes)
	if e != nil {
		return e
	}
	return build.Build(code, dest)
}
