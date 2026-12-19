package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) caughtBinding(n *shim.Node) *ir.ValueID {
	n = stripAssertions(n)
	if n.Kind == shim.Identifier {
		if b := c.lookup(n.Text()); b != nil {
			return b.caught
		}
	}
	return nil
}

func (c *compiler) caughtProperty(n *shim.Node) bool {
	return n.Kind == shim.Property && n.QuestionDotToken() == nil &&
		(shim.Named(n.Name(), "name") || shim.Named(n.Name(), "message")) &&
		c.caughtBinding(n.Expression()) != nil
}

// The first catch lowering is synchronous and has no completion transfers
// across the generated Go helper boundary. Allow only effects already
// understood by the tagged IR; ordinary try/finally remains independent.
func (c *compiler) checkCatchArm(n *shim.Node) error {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case shim.Block:
		for _, s := range n.AsBlock().Statements.Nodes {
			if err := c.checkCatchArm(s); err != nil {
				return err
			}
		}
		return nil
	case shim.Try:
		// Nested try/catch validates its own lexical environment on entry.
		if n.AsTryStatement().CatchClause != nil && n.AsTryStatement().FinallyBlock == nil {
			return nil
		}
	case shim.If:
		b := n.AsIfStatement()
		if c.isBranchExpression(b.Expression) {
			if err := c.checkCatchArm(b.ThenStatement); err != nil {
				return err
			}
			return c.checkCatchArm(b.ElseStatement)
		}
	case shim.Return:
		if c.catchReturn == nil {
			e := c.fail(c.at(n), "unsupported abrupt completion across catch")
			if !c.enableCatchReturn && len(c.active) != 0 {
				return &catchReturnNeeded{e}
			}
			return e
		}
		if c.catchReturnOperand(n.Expression()) {
			return nil
		}
		return c.fail(c.at(n), "unsupported catch-return operand")
	case shim.Break, shim.Continue:
		return c.fail(c.at(n), "unsupported abrupt completion across catch")
	case shim.Throw:
		if c.caughtBinding(n.Expression()) != nil || c.lexicalError(n.Expression()) != nil {
			return nil
		}
		if _, args, ok := c.errorConstructor(n.Expression()); ok && (len(args) == 0 || c.isBranchExpression(args[0])) {
			return nil
		}
		return c.fail(c.at(n), "unsupported throw inside catch region (expected a direct Error or known binding)")
	case shim.Variable:
		if bindings, init, ok := c.localConstObject(n); ok && c.confinedPerfBinding(bindings, init) {
			return nil
		}
		name, init := shim.Const(n)
		if name == nil || init == nil || shim.Exported(n) {
			break
		}
		switch name.Text() {
		case "console", "Number", "Object", "Error", "TypeError", "RangeError":
			break
		default:
			if c.isBranchExpression(init) {
				return nil
			}
		}
	case shim.Statement:
		x := shim.Unwrap(n.Expression())
		if directCall(x) && c.global("console") && method(x, "console", "log") && c.isBranchExpression(x) {
			return nil
		}
	case shim.Debugger:
		return c.debuggerStatement(n)
	}
	return c.fail(c.at(n), "unsupported effect inside catch region")
}

func (c *compiler) tryCatch(n *shim.Node, yield consumer) error {
	t := n.AsTryStatement()
	if yield != nil || c.returnTarget != nil || c.loopDepth > 0 || c.tryDepth > 0 || c.runtimeArmDepth > c.catchDepth || t.FinallyBlock != nil {
		return c.fail(c.at(n), "unsupported catch with finally or nonlocal activation")
	}
	ownsReturn := c.catchReturn != nil && containsCatchReturn(n, false)
	if ownsReturn && c.catchDepth != 0 {
		return c.fail(c.at(n), "unsupported nested catch return")
	}
	handler := t.CatchClause.AsCatchClause()
	var param *shim.Node
	if v := handler.VariableDeclaration; v != nil {
		param = v.Name()
		if param == nil || param.Kind != shim.Identifier {
			return c.fail(c.at(v), "unsupported catch binding pattern")
		}
		for _, decl := range handler.Block.AsBlock().Statements.Nodes {
			if decl.Kind != shim.Variable {
				continue
			}
			name, _ := shim.Const(decl)
			if name != nil && name.Text() == param.Text() {
				return c.fail(c.at(name), "duplicate catch binding")
			}
		}
	}
	if e := c.checkCatchArm(t.TryBlock); e != nil {
		return e
	}
	span := c.span(c.at(n))
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Try{Span: span, Caught: id})
	c.runtimeArmDepth++
	c.catchDepth++
	defer func() { c.runtimeArmDepth--; c.catchDepth-- }()
	if ownsReturn {
		c.catchReturn.protected = &id
		defer func() { c.catchReturn.protected = nil }()
	}
	if done, e := c.block(t.TryBlock, nil); e != nil {
		return e
	} else if done.kind != normal && !(ownsReturn && done.kind == runtimeTransfer) {
		return c.fail(c.at(n), "unsupported abrupt completion across catch")
	}
	c.p = append(c.p, ir.Catch{Span: span})
	if ownsReturn {
		c.catchReturn.protected = nil
	}
	old := c.scope
	defer func() { c.scope = old }()
	if param != nil {
		c.scope = &scope{parent: old, names: map[string]*cell{param.Text(): {caught: &id}}}
	}
	if e := c.checkCatchArm(handler.Block); e != nil {
		return e
	}
	if done, e := c.block(handler.Block, nil); e != nil {
		return e
	} else if done.kind != normal && !(ownsReturn && done.kind == runtimeTransfer) {
		return c.fail(c.at(n), "unsupported abrupt completion across catch")
	}
	c.p = append(c.p, ir.EndCatch{Span: span})
	if ownsReturn {
		c.finishCatchReturn(n)
	}
	return nil
}
