package rt

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func TestExtraArguments(t *testing.T) {
	narrow := Callable(func(args ...Value) Value {
		id := -1
		if len(args) > 1 {
			id = int(args[1].Object().Get("id").Value.Number())
		}
		return String(fmt.Sprintf("%s%d", args[0].Text(), id))
	})
	wide := narrow
	ctx := NewObject()
	ctx.Set("id", Number(7))
	if narrow(String("x")).Text() != "x-1" || wide(String("y"), Reference(ctx)).Text() != "y7" {
		t.Fatal("context lost")
	}
}
func TestHole(t *testing.T) {
	a := NewArray(2)
	a.Set(1, Undefined)
	if a.Length() != 2 || a.Get(0).Present || a.Get(1) != (Lookup{Undefined, true}) {
		t.Fatal(a)
	}
}
func trace(t *testing.T, src string, got []string) {
	t.Helper()
	out, e := exec.Command("node", "-e", src).CombinedOutput()
	if e != nil || string(out) != strings.Join(got, "\n")+"\n" {
		t.Fatal(e, string(out), got)
	}
}
func TestIteratorClose(t *testing.T) {
	var log []string
	Each(func() (Value, bool) { log = append(log, "next"); return Undefined, true }, func() { log = append(log, "return") }, func(Value) bool { return false })
	log = append(log, "continue")
	trace(t, `for(const v of {[Symbol.iterator](){return this},next(){console.log("next");return {done:false}},return(){console.log("return");return {}}})break;console.log("continue")`, log)
}
func TestJobs(t *testing.T) {
	var q Jobs
	var log []string
	q.Enqueue(func() { log = append(log, "1"); q.Enqueue(func() { log = append(log, "3") }) })
	q.Enqueue(func() { log = append(log, "2") })
	q.Drain()
	q.Drain()
	trace(t, `Promise.resolve().then(()=>{console.log(1);Promise.resolve().then(()=>console.log(3))});Promise.resolve().then(()=>console.log(2))`, log)
}
