package emit

import (
	"bytes"
	"github.com/yukkes/tsnative/internal/gir"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func TestSource(t *testing.T) {
	s := "a\"\n\\b"
	p := gir.Program{{Kind: gir.Literal, Text: s}, {Kind: gir.Print}}
	a, e := Source(p)
	b, _ := Source(p)
	if e != nil || !bytes.Equal(a, b) || !bytes.Contains(a, []byte(strconv.Quote(s))) {
		t.Fatal(string(a), e)
	}
	if _, e := parser.ParseFile(token.NewFileSet(), "main.go", a, 0); e != nil {
		t.Fatal(e)
	}
}
