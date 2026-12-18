package spec

import (
	"os"
	"strings"
	"testing"
)

func TestCoverage(t *testing.T) {
	f, e := os.Open("../../spec/catalog.tsv")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	for _, tc := range []struct {
		rows    string
		pending int
	}{{"", 30}, {"basics/hello\tpass\n", 29}, {"unknown\tpass\n", -1}, {"basics/hello\tpass\nbasics/hello\tpass\n", -1}, {"basics/hello\t\n", -1}} {
		if _, e := f.Seek(0, 0); e != nil {
			t.Fatal(e)
		}
		m, e := Coverage(f, strings.NewReader(tc.rows))
		if (e != nil) != (tc.pending < 0) {
			t.Fatal(tc, e)
		}
		if e != nil {
			continue
		}
		n := 0
		for _, s := range m {
			if s == "pending" {
				n++
			}
		}
		if n != tc.pending {
			t.Fatal(n)
		}
	}
}
