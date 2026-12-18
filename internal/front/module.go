package front

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ModuleID(importer, spec string, line, column int) (string, error) {
	if !strings.HasPrefix(spec, "./") && !strings.HasPrefix(spec, "../") {
		return "", fmt.Errorf("%s:%d:%d: expected relative import %q", importer, line, column, spec)
	}
	path, err := filepath.Abs(filepath.Join(filepath.Dir(importer), spec))
	if err == nil {
		var info os.FileInfo
		// TypeScript resolves a relative JavaScript specifier to its source.
		if strings.HasSuffix(path, ".js") {
			candidate := strings.TrimSuffix(path, ".js") + ".ts"
			if _, statErr := os.Stat(candidate); !os.IsNotExist(statErr) {
				path = candidate
			}
		}
		info, err = os.Stat(path)
		if err == nil && !info.Mode().IsRegular() {
			err = fmt.Errorf("not a regular module")
		}
	}
	if err != nil {
		return "", fmt.Errorf("%s:%d:%d: cannot resolve %q: %w", importer, line, column, spec, err)
	}
	return path, nil
}
