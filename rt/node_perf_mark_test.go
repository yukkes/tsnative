package rt

import "testing"

func TestNodePerformanceMarkTimeline(t *testing.T) {
	module := NodePerfModule()
	perf := NodePerfObject(module)
	NodePerfClearMarks(perf, Undefined)
	t.Cleanup(func() { NodePerfClearMarks(perf, Undefined) })
	before := NodePerfNow(perf).Number()
	a := NodePerfMark(perf, String("dup"))
	keep := NodePerfMark(perf, String("keep"))
	b := NodePerfMark(perf, String("dup"))
	discard := NodePerfMark(perf, String("undefined"))
	if a == b || a == keep || b == keep || a.Kind() != PerformanceMarkKind || a.Object() == b.Object() ||
		a.Number() < before || b.Number() < a.Number() || NodePerfNow(perf).Number() < b.Number() {
		t.Fatalf("bad mark identity or timestamp: %#v %#v %#v", a, b, keep)
	}
	marks := nodePerf.marks
	if len(marks) != 4 || marks[0] != a || marks[1] != keep || marks[2] != b || marks[3] != discard {
		t.Fatalf("unexpected timeline %v", marks)
	}
	for k, want := range map[string]Value{"name": String("dup"), "entryType": String("mark"), "startTime": Number(a.Number()), "duration": Number(0), "detail": Null} {
		if got := NodePerfEntryField(a, String(k)); got != want || HasOwn(a, String(k)) != FalseValue() {
			t.Fatalf("bad inherited field %q: %#v != %#v or own", k, got, want)
		}
	}
	if Length(Keys(a)) != Number(0) {
		t.Fatal("PerformanceMark inherited properties appear in Object.keys")
	}
	if NodePerfClearMarks(perf, String("absent")) != Undefined || len(nodePerf.marks) != 4 {
		t.Fatal("clear of an absent name changed the timeline or result")
	}
	NodePerfClearMarks(perf, String("dup"))
	if m := nodePerf.marks; len(m) != 2 || m[0] != keep || m[1] != discard || marks[2] != Undefined || marks[3] != Undefined {
		t.Fatalf("named clear did not preserve survivors or release removed references: %v", m)
	}
	NodePerfClearMarks(perf, String("undefined"))
	if m := nodePerf.marks; len(m) != 1 || m[0] != keep {
		t.Fatalf("a string name must not clear the whole timeline: %v", m)
	}
	if NodePerfClearMarks(perf, Undefined) != Undefined || len(nodePerf.marks) != 0 || NodePerfEntryField(a, String("name")) != String("dup") {
		t.Fatal("clear all changed result or previously returned mark")
	}
}

func TestNodePerformanceMarkRejectedNameIsNotRecorded(t *testing.T) {
	perf := NodePerfObject(NodePerfModule())
	NodePerfClearMarks(perf, Undefined)
	t.Cleanup(func() { NodePerfClearMarks(perf, Undefined) })
	last := NodePerfMark(perf, String("registered"))
	defer func() {
		if recover() == nil || len(nodePerf.marks) != 1 || nodePerf.marks[0] != last {
			t.Fatal("invalid lowered name did not terminate without registering")
		}
	}()
	NodePerfMark(perf, Number(42))
}

func TestNodePerformanceMarkReservedNames(t *testing.T) {
	perf := NodePerfObject(NodePerfModule())
	NodePerfClearMarks(perf, Undefined)
	t.Cleanup(func() { NodePerfClearMarks(perf, Undefined) })
	control := NodePerfMark(perf, String("idleTime"))
	for _, name := range []string{"nodeStart", "v8Start", "environment", "loopStart", "loopExit", "bootstrapComplete"} {
		for label, call := range map[string]func(Value, Value) Value{"mark": NodePerfMark, "clearMarks": NodePerfClearMarks} {
			t.Run(label+"/"+name, func(t *testing.T) {
				e, ok := CaptureError(func() { call(perf, String(name)) })
				if !ok || e.Name() != String("TypeError") || e.Message() != String("The argument 'name' is invalid. Received '"+name+"'") {
					t.Fatalf("wrong rejection: %#v / %t", e, ok)
				}
				if len(nodePerf.marks) != 1 || nodePerf.marks[0] != control {
					t.Fatal("a reserved name changed the user mark timeline")
				}
			})
		}
	}
}
