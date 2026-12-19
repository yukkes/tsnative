package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// This initial representation preserves constructor-time argument evaluation
// for immutable lexical bindings and confined stack capture; it represents
// neither a general JavaScript Error object nor catch/throw of arbitrary values.
type boundError struct {
	name     string
	message  ir.ValueID
	created  traceOwner
	captured bool
	stack    string
}

func (c *compiler) errorConstructor(n *shim.Node) (string, []*shim.Node, bool) {
	x := shim.Unwrap(n)
	if x.Kind != shim.New || len(x.Arguments()) > 1 || len(x.TypeArguments()) != 0 {
		return "", nil, false
	}
	name := shim.Unwrap(x.Expression())
	if name.Kind != shim.Identifier || !ir.IsErrorClass(name.Text()) || !c.global(name.Text()) {
		return "", nil, false
	}
	return name.Text(), x.Arguments(), true
}

func (c *compiler) lowerError(n *shim.Node, name string, args []*shim.Node) (boundError, error) {
	var msg value
	var e error
	if len(args) == 0 {
		msg = c.apply(n, ir.Missing)
	} else {
		msg, e = c.expr(args[0])
	}
	if e != nil {
		return boundError{}, e
	}
	if _, primitive := c.primitiveTag(msg); !primitive {
		return boundError{}, c.fail(c.at(n), "unsupported error message conversion")
	}
	return boundError{name: name, message: msg.id}, nil
}

func (c *compiler) throwStatement(n *shim.Node) error {
	if c.tryDepth > 0 {
		return c.fail(c.at(n), "unsupported throw through try/finally")
	}
	x := shim.Unwrap(n.Expression())
	if caught := c.caughtBinding(x); caught != nil {
		c.p = append(c.p, ir.Rethrow{Span: c.span(c.at(n)), Caught: *caught})
		return nil
	}
	if err := c.lexicalError(x); err != nil {
		c.raise(n, *err)
		return nil
	}
	name, args, ok := c.errorConstructor(x)
	if !ok {
		return c.fail(c.at(n), "unsupported statement: throw (expected a direct Error constructor)")
	}
	err, e := c.lowerError(n, name, args)
	if e != nil {
		return e
	}
	c.raise(n, err)
	return nil
}

func (c *compiler) raise(n *shim.Node, err boundError) {
	c.p = append(c.p, ir.Raise{Span: c.span(c.at(n)), Name: err.name, Message: err.message, Stack: err.stack})
}
