package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const catchReturnSource = `function booleanRoute(mode) {
    try {
        console.log('try',mode);
        if (Object.is(mode,'false')) return false;
        if (Object.is(mode,'handler')) throw new TypeError('problem');
        console.log('protected tail',mode);
    } catch(e) {
        console.log('handler',e.name,e.message);
        return true;
    }
    console.log('fallback',mode);
    return true;
}
console.log('bool',booleanRoute('false'));
console.log('bool',booleanRoute('handler'));
console.log('bool',booleanRoute('normal'));
function missingRoute(mode) {
    try {
        console.log('missing',mode);
        if (Object.is(mode,'undefined')) return undefined;
        if (Object.is(mode,'bare')) return;
    } catch {}
    console.log('missing fallback',mode);
}
console.log('result',missingRoute('undefined'));
console.log('result',missingRoute('bare'));
console.log('result',missingRoute('normal'));
function operand(flag){
    console.log('operand',flag);
    if(Object.is(flag,true)) throw new RangeError('during operand');
}
function fromOperand(flag){
    try {
        return operand(flag);
    } catch(e){
        console.log('operand caught',e.name,e.message);
    }
    console.log('operand fallback');
}
console.log('returned',fromOperand(false));
console.log('returned',fromOperand(true));
function serial(mode){
    const e='outside';
    try {if(Object.is(mode,'first')) return 'first';} catch {}
    console.log('middle',e);
    try {
        if(Object.is(mode,'second')) throw new Error('handler scope');
    } catch(e) {
        return e.message;
    }
    return e;
}
console.log('serial',serial('first'));
console.log('serial',serial('second'));
console.log('serial',serial('fallback'));`

func TestCatchReturnCompletionMatchesNode(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(catchReturnSource), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	const expected = "try false\nbool false\ntry handler\nhandler TypeError problem\nbool true\ntry normal\nprotected tail normal\nfallback normal\nbool true\nmissing undefined\nresult undefined\nmissing bare\nresult undefined\nmissing normal\nmissing fallback normal\nresult undefined\noperand false\nreturned undefined\noperand true\noperand caught RangeError during operand\noperand fallback\nreturned undefined\nserial first\nmiddle outside\nserial handler scope\nmiddle outside\nserial outside\n"
	if ref != (result{stdout: expected}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), catchReturnSource))); e != nil {
		t.Fatal(e)
	}
}

func TestCatchReturnBoundaries(t *testing.T) {
	cli := compiler(t)
	for _, tc := range []struct{ name, src, reason string }{
		{"unknown reference", `function f(){const x={x:1};try {return x;}catch{} return {x:2};} f();`, "unsupported non-scalar catch return"},
		{"mixed join", `function f(x){try {if(Object.is(x,1)) return false;}catch{} } f(1);`, "unsupported mixed catch-return result tags"},
		{"nested return", `function f(){try {try {return false;}catch{}}catch{} return true;} f();`, "unsupported nested catch return"},
		{"finally", `function f(){try {return false;}catch{}finally{} return true;} f();`, "unsupported catch with finally"},
		{"loop", `function f(){for(let i=0;i<1;i++) {} try {return false;}catch{} return true;} f();`, "unsupported loop in catch-return activation"},
		{"escaped helper", `function f(fn){try {return fn();}catch{} return;} f(()=>true);`, "unsupported catch-return operand"},
		{"scope", `function f(){try {return e.message;}catch(e){} return 'scope';} f();`, "unsupported catch-return operand"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "input.ts"), []byte(tc.src), 0600)
			out := filepath.Join(dir, "app")
			write(t, out, []byte("unchanged"), 0600)
			r := execute(t, dir, false, cli, "build", "input.ts", "-o", "app")
			if r.status != 1 || r.stdout != "" || !strings.Contains(r.stderr, "input.ts:") || !strings.Contains(r.stderr, tc.reason) {
				t.Fatal(r)
			}
			if b, e := os.ReadFile(out); e != nil || string(b) != "unchanged" {
				t.Fatalf("destination modified: %q %v", b, e)
			}
		})
	}
}

func TestCatchReturnDoesNotReplaceSuccessfulInlineLane(t *testing.T) {
	const src = `function preserve(flag) {
        if (flag) { try { return {value:0}; } catch {} }
        return {value:42};
    }
    const x=preserve(false);
    console.log(x.value);`
	dir := t.TempDir()
	write(t, filepath.Join(dir, "oracle.cjs"), []byte(src), 0600)
	ref := execute(t, dir, false, "node", "oracle.cjs")
	if ref != (result{stdout: "42\n"}) {
		t.Fatal(ref)
	}
	if e := compare(ref, execute(t, t.TempDir(), true, native(t, compiler(t), src))); e != nil {
		t.Fatal(e)
	}
}
