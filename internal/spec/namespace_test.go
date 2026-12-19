package spec

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeNamespace(t *testing.T) {
	dir := stageFiles(t, map[string]string{
		"input.ts": `import { Settings } from "./settings.ts";
const alias = Settings;
console.log(Settings.inc(), alias.value, Settings.format(2), Settings.format.read(), Settings.same());
console.log(Object.hasOwn(alias, "hidden"), Object.hasOwn(alias, "unassigned"), alias.unassigned);
alias.value = 7;
alias.value++;
alias.unassigned = "now";
console.log(Settings.value, Settings.format.read(), alias.unassigned, Object.hasOwn(alias, "unassigned"), typeof Settings.format);
`,
		"settings.ts": `export namespace Settings {
 export let value = 1;
 export let unassigned: string | undefined;
 let hidden = 20;
 export function inc() { value++; return value + hidden; }
 export function format(n: number) { return n + value; }
 const early = format;
 export namespace format {
  export function read() { return value; }
 }
 export function same() { return early.read === format.read; }
}
`,
	})
	oracle := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
	if oracle != (result{stdout: "22 2 4 2 true\nfalse false undefined\n8 8 now true function\n"}) {
		t.Fatal(oracle)
	}
	if got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); got != (result{}) {
		t.Fatal(got)
	}
	if err := compare(oracle, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

// TypeScript inlines const-enum member reads before module execution.
// The reference runs official tsc's emitted JavaScript under pinned Node.
func TestConstEnumNamespaceCycle(t *testing.T) {
	dir := stageFiles(t, map[string]string{
		"input.ts":  "import { Settings, print } from './barrel.js'; console.log(Settings.value, print())",
		"barrel.ts": "export * from './core.js'; export * from './debug.js';",
		"core.ts":   "import { Settings } from './debug.js'; export const enum Level { Cold = 4, Warm } export function print() { return Settings.value }",
		"debug.ts":  "import { Level } from './barrel.js'; export namespace Settings { export let value = Level.Warm }",
	})
	if got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); got != (result{}) {
		t.Fatal(got)
	}
	if got := execute(t, t.TempDir(), true, filepath.Join(dir, "app")); got != (result{stdout: "5 5\n"}) {
		t.Fatal(got)
	}
}

func TestRegularEnumRemainsUninitializedInCycle(t *testing.T) {
	dir := stageFiles(t, map[string]string{
		"input.ts":  "import { Settings, print } from './barrel.js'; console.log(Settings.value, print())",
		"barrel.ts": "export * from './core.js'; export * from './debug.js';",
		"core.ts":   "import { Settings } from './debug.js'; export enum Level { Cold = 4, Warm } export function print() { return Settings.value }",
		"debug.ts":  "import { Level } from './barrel.js'; export namespace Settings { export let value = Level.Warm }",
	})
	got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
	if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "early read in module cycle: Level") {
		t.Fatal(got)
	}
}
