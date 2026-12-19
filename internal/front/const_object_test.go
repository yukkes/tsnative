package front

import (
	"slices"
	"testing"

	"github.com/yukkes/tsnative/internal/ir"
)

func TestLocalConstObjectPreservesReadOrder(t *testing.T) {
	const src = "function run(){ const {b,a} = {a: 'A', b: 'B'}; console.log(a,b); } run();"
	p, e := Compile("input.ts", src)
	if e != nil {
		t.Fatal(e)
	}
	var got []string
	for _, op := range p {
		ins, ok := op.(ir.Apply)
		if !ok || ins.Code != ir.Read {
			continue
		}
		key, ok := p[ins.Args[1]].(ir.Apply)
		if !ok || key.Code != ir.Text {
			t.Fatalf("unexpected read key: %v", ins)
		}
		got = append(got, key.Literal)
	}
	if !slices.Equal(got, []string{"b", "a"}) {
		t.Fatal(got)
	}
}
