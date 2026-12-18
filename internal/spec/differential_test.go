package spec

import (
	"fmt"
	"github.com/yukkes/tsnative/internal/build"
	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/front"
	"github.com/yukkes/tsnative/internal/lower"
	"math/rand"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func aliasProgram(seed int64) string {
	r := rand.New(rand.NewSource(seed))
	var src strings.Builder
	src.WriteString("const a={x:'initial'};const b=a;\n")
	for range 3 {
		fmt.Fprintf(&src, "%c.x='v%d';console.log(%c.x);\n", 'a'+r.Intn(2), r.Intn(1000), 'a'+r.Intn(2))
	}
	return src.String()
}
func mismatch(seed int64, mode string, ref, got result) error {
	if e := compare(ref, got); e != nil {
		return fmt.Errorf("seed %d, %s, %s, -trimpath CGO_ENABLED=0: %w\n%s", seed, mode, runtime.Version(), e, aliasProgram(seed))
	}
	return nil
}
func TestDifferential(t *testing.T) {
	if err := mismatch(7, "negative", result{}, result{stdout: "wrong"}); err == nil || !strings.Contains(err.Error(), aliasProgram(7)) {
		t.Fatal("missing reproduction")
	}
	for _, seed := range []int64{7, 42, 101} {
		src := aliasProgram(seed)
		ref := execute(t, t.TempDir(), false, "node", "-e", src)
		if ref.status != 0 {
			t.Fatal(seed, ref)
		}
		p, e := front.Lower("input.ts", src)
		if e != nil {
			t.Fatal(seed, e)
		}
		for _, mode := range []string{"baseline", "optimized"} {
			g, e := lower.Go(p)
			if mode == "optimized" {
				g, e = lower.Optimized(p, nil)
			}
			if e != nil {
				t.Fatal(seed, mode, e)
			}
			code, e := emit.Source(g)
			if e != nil {
				t.Fatal(seed, mode, e)
			}
			if strings.Contains(string(code), "rt.NewObject") != (mode == "baseline") {
				t.Fatal(seed, mode, string(code))
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "app")
			if e = build.Build(code, path); e != nil {
				t.Fatal(seed, mode, e)
			}
			if e = mismatch(seed, mode, ref, execute(t, dir, true, path)); e != nil {
				t.Fatal(e)
			}
		}
	}
}
