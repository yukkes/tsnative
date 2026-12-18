package architecture

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

func imports(from, path string, src any) error {
	f, e := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
	if e != nil {
		return e
	}
	allowed := map[string][]string{"prototype": {"rt"}, "front": {"ir"}, "analysis": {"ir"}, "repr": {"analysis", "ir"}, "lower": {"ir", "gir", "repr", "analysis"}, "emit": {"gir"}}
	for _, imp := range f.Imports {
		target, e := strconv.Unquote(imp.Path.Value)
		if e != nil {
			return e
		}
		if strings.HasPrefix(target, "github.com/microsoft/typescript-go/") && from != "front" {
			return fmt.Errorf("%s imports %s", from, target)
		}
		if rest, ok := strings.CutPrefix(target, "github.com/yukkes/tsnative/"); ok {
			to, _, _ := strings.Cut(strings.TrimPrefix(rest, "internal/"), "/")
			if from != to && !slices.Contains(allowed[from], to) {
				return fmt.Errorf("%s imports %s", from, to)
			}
		}
	}
	return nil
}
