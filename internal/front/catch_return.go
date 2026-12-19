package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// catchReturnNeeded is emitted only if the existing lowering actually
// reaches an unsupported return inside a protected region.
type catchReturnNeeded struct{ error }

type catchReturnRegion struct {
	result    returnRegion
	completed ir.ValueID
	protected *ir.ValueID
	record    map[string]catchFieldShape
}

// Search only the current synchronous activation and in-scope catch arms.
func containsCatchReturn(n *shim.Node, inCatch bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case shim.Return:
		return inCatch
	case shim.Block:
		for _, s := range n.AsBlock().Statements.Nodes {
			if containsCatchReturn(s, inCatch) {
				return true
			}
		}
	case shim.If:
		b := n.AsIfStatement()
		return containsCatchReturn(b.ThenStatement, inCatch) || containsCatchReturn(b.ElseStatement, inCatch)
	case shim.Try:
		b := n.AsTryStatement()
		if b.CatchClause == nil {
			return containsCatchReturn(b.TryBlock, inCatch) || containsCatchReturn(b.FinallyBlock, inCatch)
		}
		return containsCatchReturn(b.TryBlock, true) || containsCatchReturn(b.CatchClause.AsCatchClause().Block, true)
	}
	return false
}

func (c *compiler) runCatchReturnRegion(body *shim.Node, stmts []*shim.Node) (value, error) {
	initial := c.apply(body, ir.Missing)
	normalbit := c.apply(body, ir.FalseValue)
	span := c.span(c.at(body))
	r := &catchReturnRegion{
		result:    returnRegion{slot: ir.ValueID(len(c.p))},
		completed: ir.ValueID(len(c.p) + 1),
	}
	c.catchReturn = r
	c.p = append(c.p, ir.Slot{Span: span, ID: r.result.slot, Initial: initial.id},
		ir.Slot{Span: span, ID: r.completed, Initial: normalbit.id}, ir.Region{Span: span})
	done, err := c.sequence(stmts, nil)
	if err != nil {
		return value{}, err
	}
	if done.kind != normal && done.kind != runtimeTransfer {
		return value{}, c.fail(c.at(body), "unsupported catch-return activation completion")
	}
	c.p = append(c.p, ir.EndRegion{Span: span})
	if done.kind == normal {
		r.result.noteResult("undefined")
	}
	if r.result.tag == "" {
		return value{}, c.fail(c.at(body), "unsupported mixed catch-return result tags")
	}
	id := ir.ValueID(len(c.p))
	output := scalarValue(id, r.result.tag)
	if r.result.tag == catchRecordTag {
		output = catchRecordResult(id, r.record)
	}
	// Loading an object slot keeps its runtime Value/reference. The
	// caller metadata above does not construct or copy the object.
	c.p = append(c.p, ir.Load{Span: span, ID: id, Slot: r.result.slot})
	return output, nil
}

func (c *compiler) catchReturnOperand(n *shim.Node) bool {
	if n != nil {
		if x := stripAssertions(n); x.Kind == shim.Object {
			return c.catchRecordOperand(x)
		}
	}
	return c.catchScalarReturnOperand(n)
}

func (c *compiler) catchScalarReturnOperand(n *shim.Node) bool {
	if n == nil || c.isBranchExpression(n) {
		return true
	}
	x := shim.Unwrap(n)
	if c.runtimeHelper(x) == nil {
		return false
	}
	for _, arg := range x.Arguments() {
		if !c.isBranchExpression(arg) {
			return false
		}
	}
	return true // the existing runtime helper checker still validates its body
}

func (c *compiler) emitCatchReturn(n *shim.Node) (completion, error) {
	var output value
	if n.Expression() == nil {
		output = c.apply(n, ir.Missing)
	} else {
		if !c.catchReturnOperand(n.Expression()) {
			return completion{}, c.fail(c.at(n), "unsupported catch-return operand")
		}
		v, err := c.expr(n.Expression())
		if err != nil {
			return completion{}, err
		}
		output = v
	}
	tag, scalar := c.primitiveTag(output)
	if n.Expression() != nil && stripAssertions(n.Expression()).Kind == shim.Object {
		if err := c.noteCatchRecord(n, output); err != nil {
			return completion{}, err
		}
		tag = catchRecordTag
	} else if !scalar || tag == "" {
		return completion{}, c.fail(c.at(n), "unsupported non-scalar catch return")
	}
	r := c.catchReturn
	r.result.noteResult(tag)
	span := c.span(c.at(n))
	// Only commit after evaluating the original return operand: a JS
	// exception from it reaches catch without storing a completed result.
	c.p = append(c.p, ir.Store{Span: span, Slot: r.result.slot, Value: output.id})
	if r.protected == nil {
		c.p = append(c.p, ir.Leave{Span: span})
	} else {
		confirmed := c.apply(n, ir.TrueValue)
		c.p = append(c.p, ir.Store{Span: span, Slot: r.completed, Value: confirmed.id},
			ir.ReturnTry{Span: span, Caught: *r.protected})
	}
	return completion{kind: runtimeTransfer}, nil
}

func (c *compiler) finishCatchReturn(n *shim.Node) {
	r := c.catchReturn
	span := c.span(c.at(n))
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Load{Span: span, ID: id, Slot: r.completed},
		ir.If{Span: span, Condition: id}, ir.Leave{Span: span}, ir.EndIf{Span: span})
}
