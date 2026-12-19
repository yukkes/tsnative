package spec

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yukkes/tsnative/internal/emit"
	"github.com/yukkes/tsnative/internal/front"
	"github.com/yukkes/tsnative/internal/gir"
	"github.com/yukkes/tsnative/internal/ir"
	"github.com/yukkes/tsnative/internal/lower"
)

const moduleLetOwner = `const enabled = {label:'active'};
export let state: typeof enabled | undefined;
export const unchanged = 'const';
export function enable(){state=enabled;}
export function disable(){state=undefined;}
export function count(){state=1;state++;return state;}
`

const moduleLetFacade = `import {state as readOnly} from './owner.ts';
export {readOnly as fromLocal};
export {state as fromPath,enable,disable,count} from './owner.ts';
`

const moduleLetMain = `import {state as direct, unchanged} from './owner.ts';
import {fromLocal,fromPath,enable,disable,count} from './facade.ts';
const snapshot=fromPath;
console.log('initial',typeof direct,typeof fromLocal,direct===fromPath,unchanged);
enable();
console.log('enabled',direct.label,direct===fromPath,direct===fromLocal,typeof snapshot);
function shadow(){let direct=0;direct++;console.log('shadow',direct);}
shadow();
console.log('owner increment',count(),direct,fromLocal,fromPath);
disable();
console.log('disabled',typeof direct,typeof fromPath,typeof fromLocal);
`

func TestModuleExportLetReadsOneCell(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := stageFiles(t, map[string]string{"owner.ts": moduleLetOwner, "facade.ts": moduleLetFacade, "input.ts": moduleLetMain})
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "initial undefined undefined true const\nenabled active true true undefined\nshadow 1\nowner increment 2 2 2 2\ndisabled undefined undefined undefined\n"}) {
		t.Fatal(ref)
	}
	if got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); got != (result{}) {
		t.Fatal(got)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
}

func TestModuleExportLetReadOnlyImports(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	for _, tc := range []struct{ label, src, alias string }{
		{"assignment", "import {state as q} from './owner.ts'; q=undefined;", "q"},
		{"postincrement", "import {fromPath as q} from './facade.ts'; q++;", "q"},
		{"preincrement", "import {fromLocal as q} from './facade.ts'; ++q;", "q"},
		{"closure", "import {fromLocal as q} from './facade.ts'; function bad(){q=undefined;} bad();", "q"},
		{"immutable", "import {unchanged} from './owner.ts'; unchanged='replacement';", "unchanged"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			dir := stageFiles(t, map[string]string{"owner.ts": moduleLetOwner, "facade.ts": moduleLetFacade, "input.ts": tc.src})
			ref := execute(t, dir, false, "node", "input.ts")
			if ref.status != 1 || ref.stdout != "" || !strings.Contains(ref.stderr, "TypeError: Assignment to constant variable") {
				t.Fatal(ref)
			}
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "input.ts:1:") || !strings.Contains(got.stderr, "cannot assign to read-only import "+tc.alias) {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "app")); !os.IsNotExist(err) {
				t.Fatal("unexpected destination", err)
			}
		})
	}
}

func TestModuleExportLetGuardedBoundaries(t *testing.T) {
	for _, tc := range []struct{ label, src, reason, nodeError string }{
		{"local TDZ", "console.log(typeof state);\nexport let state: unknown;", "unknown name state", "ReferenceError: Cannot access 'state' before initialization"},
		{"namespace", "import * as ns from './owner.ts';\nconsole.log(typeof ns.state);", "unsupported module namespace with mutable export state", ""},
		{"named cycle", "import './cycle.ts';\nexport let state: unknown;", "early read in module cycle: state", "ReferenceError: Cannot access 'state' before initialization"},
		{"deferred cycle", "import {later} from './ring.ts';\nlater();", "unsupported cyclic mutable module binding state", ""},
		{"star", "export * from './owner.ts';", "unsupported star re-export of mutable module binding state", ""},
		{"run-time write", "export let state: number|undefined;\nstate=0;\nif(Object.is(state,0)){state=2;}", "unsupported dynamic branch effect", ""},
		{"initializer", "export let state=1;", "unsupported declaration", ""},
		{"multiple", "export let state, other;", "unsupported declaration", ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			dir := stageFiles(t, map[string]string{
				"input.ts":    tc.src,
				"owner.ts":    moduleLetOwner,
				"cycle.ts":    "import {state} from './input.ts';\nconsole.log(typeof state);",
				"ring.ts":     "import {later} from './deferred.ts';\nexport let state: unknown;\nexport {later};",
				"deferred.ts": "import {state} from './ring.ts';\nexport function later(){console.log(typeof state);}",
			})
			if tc.nodeError != "" {
				ref := execute(t, dir, false, "node", "input.ts")
				if ref.status != 1 || ref.stdout != "" || !strings.Contains(ref.stderr, tc.nodeError) {
					t.Fatal(ref)
				}
			}
			dst := filepath.Join(dir, "app")
			write(t, dst, []byte("sentinel"), 0600)
			got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app")
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.reason) || !strings.Contains(got.stderr, ".ts:") {
				t.Fatal(got)
			}
			if contents, err := os.ReadFile(dst); err != nil || string(contents) != "sentinel" {
				t.Fatalf("destination changed: %q %v", contents, err)
			}
		})
	}
}

func TestModuleExportLetOneRuntimeSlot(t *testing.T) {
	src := `import {state} from './owner.ts';
import {fromPath,fromLocal,enable,disable} from './facade.ts';
console.log(Object.is(state,undefined));
enable();
console.log(fromLocal.label);
disable();
console.log(Object.is(fromPath,undefined));`
	dir := stageFiles(t, map[string]string{"owner.ts": moduleLetOwner, "facade.ts": moduleLetFacade, "input.ts": src})
	program, err := front.Compile(filepath.Join(dir, "input.ts"), src)
	if err != nil {
		t.Fatal(err)
	}
	var slots []ir.Slot
	for _, n := range program {
		if slot, ok := n.(ir.Slot); ok {
			slots = append(slots, slot)
		}
	}
	if len(slots) != 1 {
		t.Fatalf("expected one owner slot; got %+v", slots)
	}
	slot := slots[0]
	initial, ok := program[int(slot.Initial)].(ir.Apply)
	if !ok || initial.Code != ir.Missing || initial.ID != slot.Initial {
		t.Fatalf("module slot initial value must be Missing: %#v", program[int(slot.Initial)])
	}
	typed, err := lower.Go(program)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []gir.Kind
	var loads, identityReads []uint32
	for _, n := range typed {
		if n.Kind == gir.RuntimeCall && n.Callee == "SameValue" {
			if len(n.Args) != 2 {
				t.Fatalf("unexpected SameValue: %+v", n)
			}
			identityReads = append(identityReads, n.Args[0])
		}
		if n.Kind == gir.Load {
			loads = append(loads, n.ID)
		}
		switch n.Kind {
		case gir.Slot:
			if n.ID != uint32(slot.ID) || n.Operand != uint32(initial.ID) {
				t.Fatalf("wrong GIR owner initialization: %+v", n)
			}
		case gir.Load, gir.Store:
			if n.Object != uint32(slot.ID) {
				t.Fatalf("GIR read/write targeted a different slot: %+v", n)
			}
		default:
			continue
		}
		kinds = append(kinds, n.Kind)
	}
	want := []gir.Kind{gir.Slot, gir.Load, gir.Store, gir.Load, gir.Store, gir.Load}
	if fmt.Sprint(kinds) != fmt.Sprint(want) {
		t.Fatalf("unexpected slot action order: %v != %v", kinds, want)
	}
	if len(loads) != 3 || len(identityReads) != 2 || identityReads[0] != loads[0] || identityReads[1] != loads[2] {
		t.Fatalf("Object.is must consume the first and last alias loads, got loads=%v Object.is=%v", loads, identityReads)
	}
	compiled, err := emit.Source(typed)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", compiled, 0)
	if err != nil {
		t.Fatal(err)
	}
	owner := fmt.Sprintf("s%d", slot.ID)
	defines, stores, reads := 0, 0, 0
	ast.Inspect(file, func(node ast.Node) bool {
		stmt, ok := node.(*ast.AssignStmt)
		if !ok || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
			return true
		}
		if x, ok := stmt.Lhs[0].(*ast.Ident); ok && x.Name == owner {
			if stmt.Tok == token.DEFINE {
				defines++
				y, ok := stmt.Rhs[0].(*ast.Ident)
				if !ok || y.Name != fmt.Sprintf("v%d", initial.ID) {
					t.Fatalf("Go owner slot not initialized from Missing: %s", compiled)
				}
			} else if stmt.Tok == token.ASSIGN {
				stores++
			}
		}
		if x, ok := stmt.Rhs[0].(*ast.Ident); ok && x.Name == owner && stmt.Tok == token.DEFINE {
			reads++ // Ignore emitter bookkeeping: _ = sN.
		}
		return true
	})
	if defines != 1 || stores != 2 || reads != 3 {
		t.Fatalf("Go did not emit one owner slot (define %d store %d load %d):\n%s", defines, stores, reads, compiled)
	}
}

func TestModuleExportLetActualRuntimeTag(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	const owner = `export let state: number|string|undefined;
export function choose(flag: boolean){state=Object.is(flag,true)?42:'other';}`
	const src = `import {state,choose} from './owner.ts';
choose(true); console.log(typeof state,state);
choose(false); console.log(typeof state,state);`
	dir := stageFiles(t, map[string]string{"owner.ts": owner, "input.ts": src})
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "number 42\nstring other\n"}) {
		t.Fatal(ref)
	}
	if got := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); got != (result{}) {
		t.Fatal(got)
	}
	if err := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); err != nil {
		t.Fatal(err)
	}
	program, err := front.Compile(filepath.Join(dir, "input.ts"), src)
	if err != nil {
		t.Fatal(err)
	}
	var runtimeTagReads int
	for _, op := range program {
		a, ok := op.(ir.Apply)
		if !ok || a.Code != ir.TypeOf {
			continue
		}
		if len(a.Args) != 1 {
			t.Fatalf("invalid TypeOf %#v", a)
		}
		if load, ok := program[int(a.Args[0])].(ir.Load); ok && load.ID == a.Args[0] {
			runtimeTagReads++
		}
	}
	if runtimeTagReads != 2 {
		t.Fatalf("unknown scalar result must use actual slot type, got %d runtime TypeOf reads", runtimeTagReads)
	}
}
