package spec

import (
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type result struct {
	stdout, stderr string
	status         int
}

func execute(t *testing.T, dir string, emptyPath bool, program string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	if emptyPath {
		cmd.Env = []string{"PATH="}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil || cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatalf("%s %v: %v %v", program, args, err, ctx.Err())
	}
	return result{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
}
func compiler(t *testing.T) string {
	t.Setenv("TSNATIVE_KEY_ADAPTER", "demo-pkg#keyList")
	t.Helper()
	path := filepath.Join(t.TempDir(), "tsnative")
	if out, e := exec.Command("go", "build", "-o", path, "../../cmd/tsnative").CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	return path
}
func fixture(t *testing.T, id string) (string, string) {
	b, e := os.ReadFile("../../spec/" + id + ".txtar")
	if e != nil {
		t.Fatal(e)
	}
	files, e := archive(string(b))
	if e != nil {
		t.Fatal(e)
	}
	return files["input.ts"], files["stdout"]
}
func archive(raw string) (map[string]string, error) {
	files := map[string]string{}
	_, body, _ := strings.Cut(raw, "\n")
	for body != "" {
		header, rest, ok := strings.Cut(body, "\n")
		if !ok || !strings.HasPrefix(header, "-- ") || !strings.HasSuffix(header, " --") || len(header) < 7 {
			return nil, fmt.Errorf("bad header %q", header)
		}
		name := header[3 : len(header)-3]
		if _, dup := files[name]; dup || !filepath.IsLocal(name) || filepath.Clean(name) != name || name == "." || strings.ContainsAny(name, "\\:\x00") {
			return nil, fmt.Errorf("unsafe or duplicate member %q", name)
		}
		end := len(rest)
		if strings.HasPrefix(rest, "-- ") {
			end = 0
		} else if i := strings.Index(rest, "\n-- "); i >= 0 {
			end = i + 1
		}
		files[name], body = rest[:end], rest[end:]
	}
	if _, ok := files["stdout"]; !ok || files["input.ts"] == "" {
		return nil, fmt.Errorf("incomplete archive")
	}
	return files, nil
}
func native(t *testing.T, cli, src string) string {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	if r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatalf("build: %+v", r)
	}
	return filepath.Join(dir, "app")
}
func write(t *testing.T, path string, b []byte, mode os.FileMode) {
	t.Helper()
	if e := os.WriteFile(path, b, mode); e != nil {
		t.Fatal(e)
	}
}
func compare(ref, got result) error {
	if ref != got {
		return fmt.Errorf("Node %#v, native %#v", ref, got)
	}
	return nil
}
func TestDifference(t *testing.T) {
	e := compare(result{stdout: "before"}, result{stdout: "after"})
	if e == nil || !strings.Contains(e.Error(), "before") || !strings.Contains(e.Error(), "after") {
		t.Fatal(e)
	}
}
func TestSpec(t *testing.T) {
	cli := compiler(t)
	if v := execute(t, t.TempDir(), false, "node", "--version"); v != (result{stdout: "v24.22.3\n"}) {
		t.Fatalf("unexpected Node %+v", v)
	}
	f, e := os.Open("../../spec/catalog.tsv")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	catalog, e := Coverage(f, strings.NewReader(""))
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range slices.Sorted(maps.Keys(catalog)) {
		t.Run(id, func(t *testing.T) {
			if catalog[id] != "pending" {
				t.Fatal(id)
			}
			replay(t, cli, id)
		})
	}
}
func TestStaticAlias(t *testing.T) { static(t, "objects/alias-write", "second\n") }
func TestStaticHello(t *testing.T) { static(t, "basics/hello", "hello\n") }
func static(t *testing.T, id, want string) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("requires linux/amd64")
	}
	src, _ := fixture(t, id)
	path := native(t, compiler(t), src)
	f, e := elf.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			t.Fatal("PT_INTERP")
		}
	}
	if libs, e := f.DynString(elf.DT_NEEDED); e != nil || len(libs) > 0 {
		t.Fatal(libs, e)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	app := filepath.Join(dir, "app")
	write(t, app, b, 0700)
	if r := execute(t, dir, true, app); r != (result{stdout: want}) {
		t.Fatal(r)
	}
}

func TestCallOrder(t *testing.T) {
	cli := compiler(t)
	for _, src := range []string{
		"let n=0; const f=(a:number)=>a; console.log(f(++n, ++n), n)",
		"function make(x:number){return ()=>++x} const a=make(1);const b=make(7);console.log(a(), b(), a())",
		"let n=0;const f=(x?:number)=>x??++n;console.log(f(0),f(),n)",
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
		ref := execute(t, dir, false, "node", "input.ts")
		if ref.status != 0 {
			t.Fatal(ref)
		}
		if e := compare(ref, execute(t, t.TempDir(), true, native(t, cli, src))); e != nil {
			t.Fatal(src, e)
		}
	}
}

func TestControlOrder(t *testing.T) {
	cli := compiler(t)
	for _, src := range []string{
		"const a={x:3,get y(){return this.x}}; console.log(true && a.y)",
		"const a={x:1,f(){return this.x}};const b={x:2};console.log(a.f(),a.f.call(b),a.f.bind(b).call(a))",
		"function f(){try{return 1}finally{console.log('cleanup')}}console.log(f())",
		"Promise.resolve().then(()=>console.log('last'));console.log('first')",
		"function* g(){try{yield 2;yield 3}finally{console.log('end')}}for(const v of g()){console.log(v);break}",
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
		ref := execute(t, dir, false, "node", "input.ts")
		if ref.status != 0 {
			t.Fatal(ref)
		}
		if e := compare(ref, execute(t, t.TempDir(), true, native(t, cli, src))); e != nil {
			t.Fatal(src, e)
		}
	}
}

func TestImportedClosure(t *testing.T) {
	cli := compiler(t)
	files := map[string]string{
		"helper.ts": "export function combine(a: number,b: number){return a+b}",
		"input.ts":  "import {combine as imported} from './helper.ts';function outer(){function combine(x:number){return imported(x,10)}return combine(5)}console.log(outer())",
	}
	dir := stageFiles(t, files)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "15\n"}) {
		t.Fatal(ref)
	}
	if r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatal(r)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
		t.Fatal(e)
	}
}

func TestModuleBarrel(t *testing.T) {
	cli := compiler(t)
	dir := stageFiles(t, map[string]string{
		"input.ts": "import * as lib from './index.js'; import { obj } from './state.ts'; import * as again from './index.ts'; console.log(lib.say('ok'), lib.obj===obj, lib===again)",
		"index.ts": "export * from './state.js';export {greet as say} from './state.js';export type {Ignored} from './missing.js'",
		"state.ts": "import type {Config} from './index.js'; console.log('init'); export const obj={x:1};export function greet(s:string){return 'hi '+s}",
	})
	if r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatal(r)
	}
	if r := execute(t, t.TempDir(), true, filepath.Join(dir, "app")); r != (result{stdout: "init\nhi ok true true\n"}) {
		t.Fatal(r)
	}
}

func TestExportedFields(t *testing.T) {
	cli := compiler(t)
	files := map[string]string{
		"state.ts": "export class Counter { n=2; inc(){this.n++} } export const double=(n:number)=>n*2",
		"lib.ts":   "export * from './state.ts';export {double as twice} from './state.ts'",
		"input.ts": "import * as lib from './lib.ts';import {Counter} from './lib.ts';const a=new Counter();const b=new Counter();a.inc();console.log(`a=${a.n}, b=${lib.twice(b.n)}`)",
	}
	dir := stageFiles(t, files)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "a=3, b=4\n"}) {
		t.Fatal(ref)
	}
	if r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatal(r)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
		t.Fatal(e)
	}
}
func TestTypedReceiverAndTemplate(t *testing.T) {
	src := "const o={f(this:{s:string}, a:string){return a+this.s}};const f=o.f;const hi='\\uD83D';const lo='\\uDE00';console.log(f.call({s:'ok'},'a'),o.f.call({s:'ok'},'b'),`\u0024{hi}\u0024{lo}`==='😀',`\u0024{hi} \u0024{lo}`.length)"
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "aok bok true 3\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestDeclarationsAndParameters(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ src, want string }{
		{"console.log('\\uD800')", "�\n"},
		{`function pattern({prefix,suffix}:{prefix:string,suffix:string}){return prefix+"*"+suffix} const obj={prefix:"a",suffix:"b"}; console.log(pattern(obj),pattern({prefix:"1",suffix:"2"}))`, "a*b 1*2\n"},
		{"function f(a=0,...xs:number[]){console.log(a,xs.length,xs.join(','))} f(1,2,3); f()", "1 2 2,3\n0 0 \n"},
		{"export const enum C { Less=-1, Equal=0, Greater=1 } console.log(C.Less,C.Equal,C.Greater)", "-1 0 1\n"},
		{"enum C { A, B=4, C } const key:any='C';console.log(C[key], C[4], C[0], C['bad'])", "5 B A undefined\n"},
		{"function f(x:string):string; function f(x:number):number; function f(x:any){return x} let x:number|undefined;console.log(f(3),x)", "3 undefined\n"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
		ref := execute(t, dir, false, "node", "--experimental-transform-types", "--no-warnings", "input.ts")
		if ref != (result{stdout: tc.want}) {
			t.Fatal(ref)
		}
		if e := compare(ref, execute(t, t.TempDir(), true, native(t, cli, tc.src))); e != nil {
			t.Fatal(e)
		}
	}
}

func TestDeferredImport(t *testing.T) {
	dir := stageFiles(t, map[string]string{
		"input.ts": "import {read} from './b.ts';export const x='ready'; console.log(read())",
		"b.ts":     "import {x} from './input.ts';export function read(){return x}",
	})
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "ready\n"}) {
		t.Fatal(ref)
	}
	if r := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatal(r)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
		t.Fatal(e)
	}
}

func TestMapEntries(t *testing.T) {
	src := `const m=new Map([[undefined,undefined]]);const a=m;a.set(-0,3).set(0,4);const k={};m.set(k,7);console.log(m.size,m.has(undefined),m.get(0),m.get(k),m.has({}),m.delete(k),m.size)`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "3 true 4 7 false true 2\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestConditionalAt(t *testing.T) {
	src := `const pick=!!(Array.prototype as any).at ? (a:number[],n:number)=>a?.at(n) : ()=>99;let i=0;const a=[1,,3];console.log(pick(a,-1),pick(a,-2),a.at(0.9),a.at(-4),false?i++:7,i)`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "3 undefined 1 undefined 7 0\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestPrototypeFunctions(t *testing.T) {
	src := `const own=Object.prototype.hasOwnProperty;const at=Array.prototype.at;const o={a:undefined};console.log(own.call(o,"a"),own.call(o,"b"),own===Object.prototype.hasOwnProperty,at.call([2,4],-1))`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "true false true 4\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestRegexpState(t *testing.T) {
	src := `const r=/[^a-z\u0130]+/g; const q=r; console.log(r.test("a😀bİZ"),q.lastIndex,q.test("a😀bİZ"),r.lastIndex,r.test("a😀bİZ"),q.lastIndex)`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "true 3 true 6 false 0\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}

func TestDeferredNamespace(t *testing.T) {
	dir := stageFiles(t, map[string]string{
		"input.ts": "import * as api from './a.ts';console.log(api.read(),api.self()===api)",
		"a.ts":     "export * from './b.ts';export const x='ready'",
		"b.ts":     "import * as api from './a.ts';export function read(){return api.x} export function self(){return api}",
	})
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "ready true\n"}) {
		t.Fatal(ref)
	}
	if r := execute(t, dir, false, compiler(t), "build", "input.ts", "-o", "app"); r != (result{}) {
		t.Fatal(r)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, filepath.Join(dir, "app"))); e != nil {
		t.Fatal(e)
	}
}

func TestSpreadAcrossNarrowReturn(t *testing.T) {
	src := `function copy(first:boolean):{a:number,b:number,c:number}{
 const o=first?{b:2,extra:"x",a:1}:{extra:"y",a:1,b:2}
 return first?{c:3,...o}:{...o,c:3}
 }
 console.log(Object.keys(copy(false)).join(","))
 console.log(Object.keys(copy(true)).join(","))`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "input.ts"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "input.ts")
	if ref != (result{stdout: "extra,a,b,c\nc,b,extra,a\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}
