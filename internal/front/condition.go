package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Only select a branch when its truth value is known. Never visit an
// untaken expression, which could mutate a captured binding or throw.
func (c *compiler) condition(n *shim.Node) (bool, error) {
	x := shim.Unwrap(n)
	switch x.Kind {
	case shim.Assertion:
		return c.condition(x.Expression())
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		if u.Operator == shim.Bang {
			b, e := c.condition(u.Operand)
			return !b, e
		}

	}
	v, e := c.expr(x)
	if e != nil {
		return false, e
	}
	if v.undefined || v.null {
		return false, nil
	}
	if v.fields != nil || v.fn != nil || v.class != nil {
		return true, nil
	}
	if op, ok := c.p[v.id].(ir.Apply); ok {
		switch op.Code {
		case ir.TrueValue:
			return true, nil
		case ir.FalseValue:
			return false, nil
		case ir.Text:
			return op.Literal != "", nil
		}
	}
	return false, c.fail(c.at(x), "unsupported dynamic condition")
}
