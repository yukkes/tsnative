package rt

import "testing"

func TestNodePerformanceMeasureTimeline(t *testing.T) {
	perf := NodePerfObject(NodePerfModule())
	reset := func() {
		NodePerfClearMarks(perf, Undefined)
		NodePerfClearMeasures(perf, Undefined)
	}
	reset()
	t.Cleanup(reset)
	// Inject distinct known observations into the real mark timeline so
	// duplicate selection and a negative duration cannot pass by a clock tie.
	early := NodePerfMark(perf, String("dup"))
	end := NodePerfMark(perf, String("end"))
	late := NodePerfMark(perf, String("dup"))
	early.number, end.number, late.number = 1, 2, 3
	nodePerf.marks[0], nodePerf.marks[1], nodePerf.marks[2] = early, end, late
	a := NodePerfMeasure(perf, String("dup"), String("dup"), String("end"))
	b := NodePerfMeasure(perf, String("dup"), String("end"), String("dup"))
	c := NodePerfMeasure(perf, String("keep"), Undefined, String("end"))
	if a == b || a.Kind() != PerformanceMeasureKind || a.Object() == b.Object() ||
		NodePerfEntryField(a, String("startTime")) != Number(3) ||
		NodePerfEntryField(a, String("duration")) != Number(-1) ||
		NodePerfEntryField(b, String("duration")) != Number(1) ||
		NodePerfEntryField(c, String("duration")) != Number(2) {
		t.Fatalf("unexpected measures %#v %#v %#v", a, b, c)
	}
	for k, want := range map[string]Value{"name": String("dup"), "entryType": String("measure"), "detail": Null} {
		if got := NodePerfEntryField(a, String(k)); got != want || HasOwn(a, String(k)) != FalseValue() {
			t.Fatalf("bad inherited field %q: %#v != %#v or own", k, got, want)
		}
	}
	if Length(Keys(a)) != Number(0) || len(nodePerf.measures) != 3 || nodePerf.measures[0] != a || nodePerf.measures[1] != b || nodePerf.measures[2] != c {
		t.Fatal("bad inherited-field or timeline identity")
	}
	if NodePerfClearMeasures(perf, String("absent")) != Undefined || len(nodePerf.measures) != 3 {
		t.Fatal("unknown clear changed measures")
	}
	if NodePerfClearMeasures(perf, String("dup")) != Undefined || len(nodePerf.measures) != 1 || nodePerf.measures[0] != c || len(nodePerf.marks) != 3 {
		t.Fatal("named clear changed marks or kept duplicate measures")
	}
	NodePerfClearMarks(perf, String("dup"))
	if len(nodePerf.marks) != 1 || len(nodePerf.measures) != 1 || NodePerfEntryField(a, String("duration")) != Number(-1) {
		t.Fatal("clearing mark changed measures or old returned entry")
	}
	if NodePerfClearMeasures(perf, Undefined) != Undefined || len(nodePerf.measures) != 0 || len(nodePerf.marks) != 1 {
		t.Fatal("clear measures affected marks")
	}
}

func TestNodePerformanceMeasureMissingDoesNotPublish(t *testing.T) {
	perf := NodePerfObject(NodePerfModule())
	reset := func() {
		NodePerfClearMarks(perf, Undefined)
		NodePerfClearMeasures(perf, Undefined)
	}
	reset()
	t.Cleanup(reset)
	NodePerfMark(perf, String("existing"))
	before := NodePerfMeasure(perf, String("kept"), Undefined, Undefined)
	for _, pair := range [][3]string{{"alpha", "beta", "beta"}, {"alpha", "existing", "alpha"}} {
		err, ok := CaptureError(func() { NodePerfMeasure(perf, String("unpublished"), String(pair[0]), String(pair[1])) })
		if !ok || err.Name() != String("SyntaxError") || err.Message() != String("The \""+pair[2]+"\" performance mark has not been set") {
			t.Fatalf("wrong missing mark resolution or exception: %#v", err)
		}
		if len(nodePerf.measures) != 1 || nodePerf.measures[0] != before || len(nodePerf.marks) != 1 {
			t.Fatal("failing measure changed the timeline")
		}
	}
}
