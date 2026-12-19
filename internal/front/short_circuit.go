package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Boolean contexts only. Expression-valued logical operators must still
// preserve the operand's identity and shape, and use a separate path.
func (c *compiler) shortCircuit(n, left, right *shim.Node, or bool) (predicate, error) {
	l, e := c.testCondition(left)
	if e != nil {
		return predicate{}, e
	}
	if l.known {
		if l.truth == or {
			return predicate{known: true, truth: or}, nil
		}
		return c.testCondition(right)
	}
	if !c.isBranchExpression(right) {
		return predicate{}, c.fail(c.at(right), "unsupported short-circuit effect")
	}
	initial := c.boolean(n, or)
	span := c.span(c.at(n))
	slot := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Slot{Span: span, ID: slot, Initial: initial.id}, ir.If{Span: span, Condition: l.v.id})
	if l.inverted != or {
		c.p = append(c.p, ir.Else{Span: span})
	}
	r, e := c.testCondition(right)
	if e != nil {
		return predicate{}, e
	}
	result := r.v
	if r.known {
		result = c.boolean(n, r.truth)
	} else if r.inverted {
		result = c.apply(n, ir.LogicalNot, result)
	}
	c.p = append(c.p, ir.Store{Span: span, Slot: slot, Value: result.id}, ir.EndIf{Span: span})
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Load{Span: span, ID: id, Slot: slot})
	return predicate{v: value{id: id}}, nil
}
