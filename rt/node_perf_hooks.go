package rt

import (
	"sync"
	"time"
)

var nodePerf struct {
	once             sync.Once
	start            time.Time
	module           Value
	perf             Value
	nowMethod        Value
	markMethod       Value
	clearMarksMethod Value
	marks            []Value
}

// StartNodePerformance anchors timeOrigin and now in the generated command,
// never in the TypeScript build process. The elapsed clock is monotonic.
func StartNodePerformance() {
	nodePerf.once.Do(func() {
		nodePerf.start = time.Now()
		nodePerf.module = Plain()
		nodePerf.perf = Plain()
		nodePerf.nowMethod = FunctionToken()
		nodePerf.markMethod = FunctionToken()
		nodePerf.clearMarksMethod = FunctionToken()
		Write(nodePerf.module, String("performance"), nodePerf.perf)
	})
}

func NodePerfModule() Value {
	StartNodePerformance()
	return nodePerf.module
}

func NodePerfObject(module Value) Value { return Read(module, String("performance")) }

func NodePerfOrigin(Value) Value {
	return Number(float64(nodePerf.start.Unix())*1000 + float64(nodePerf.start.Nanosecond())/1e6)
}

func NodePerfNow(Value) Value {
	return Number(float64(time.Since(nodePerf.start)) / float64(time.Millisecond))
}

func NodePerfNowFunction(Value) Value { return nodePerf.nowMethod }

func NodePerfMarkFunction(Value) Value       { return nodePerf.markMethod }
func NodePerfClearMarksFunction(Value) Value { return nodePerf.clearMarksMethod }

// These names belong to Node's own timing milestones, not user marks.
func reservedNodeMarkName(name string) bool {
	switch name {
	case "nodeStart", "v8Start", "environment", "loopStart", "loopExit", "bootstrapComplete":
		return true
	default:
		return false
	}
}

func validateNodeMarkName(name string) {
	if reservedNodeMarkName(name) {
		Raise("TypeError", String("The argument 'name' is invalid. Received '"+name+"'"))
	}
}

// NodePerfMark records an entry at the time of the call. The dedicated
// value carries an identity but its inherited fields are not own data.
func NodePerfMark(perf, name Value) Value {
	if name.kind != StringKind {
		panic("invalid lowered performance.mark name")
	}
	validateNodeMarkName(name.text)
	entry := Value{
		kind: PerformanceMarkKind, text: name.text,
		number: NodePerfNow(perf).number, object: &Object{},
	}
	nodePerf.marks = append(nodePerf.marks, entry)
	return entry
}

func NodePerfClearMarks(_ Value, name Value) Value {
	switch name.kind {
	case UndefinedKind:
		nodePerf.marks = nil
	case StringKind:
		validateNodeMarkName(name.text)
		out := nodePerf.marks[:0]
		for _, entry := range nodePerf.marks {
			if entry.text != name.text {
				out = append(out, entry)
			}
		}
		clear(nodePerf.marks[len(out):])
		nodePerf.marks = out
	default:
		panic("invalid lowered performance.clearMarks name")
	}
	return Undefined
}

func NodePerfMarkField(entry, key Value) Value {
	if entry.kind != PerformanceMarkKind {
		panic("invalid lowered PerformanceMark receiver")
	}
	switch key.text {
	case "name":
		return String(entry.text)
	case "entryType":
		return String("mark")
	case "startTime":
		return Number(entry.number)
	case "duration":
		return Number(0)
	case "detail":
		return Null
	default:
		panic("invalid lowered PerformanceMark field")
	}
}
