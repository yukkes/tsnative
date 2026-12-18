package architecture

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestBudget(t *testing.T) {
	path := "../../docs/results/hello-text-bytes.txt"
	for _, tc := range []struct {
		file string
		size uint64
		want string
	}{{path, 626385, "pass"}, {path, 626386, "fail"}, {t.TempDir() + "/missing", 1, "unknown"}} {
		got, e := budget(tc.file, tc.size)
		if e != nil || got != tc.want {
			t.Fatal(got, e)
		}
	}
}
func budget(path string, n uint64) (string, error) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return "unknown", nil
	}
	if e != nil {
		return "", e
	}
	limit, e := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	if e != nil || limit == 0 {
		return "", fmt.Errorf("bad budget %q", b)
	}
	if n > limit {
		return "fail", nil
	}
	return "pass", nil
}
