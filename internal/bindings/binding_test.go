package bindings

import (
	"strings"
	"testing"
)

func TestBinding(t *testing.T) {
	m := Registry{"demo-pkg": {"keyList": func(keys []string) string { return strings.Join(keys, ",") }}}
	f, e := m.Resolve("demo-pkg", "keyList")
	if e != nil || f([]string{"b", "a"}) != "b,a" {
		t.Fatal(e)
	}
	if _, e = m.Resolve("missing-package", "keyList"); e == nil || !strings.Contains(e.Error(), "missing-package") {
		t.Fatal(e)
	}
}
