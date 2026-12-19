package rt

import (
	"testing"
	"time"
)

func TestNodePerformanceClock(t *testing.T) {
	lo := float64(time.Now().Add(-time.Minute).UnixMilli())
	StartNodePerformance()
	module := NodePerfModule()
	object := NodePerfObject(module)
	if module != NodePerfModule() || object != NodePerfObject(NodePerfModule()) || object.Kind() != ObjectKind {
		t.Fatal("lost Node module or performance identity")
	}
	origin := NodePerfOrigin(object).Number()
	hi := float64(time.Now().UnixMilli()) + 1
	if origin < lo || origin > hi || origin != NodePerfOrigin(object).Number() {
		t.Fatalf("invalid origin: %.6f not within [%.6f, %.6f]", origin, lo, hi)
	}
	before := NodePerfNow(object).Number()
	time.Sleep(2 * time.Millisecond)
	after := NodePerfNow(object).Number()
	if before < 0 || after-before < 1 || NodePerfNowFunction(object) != NodePerfNowFunction(object) {
		t.Fatalf("clock not monotonic or now method lacks identity: %.6f %.6f", before, after)
	}
}
