package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// An unknown tag can still be a proven non-nullish scalar: a join of
// different known non-nullish scalar values retains that guarantee.
func (c *compiler) primitiveTag(v value) (string, bool) {
	switch tag := c.strictTag(v); tag {
	case "null", "undefined", "string", "boolean", "number":
		return tag, true
	}
	return "", v.scalar
}

func scalarValue(id ir.ValueID, tag string) value {
	v := value{id: id, scalar: true}
	switch tag {
	case "null":
		v.null = true
	case "undefined":
		v.undefined = true
	default:
		v.runtimeTag = tag
		v.isString = tag == "string"
	}
	return v
}

func (c *compiler) conditionalValue(n *shim.Node) (value, error) {
	x := n.AsConditionalExpression()
	test, e := c.testCondition(x.Condition)
	if e != nil {
		return value{}, e
	}
	if test.known {
		if test.truth {
			return c.expr(x.WhenTrue)
		}
		return c.expr(x.WhenFalse)
	}
	yes, no := x.WhenTrue, x.WhenFalse
	for _, arm := range []*shim.Node{yes, no} {
		if !c.isBranchExpression(arm) {
			return value{}, c.fail(c.at(arm), "unsupported dynamic conditional effect")
		}
	}
	if test.inverted {
		yes, no = no, yes
	}
	span := c.span(c.at(n))
	initial := c.apply(n, ir.Missing)
	slot := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Slot{Span: span, ID: slot, Initial: initial.id}, ir.If{Span: span, Condition: test.v.id})
	c.runtimeArmDepth++
	defer func() { c.runtimeArmDepth-- }()
	var join returnRegion
	for i, arm := range []*shim.Node{yes, no} {
		if i != 0 {
			c.p = append(c.p, ir.Else{Span: span})
		}
		v, e := c.expr(arm)
		if e != nil {
			return value{}, e
		}
		tag, ok := c.primitiveTag(v)
		if !ok {
			return value{}, c.fail(c.at(arm), "unsupported non-scalar dynamic conditional")
		}
		join.noteResult(tag)
		c.p = append(c.p, ir.Store{Span: span, Slot: slot, Value: v.id})
	}
	if join.tag == "" && join.nullish {
		return value{}, c.fail(c.at(n), "unsupported mixed nullish dynamic conditional")
	}
	c.p = append(c.p, ir.EndIf{Span: span})
	result := scalarValue(ir.ValueID(len(c.p)), join.tag)
	c.p = append(c.p, ir.Load{Span: span, ID: result.id, Slot: slot})
	return result, nil
}
