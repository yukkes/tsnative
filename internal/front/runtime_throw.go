package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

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

func (c *compiler) throwStatement(n *shim.Node) error {
	if c.tryDepth > 0 {
		return c.fail(c.at(n), "unsupported throw through try/finally")
	}
	name, args, ok := c.errorConstructor(n.Expression())
	if !ok {
		return c.fail(c.at(n), "unsupported statement: throw (expected a direct Error constructor)")
	}
	var msg value
	var e error
	if len(args) == 0 {
		msg = c.apply(n, ir.Missing)
	} else {
		msg, e = c.expr(args[0])
	}
	if e != nil {
		return e
	}
	if _, primitive := c.primitiveTag(msg); !primitive {
		return c.fail(c.at(n), "unsupported error message conversion")
	}
	c.p = append(c.p, ir.Raise{Span: c.span(c.at(n)), Name: name, Message: msg.id})
	return nil
}
