package rt

import (
	"sync"
	"time"
)

var nodePerf struct {
	once      sync.Once
	start     time.Time
	module    Value
	perf      Value
	nowMethod Value
}

// StartNodePerformance anchors timeOrigin and now in the generated command,
// never in the TypeScript build process. The elapsed clock is monotonic.
func StartNodePerformance() {
	nodePerf.once.Do(func() {
		nodePerf.start = time.Now()
		nodePerf.module = Plain()
		nodePerf.perf = Plain()
		nodePerf.nowMethod = FunctionToken()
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
