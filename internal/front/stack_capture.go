package front

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type sourceFrame struct {
	fn               *closure
	source           *source
	call             *shim.Node
	initializerClass *shim.Node // explicit static field work, not an inlined call
}

func (f sourceFrame) span() ir.Span {
	return f.source.span(shim.Start(f.source.text, f.call))
}

func (f sourceFrame) stackName() (string, bool) {
	if decl := f.initializerClass; decl != nil {
		base, ordinary := shim.BaseClass(decl)
		// This marker is added only while lowering a real initialized static
		// field. Restrict it to top-level named classes; no nested/async or
		// inherited class initialization stacks are reconstructed.
		if decl.Parent != nil && syntaxName(decl.Parent) == "SourceFile" &&
			decl.Name() != nil && decl.Name().Kind == shim.Identifier && ordinary && base == nil {
			return decl.Name().Text() + ".<static_initializer>", true
		}
		return "", false
	}
	// The caller is the same declared, unaliased class we already resolved
	// for a real NewExpression. Do not infer names for constructors called
	// indirectly or for a class with an unmodeled inheritance chain.
	if f.fn.node.Kind == shim.Constructor && f.call.Kind == shim.New && f.fn.home != nil &&
		f.fn.home.base == nil && f.fn.home.constructor == f.fn && f.fn.bound == nil &&
		!f.fn.generator && f.fn.node.Parent != nil && f.fn.node.Parent.Kind == shim.Class &&
		f.fn.node.Parent.Name() != nil {
		name := f.fn.node.Parent.Name().Text()
		if shim.Named(shim.Unwrap(f.call.Expression()), name) {
			return "new " + name, true
		}
	}
	if !directCall(f.call) || f.fn.home != nil || f.fn.bound != nil || f.fn.generator {
		return "", false
	}
	if f.fn.node.Kind == shim.Function && f.fn.node.Name() != nil {
		return f.fn.node.Name().Text(), true
	}
	return shim.ArrowStackName(f.fn.node)
}

// Describe unsupported source shape without exposing expression contents or
// build-directory paths. Keep the capture use site as the primary diagnostic.
func (f sourceFrame) unsupportedDescription() string {
	if f.initializerClass != nil {
		return fmt.Sprintf("unsupported source frame in captureStackTrace: static field initializer at %s (%s)",
			frameLocation(f.span()), sourceParents(f.call))
	}
	reason := "unknown lexical name"
	switch {
	case !directCall(f.call):
		reason = "non-direct-call"
	case f.fn.home != nil:
		reason = "class home"
	case f.fn.bound != nil:
		reason = "bound receiver"
	case f.fn.generator:
		reason = "generator"
	}
	def := f.fn.src.span(shim.Start(f.fn.src.text, f.fn.node))
	call := f.span()
	return fmt.Sprintf("unsupported source frame in captureStackTrace: %s; definition %s at %s (%s); call %s at %s (%s)",
		reason, syntaxName(f.fn.node), frameLocation(def), sourceParents(f.fn.node),
		syntaxName(f.call), frameLocation(call), sourceParents(f.call))
}

func syntaxName(n *shim.Node) string {
	return strings.TrimPrefix(n.Kind.String(), "Kind")
}

func sourceParents(n *shim.Node) string {
	var kinds []string
	for p := n.Parent; p != nil && len(kinds) < 4; p = p.Parent {
		kinds = append(kinds, syntaxName(p))
	}
	if len(kinds) == 0 {
		return "no syntax parent"
	}
	return strings.Join(kinds, ">")
}

func frameLocation(loc ir.Span) string {
	return fmt.Sprintf("%s:%d:%d", filepath.Base(loc.Path), loc.Line, loc.Column)
}

type traceOwner struct {
	fn        *closure
	arm, loop int
}

func (c *compiler) traceOwner() traceOwner {
	var fn *closure
	if len(c.frames) != 0 {
		fn = c.frames[len(c.frames)-1].fn
	}
	return traceOwner{fn: fn, arm: c.runtimeArmDepth, loop: c.loopDepth}
}

// Capture the caller at activation entry before changing c.source.
func (c *compiler) pushSourceFrame(call *shim.Node, fn *closure) func() {
	restore := len(c.frames)
	// Defer source scans and name inference until a capture really needs them.
	c.frames = append(c.frames, sourceFrame{fn: fn, source: c.source, call: call})
	return func() { c.frames = c.frames[:restore] }
}

// A static initializer really is a separate synchronous frame in V8. Keep
// its boundary explicit until it can be represented; otherwise a constructor
// supported on its own would silently fabricate the initializer's caller.
func (c *compiler) staticFieldExpression(class, init *shim.Node) (value, error) {
	old := len(c.frames)
	c.frames = append(c.frames, sourceFrame{initializerClass: class, source: c.source, call: init})
	defer func() { c.frames = c.frames[:old] }()
	return c.expr(init)
}

func (c *compiler) lexicalFrameCount() int {
	n := 0
	for _, f := range c.frames {
		if f.fn != nil {
			n++
		}
	}
	return n
}

func stripAssertions(n *shim.Node) *shim.Node {
	n = shim.Unwrap(n)
	for n.Kind == shim.Assertion {
		n = shim.Unwrap(n.Expression())
	}
	return n
}

func (c *compiler) stackCaptureMember(n *shim.Node) bool {
	x := stripAssertions(n)
	return x.Kind == shim.Property && x.QuestionDotToken() == nil && shim.Named(x.Name(), "captureStackTrace") &&
		shim.Named(stripAssertions(x.Expression()), "Error") && c.global("Error")
}

func (c *compiler) lexicalError(n *shim.Node) *boundError {
	if x := stripAssertions(n); x.Kind == shim.Identifier {
		if b := c.lookup(x.Text()); b != nil {
			return b.exception
		}
	}
	return nil
}

func (c *compiler) captureErrorStack(call *shim.Node) (value, error) {
	args := call.Arguments()
	if len(args) < 1 || len(args) > 2 {
		return value{}, c.fail(c.at(call), "unsupported captureStackTrace arguments")
	}
	e := c.lexicalError(args[0])
	owner := c.traceOwner()
	if e == nil || c.tryDepth > 0 || owner.fn == nil || e.created != owner || c.lexicalFrameCount() != len(c.active) {
		return value{}, c.fail(c.at(args[0]), "unsupported captureStackTrace target or control flow")
	}
	var sentinel *closure
	if len(args) == 2 {
		v, err := c.expr(args[1])
		if err != nil {
			return value{}, err
		}
		sentinel = v.fn
		if sentinel != nil && (sentinel.node == nil || sentinel.node.Kind != shim.Function || sentinel.bound != nil || sentinel.home != nil) {
			return value{}, c.fail(c.at(args[1]), "unsupported non-lexical captureStackTrace sentinel")
		}
		if sentinel == nil {
			if _, primitive := c.primitiveTag(v); !primitive {
				return value{}, c.fail(c.at(args[1]), "unsupported captureStackTrace sentinel")
			}
		}
	}
	top := len(c.frames) - 1
	if sentinel != nil {
		for top >= 0 && c.frames[top].fn != sentinel {
			top--
		}
		top-- // V8 excludes the matching activation too; no match leaves no frames.
	}
	var out strings.Builder
	// V8 points a property call frame to the member token, not its receiver.
	loc := c.span(c.at(stripAssertions(call.Expression()).Name()))
	if sentinel != nil && top >= -1 {
		loc = c.frames[top+1].span()
	}
	if top >= -1 {
		// Retain the default bounded number of synchronous user-source
		// frames, not Node's loader frames or physical Go stack.
		written := 0
		includeModuleCaller := true
		for i := top; i >= 0 && written < 10; i-- {
			f := c.frames[i]
			name, known := f.stackName()
			if !known {
				return value{}, c.fail(c.at(call), f.unsupportedDescription())
			}
			if name == "" {
				fmt.Fprintf(&out, "\n    at %s:%d:%d", filepath.Base(loc.Path), loc.Line, loc.Column)
			} else {
				fmt.Fprintf(&out, "\n    at %s (%s:%d:%d)", name, filepath.Base(loc.Path), loc.Line, loc.Column)
			}
			written++
			if f.initializerClass != nil {
				// The actual field frame is known, but a standalone binary
				// has no Node synthetic module/loader caller for it.
				if i != 0 {
					return value{}, c.fail(c.at(call), f.unsupportedDescription())
				}
				includeModuleCaller = false
				break
			}
			loc = f.span()
		}
		if written < 10 && includeModuleCaller {
			fmt.Fprintf(&out, "\n    at %s:%d:%d", filepath.Base(loc.Path), loc.Line, loc.Column)
		}
	}
	e.stack, e.captured = out.String(), true
	return c.apply(call, ir.Missing), nil
}
