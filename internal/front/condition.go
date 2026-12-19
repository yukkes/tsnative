package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type predicate struct {
	v                      value
	known, truth, inverted bool
}

// Expression-level conditional lowering still needs a proven value: its
// result must not leak a definition from either unselected arm.
func (c *compiler) condition(n *shim.Node) (bool, error) {
	p, e := c.testCondition(n)
	if e != nil {
		return false, e
	}
	if !p.known {
		return false, c.fail(c.at(shim.Unwrap(n)), "unsupported dynamic condition")
	}
	return p.truth, nil
}

func (c *compiler) testCondition(n *shim.Node) (predicate, error) {
	x := shim.Unwrap(n)
	if c.stackCaptureMember(x) || c.nodeProcessProperty(x, "nextTick") {
		return predicate{known: true, truth: true}, nil
	}
	switch x.Kind {
	case shim.Assertion:
		return c.testCondition(x.Expression())
	case shim.Assignment:
		b := x.AsBinaryExpression()
		switch b.OperatorToken.Kind {
		case shim.And, shim.Or:
			return c.shortCircuit(x, b.Left, b.Right, b.OperatorToken.Kind == shim.Or)
		}
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		if u.Operator == shim.Bang {
			p, e := c.testCondition(u.Operand)
			p.truth, p.inverted = !p.truth, !p.inverted
			return p, e
		}
	}
	v, e := c.expr(x)
	if e != nil {
		return predicate{}, e
	}
	truth, known := c.valueTruth(v)
	return predicate{v: v, known: known, truth: truth}, nil
}

// valueTruth is a proof about an already-evaluated value. Do not
// walk the expression again: its evaluation may have emitted effects.
func (c *compiler) valueTruth(v value) (bool, bool) {
	if v.undefined || v.null {
		return false, true
	}
	if v.fields != nil || v.fn != nil || v.class != nil || v.nodeHost != noNodeHost {
		return true, true
	}
	switch op := c.valueOp(v); op.Code {
	case ir.TrueValue:
		return true, true
	case ir.FalseValue:
		return false, true
	case ir.Text:
		return op.Literal != "", true
	}
	return false, false
}

// valueOp inspects the emitted definition, not a TypeScript annotation.
// In particular, reads and overloaded operations may still be dynamic.
func (c *compiler) valueOp(v value) ir.Apply {
	op, _ := c.p[v.id].(ir.Apply)
	return op
}

func (c *compiler) knownType(v value) string {
	if v.null {
		return "object"
	}
	if v.undefined {
		return "undefined"
	}
	if v.runtimeTag != "" {
		return v.runtimeTag
	}
	switch c.valueOp(v).Code {
	case ir.Missing:
		return "undefined"
	case ir.Text, ir.TypeOf:
		return "string"
	case ir.ToNumber, ir.Negate, ir.Multiply, ir.Length:
		return "number"
	case ir.TrueValue, ir.FalseValue, ir.Equal, ir.NotEqual, ir.NumberLT, ir.NumberLE, ir.NumberGT, ir.NumberGE, ir.IsArray:
		return "boolean"
	case ir.FunctionToken:
		return "function"
	case ir.NullValue, ir.Plain, ir.List, ir.NewMap, ir.NewRegexp:
		return "object"
	default:
		return ""
	}
}

func (c *compiler) boolean(n *shim.Node, b bool) value {
	if b {
		return c.apply(n, ir.TrueValue)
	}
	return c.apply(n, ir.FalseValue)
}

func (c *compiler) strictTag(v value) string {
	if v.null {
		return "null"
	}
	return c.knownType(v)
}
