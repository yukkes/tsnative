package rt

import (
	"math"
	"testing"
)

func TestOrderedJSON(t *testing.T) {
	a := List()
	Hole(a)
	Push(a, Undefined)
	Push(a, Number(math.Inf(1)))
	o := Plain()
	Write(o, String("z"), String("<&\n"))
	Write(o, String("ignored"), Undefined)
	Write(o, String("2"), a)
	if s := Stringify(o).Text(); s != `{"2":[null,null,null],"z":"<&\n"}` {
		t.Fatal(s)
	}
}
