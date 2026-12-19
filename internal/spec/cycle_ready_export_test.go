package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCycleReadyExport(t *testing.T) {
	const supplier = `export * from "./supplier.js";`
	const consumer = `export * from "./consumer.js";`
	for _, tc := range []struct{ name, exports, nodeError, diagnostic string }{
		{"ready", supplier + consumer, "", ""},
		{"same origin", supplier + consumer + `export * from "./mirror.js";`, "", ""},
		{"explicit priority", `export {box} from "./supplier.js";` + consumer + `export * from "./other.js";`, "", ""},
		{"uninitialized", consumer + supplier, "ReferenceError", "early read in module cycle: box"},
		{"ambiguous", supplier + consumer + `export * from "./other.js";`, "SyntaxError", "early read in module cycle: box"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"input":    `import {box, read} from "./facade.js"; box.value = "second"; console.log(read());`,
				"facade":   tc.exports,
				"supplier": `export const box = {value: "first"};`,
				"other":    `export const box = {value: "other"};`,
				"mirror":   `export {box} from "./supplier.js";`,
				"consumer": `import {box} from "./facade.js"; console.log(box.value); export function read(){ return box.value; }`,
			} {
				for _, ext := range []string{".ts", ".js"} {
					write(t, filepath.Join(dir, name+ext), []byte(src), 0600)
				}
			}
			ref := execute(t, dir, false, "node", "input.js")
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if tc.diagnostic != "" {
				if ref.status == 0 || ref.stdout != "" || !strings.Contains(ref.stderr, tc.nodeError) ||
					got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.diagnostic) {
					t.Fatal(ref, got)
				}
				if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
					t.Fatal(err)
				}
				return
			}
			if ref != (result{stdout: "first\nsecond\n"}) || got != (result{}) {
				t.Fatal(ref, got)
			}
			if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
				t.Fatal(e)
			}
		})
	}
}
