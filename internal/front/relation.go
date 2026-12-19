package front

import (
	"strconv"

	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Restrict this lowering to two proven numbers. JS primitive conversion,
// string ordering and BigInt need separate rules.
func (c *compiler) numberRelation(n *shim.Node, op ir.Builtin, a, b value) (value, error) {
	if c.knownType(a) != "number" || c.knownType(b) != "number" {
		return value{}, c.fail(c.at(n), "unsupported non-number relational operands")
	}
	x, xok := c.knownNumber(a)
	y, yok := c.knownNumber(b)
	if xok && yok {
		switch op {
		case ir.NumberLT:
			return c.boolean(n, x < y), nil
		case ir.NumberLE:
			return c.boolean(n, x <= y), nil
		case ir.NumberGT:
			return c.boolean(n, x > y), nil
		case ir.NumberGE:
			return c.boolean(n, x >= y), nil
		}
	}
	return c.apply(n, op, a, b), nil
}

// Fold only decimal digits and their unary negation, which agree exactly
// with the runtime conversion. Other numeric expressions remain runtime
// values without preventing comparisons outside a branch condition.
func (c *compiler) knownNumber(v value) (float64, bool) {
	op := c.valueOp(v)
	switch op.Code {
	case ir.Negate:
		n, ok := c.knownNumber(value{id: op.Args[0]})
		return -n, ok
	case ir.ToNumber:
		arg := c.valueOp(value{id: op.Args[0]})
		if arg.Code == ir.Text && arg.Literal != "" {
			for _, r := range arg.Literal {
				if r < '0' || r > '9' {
					return 0, false
				}
			}
			x, err := strconv.ParseFloat(arg.Literal, 64)
			return x, err == nil
		}
	}
	return 0, false
}
