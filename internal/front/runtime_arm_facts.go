package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Block names across both arms before looking at any condition. This
// deliberately overestimates: even a store in a dead arm or a name in
// an unrelated nested scope blocks the proof. Accepted side effects
// outside this set cannot assign or replace a lexical binding.
func collectRuntimeChanges(n *shim.Node, blocked map[string]bool) {
	if n == nil {
		return
	}
	switch n.Kind {
	case shim.Block:
		for _, s := range n.AsBlock().Statements.Nodes {
			collectRuntimeChanges(s, blocked)
		}
	case shim.If:
		s := n.AsIfStatement()
		collectRuntimeChanges(s.ThenStatement, blocked)
		collectRuntimeChanges(s.ElseStatement, blocked)
	case shim.Variable:
		name, _, _ := shim.Local(n, false)
		if name != nil {
			blocked[name.Text()] = true
		}
	case shim.Statement:
		x := shim.Unwrap(n.Expression())
		var target *shim.Node
		switch x.Kind {
		case shim.Assignment:
			target = x.AsBinaryExpression().Left
		case shim.Postfix:
			target = x.AsPostfixUnaryExpression().Operand
		case shim.Prefix:
			target = x.AsPrefixUnaryExpression().Operand
		}
		if target != nil {
			l := shim.Unwrap(target)
			if l.Kind == shim.Identifier {
				blocked[l.Text()] = true
			}
		}
	}
}

// Match the same truth facts as testCondition, but only for syntax
// that cannot execute code. Aliases of runtime slots and uncertain
// lexical scopes never make an unsupported branch disappear.
func (c *compiler) runtimeTruthWithoutEvaluation(n *shim.Node, blocked map[string]bool) (bool, bool) {
	x := shim.Unwrap(n)
	if !blocked["Error"] && c.stackCaptureMember(x) {
		return true, true
	}
	switch x.Kind {
	case shim.Assertion:
		return c.runtimeTruthWithoutEvaluation(x.Expression(), blocked)
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		if u.Operator == shim.Bang {
			truth, known := c.runtimeTruthWithoutEvaluation(u.Operand, blocked)
			return !truth, known
		}
	case shim.True:
		return true, true
	case shim.False, shim.Null:
		return false, true
	case shim.String, shim.PlainTemplate:
		return x.Text() != "", true
	case shim.Identifier:
		name := x.Text()
		if blocked[name] {
			return false, false
		}
		if name == "undefined" && c.global(name) {
			return false, true
		}
		b := c.lookup(name)
		if b == nil || b.slot != nil || b.exception != nil {
			return false, false
		}
		v := b.current
		if v.null || v.undefined {
			return false, true
		}
		if v.fields != nil || v.fn != nil || v.class != nil {
			return true, true
		}
		switch op := c.valueOp(v); op.Code {
		case ir.FalseValue:
			return false, true
		case ir.TrueValue:
			return true, true
		case ir.Text:
			return op.Literal != "", true
		}
	}
	return false, false
}
