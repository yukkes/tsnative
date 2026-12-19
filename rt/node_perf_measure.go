package rt

func NodePerfMeasureFunction(Value) Value       { return nodePerf.measureMethod }
func NodePerfClearMeasuresFunction(Value) Value { return nodePerf.clearMeasuresMethod }

// NodePerfMeasure uses the same clock and user mark state as mark and
// clearMarks. Node resolves the end first; a failed lookup must not record
// a measure. No Node/V8 process milestones are fabricated.
func NodePerfMeasure(perf, name, start, end Value) Value {
	if name.kind != StringKind {
		panic("invalid lowered performance.measure name")
	}
	var stop float64
	if end.kind == UndefinedKind {
		stop = NodePerfNow(perf).number
	} else {
		stop = lookupNodeMeasureMark(end)
	}
	begin := 0.0
	if start.kind != UndefinedKind {
		begin = lookupNodeMeasureMark(start)
	}
	entry := Value{
		kind: PerformanceMeasureKind, text: name.text, number: begin,
		// Internal payload, not an own property: the entry stores its
		// measured duration without enlarging every Value or Object.
		object: &Object{slots: []Value{Number(stop - begin)}},
	}
	nodePerf.measures = append(nodePerf.measures, entry)
	return entry
}

func lookupNodeMeasureMark(name Value) float64 {
	if name.kind != StringKind || reservedNodeMarkName(name.text) {
		panic("invalid lowered user timing endpoint")
	}
	for i := len(nodePerf.marks) - 1; i >= 0; i-- {
		entry := nodePerf.marks[i]
		if entry.text == name.text {
			return entry.number
		}
	}
	// Node's DOMException is observable here only by name/message and
	// abrupt completion. No SyntaxError constructor or DOM access is supplied.
	Raise("SyntaxError", String("The \""+name.text+"\" performance mark has not been set"))
	return 0 // Raise always transfers control.
}

func NodePerfClearMeasures(_ Value, name Value) Value {
	nodePerf.measures = clearNodePerfEntries(nodePerf.measures, name)
	return Undefined
}
