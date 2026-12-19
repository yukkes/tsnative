package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) knownArrayName(n *shim.Node) bool {
	x := shim.Unwrap(n)
	if x.Kind != shim.Identifier {
		return false
	}
	b := c.lookup(x.Text())
	return b != nil && b.slot == nil && b.current.array
}

func (c *compiler) isKnownArrayPush(n *shim.Node) bool {
	if !directCall(n) || len(n.Arguments()) != 1 {
		return false
	}
	m := shim.Unwrap(n.Expression())
	return m.Kind == shim.Property && m.QuestionDotToken() == nil &&
		shim.Named(m.Name(), "push") && c.knownArrayName(m.Expression())
}

func (c *compiler) forStatement(n *shim.Node, yield consumer) error {
	if yield != nil || c.loopDepth != 0 {
		return c.fail(c.at(n), "unsupported nested or generator runtime for")
	}
	name, init, cond, post, body := shim.ForCounter(n)
	if name == nil || cond == nil || post == nil {
		return c.fail(c.at(n), "unsupported for counter")
	}
	upd := shim.Unwrap(post)
	var operand *shim.Node
	if upd.Kind == shim.Prefix && upd.AsPrefixUnaryExpression().Operator == shim.Increment {
		operand = upd.AsPrefixUnaryExpression().Operand
	}
	if upd.Kind == shim.Postfix && upd.AsPostfixUnaryExpression().Operator == shim.Increment {
		operand = upd.AsPostfixUnaryExpression().Operand
	}
	if operand == nil || !shim.Named(shim.Unwrap(operand), name.Text()) {
		return c.fail(c.at(post), "unsupported for update")
	}
	old := c.scope
	c.scope = &scope{parent: old, names: map[string]*cell{name.Text(): nil}}
	defer func() { c.scope = old }()
	initial, e := c.expr(init)
	if e != nil {
		return e
	}
	if c.knownType(initial) != "number" {
		return c.fail(c.at(init), "unsupported non-number for counter")
	}
	b := &cell{current: initial, mutable: true}
	c.names[name.Text()] = b
	if !c.isBranchExpression(cond) {
		return c.fail(c.at(cond), "unsupported for condition effect")
	}
	c.loopDepth++
	defer func() { c.loopDepth-- }()
	var writes []*cell
	if e := c.checkRuntimeArm(body, &writes); e != nil {
		return e
	}
	c.promoteSlot(n, b)
	for _, target := range writes {
		c.promoteSlot(n, target)
	}
	span := c.span(c.at(n))
	c.p = append(c.p, ir.Loop{Span: span})
	predicate, e := c.testCondition(cond)
	if e != nil {
		return e
	}
	test := predicate.v
	if predicate.known {
		test = c.boolean(cond, predicate.truth)
	} else if predicate.inverted {
		test = c.apply(cond, ir.LogicalNot, test)
	}
	c.p = append(c.p, ir.LoopCheck{Span: span, Condition: test.id})
	if e := c.emitRuntimeArm(n, body); e != nil {
		return e
	}
	c.p = append(c.p, ir.LoopPost{Span: span})
	current := c.readCell(post, b)
	after := c.apply(post, ir.Add, current, c.apply(post, ir.ToNumber, c.textValue(post, "1")))
	// Both operands here are proven numbers, so Add cannot concatenate.
	after.runtimeTag = "number"
	if e := c.assignCell(post, b, after); e != nil {
		return e
	}
	c.p = append(c.p, ir.EndLoop{Span: span})
	return nil
}
