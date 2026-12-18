package build

import (
	"os"
	"os/exec"
	"testing"
)

func TestBuild(t *testing.T) {
	t.Chdir(t.TempDir())
	if e := Build([]byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hello\")}"), "a b"); e != nil {
		t.Fatal(e)
	}
	if out, e := exec.Command("./a b").Output(); e != nil || string(out) != "hello\n" {
		t.Fatal(e, string(out))
	}
	if e := Build([]byte("bad"), "bad"); e == nil {
		t.Fatal("invalid Go")
	}
	if _, e := os.Stat("bad"); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}

func TestRuntime(t *testing.T) {
	src := []byte(`package main
import("fmt";"github.com/yukkes/tsnative/rt")
func main(){a:=rt.NewObject();a.Set("x",rt.String("hello"));fmt.Println(a.Get("x").Value.Text())}`)
	path := t.TempDir() + "/program"
	if e := Build(src, path); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	copyPath := t.TempDir() + "/copy"
	if e = os.WriteFile(copyPath, b, 0700); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(copyPath)
	cmd.Env = []string{"PATH="}
	if out, e := cmd.CombinedOutput(); e != nil || string(out) != "hello\n" {
		t.Fatal(e, string(out))
	}
}
