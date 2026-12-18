package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	t.Chdir(t.TempDir())
	check := func(code int, contains string, args ...string) {
		t.Helper()
		var b bytes.Buffer
		if got := run(args, &b); got != code || !strings.Contains(b.String(), contains) || code == 0 && b.Len() != 0 {
			t.Fatalf("%v: %d %q", args, got, b.String())
		}
	}
	check(2, "usage")
	check(2, "usage", "build", "hello.ts")
	args := []string{"build", "hello.ts", "-o", "my hello"}
	write := func(s string) {
		if e := os.WriteFile("hello.ts", []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("console.log(\"hello\")")
	check(0, "", args...)
	if e := os.Link("hello.ts", "alias"); e != nil {
		t.Fatal(e)
	}
	check(1, "input", "build", "hello.ts", "-o", "alias")
	write("debugger;")
	check(1, "hello.ts:1:1: unsupported statement: debugger", args...)
	out, e := exec.Command("./my hello").CombinedOutput()
	if e != nil || string(out) != "hello\n" {
		t.Fatal(string(out), e)
	}
}
