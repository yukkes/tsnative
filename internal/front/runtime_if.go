package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// For the first runtime joins, each arm must leave the compiler environment
// coherent. Admit local immutable bindings and selected scalar stores;
// do not speculatively invoke an arbitrary function or a getter.
func (c *compiler) checkRuntimeArm(n *shim.Node, writes *[]*cell) error {
	return c.checkRuntimeArms(writes, n)
}

func (c *compiler) checkRuntimeArms(writes *[]*cell, arms ...*shim.Node) error {
	blocked := map[string]bool{}
	for _, arm := range arms {
		collectRuntimeChanges(arm, blocked)
	}
	for _, arm := range arms {
		if e := c.checkRuntimeArmWithFacts(arm, writes, blocked); e != nil {
			return e
		}
	}
	return nil
}

func (c *compiler) checkRuntimeArmWithFacts(n *shim.Node, writes *[]*cell, blocked map[string]bool) error {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case shim.Block:
		for _, s := range n.AsBlock().Statements.Nodes {
			if e := c.checkRuntimeArmWithFacts(s, writes, blocked); e != nil {
				return e
			}
		}
		return nil
	case shim.If:
		stmt := n.AsIfStatement()
		if !c.isBranchExpression(stmt.Expression) {
			return c.fail(c.at(stmt.Expression), "unsupported dynamic branch effect")
		}
		if truth, known := c.runtimeTruthWithoutEvaluation(stmt.Expression, blocked); known {
			if truth {
				return c.checkRuntimeArmWithFacts(stmt.ThenStatement, writes, blocked)
			}
			return c.checkRuntimeArmWithFacts(stmt.ElseStatement, writes, blocked)
		}
		if e := c.checkRuntimeArmWithFacts(stmt.ThenStatement, writes, blocked); e != nil {
			return e
		}
		return c.checkRuntimeArmWithFacts(stmt.ElseStatement, writes, blocked)
	case shim.Variable:
		name, init := shim.Const(n)
		if name != nil && !shim.Exported(n) && init != nil {
			acceptable := c.isBranchExpression(init)
			if class, args, ok := c.errorConstructor(init); ok && len(c.active) != 0 && !blocked[class] {
				acceptable = len(args) == 0 || c.isBranchExpression(args[0])
			}
			if !acceptable {
				return c.fail(c.at(n), "unsupported dynamic branch declaration")
			}
			// The arm is checked before its lexical scope exists.
			// Do not let a declaration replace a builtin accepted
			// by that check with a user-supplied callable.
			switch name.Text() {
			case "console", "Number", "Object", "Error", "TypeError", "RangeError":
			default:
				return nil
			}
		}
		return c.fail(c.at(n), "unsupported dynamic branch declaration")
	case shim.Statement:
		x := shim.Unwrap(n.Expression())
		if x.Kind == shim.Assignment {
			a := x.AsBinaryExpression()
			lhs := shim.Unwrap(a.Left)
			if a.OperatorToken.Kind == shim.Equals && lhs.Kind == shim.Identifier && c.isBranchExpression(a.Right) {
				if b := c.lookup(lhs.Text()); b != nil && b.mutable && !b.moduleLet && b.owner == nil && c.scalarSlotTag(b) != "" {
					*writes = append(*writes, b)
					return nil
				}
			}
		}
		if directCall(x) && !blocked["Error"] && c.stackCaptureMember(x.Expression()) {
			args := x.Arguments()
			if len(args) < 1 || len(args) > 2 || len(args) == 2 && !c.isBranchExpression(args[1]) {
				return c.fail(c.at(x), "unsupported captureStackTrace arguments")
			}
			return nil // checked against the actual Error binding during lowering
		}
		if c.runtimeHelper(x) != nil {
			for _, arg := range x.Arguments() {
				if !c.isBranchExpression(arg) {
					return c.fail(c.at(arg), "unsupported runtime helper argument effect")
				}
			}
			return nil
		}
		if c.isKnownArrayPush(x) && c.isBranchExpression(x.Arguments()[0]) {
			return nil
		}
		if directCall(x) && method(x, "console", "log") {
			for _, arg := range x.Arguments() {
				if !c.isBranchExpression(arg) {
					return c.fail(c.at(arg), "unsupported dynamic branch effect")
				}
			}
			return nil
		}
	case shim.Debugger:
		return c.debuggerStatement(n)
	case shim.Throw:
		if c.caughtBinding(n.Expression()) != nil {
			return nil
		}
		// The guard precedes declaration execution; an identifier throw in
		// an activation must still resolve to a bound Error when emitted.
		if len(c.active) != 0 && shim.Unwrap(n.Expression()).Kind == shim.Identifier {
			return nil
		}
		if _, args, ok := c.errorConstructor(n.Expression()); ok && (len(args) == 0 || c.isBranchExpression(args[0])) {
			return nil
		}
	case shim.Break, shim.Continue:
		if c.loopDepth > 0 {
			return nil
		}
		return c.fail(c.at(n), "unsupported dynamic branch completion")
	case shim.Return:
		if c.catchReturn != nil && c.catchReturnOperand(n.Expression()) {
			return nil
		}
		if c.returnTarget != nil && (n.Expression() == nil || c.isBranchExpression(n.Expression())) {
			return nil
		}
		return c.fail(c.at(n), "unsupported dynamic branch completion")
	}
	return c.fail(c.at(n), "unsupported dynamic branch effect")
}

func (c *compiler) isBranchExpression(n *shim.Node) bool {
	x := shim.Unwrap(n)
	switch x.Kind {
	case shim.Identifier, shim.String, shim.PlainTemplate, shim.Numeric, shim.True, shim.False, shim.Null:
		return true
	case shim.Conditional:
		b := x.AsConditionalExpression()
		return c.isBranchExpression(b.Condition) && c.isBranchExpression(b.WhenTrue) && c.isBranchExpression(b.WhenFalse)
	case shim.Template:
		for _, node := range x.AsTemplateExpression().TemplateSpans.Nodes {
			if !c.isBranchExpression(node.AsTemplateSpan().Expression) {
				return false
			}
		}
		return true
	case shim.Assertion, shim.TypeOf:
		return c.isBranchExpression(x.Expression())
	case shim.Property:
		return c.stackCaptureMember(x) || c.caughtProperty(x) || x.QuestionDotToken() == nil && shim.Named(x.Name(), "length") && c.knownArrayName(x.Expression())
	case shim.Index:
		return x.QuestionDotToken() == nil && c.knownArrayName(x.Expression()) && c.isBranchExpression(x.AsElementAccessExpression().ArgumentExpression)
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		return (u.Operator == shim.Bang || u.Operator == shim.Minus) && c.isBranchExpression(u.Operand)
	case shim.Assignment:
		b := x.AsBinaryExpression()
		switch b.OperatorToken.Kind {
		case shim.StrictEqual, shim.StrictNotEqual, shim.Plus, shim.Multiply, shim.And, shim.Or,
			shim.LessThan, shim.LessThanEqual, shim.GreaterThan, shim.GreaterThanEqual:
			return c.isBranchExpression(b.Left) && c.isBranchExpression(b.Right)
		}
	case shim.Call:
		if !directCall(x) {
			return false
		}
		args := x.Arguments()
		if c.global("console") && method(x, "console", "log") {
			for _, arg := range args {
				if !c.isBranchExpression(arg) {
					return false
				}
			}
			return true
		}
		if len(args) == 1 && c.global("Number") && shim.Named(shim.Unwrap(x.Expression()), "Number") {
			return c.isBranchExpression(args[0])
		}
		if len(args) == 2 && c.global("Object") && method(x, "Object", "is") {
			return c.isBranchExpression(args[0]) && c.isBranchExpression(args[1])
		}
		if c.isRuntimePredicate(x) {
			for _, arg := range args {
				if !c.isBranchExpression(arg) {
					return false
				}
			}
			return true
		}
	}
	return false
}

func (c *compiler) runArm(n *shim.Node, yield consumer) (completion, error) {
	if n == nil {
		return completion{}, nil
	}
	switch n.Kind {
	case shim.Function, shim.Class, shim.Variable:
		return completion{}, c.fail(c.at(n), "unsupported declaration as unbraced branch")
	}
	return c.sequence([]*shim.Node{n}, yield)
}

func (c *compiler) ifStatement(n *shim.Node, yield consumer) (completion, error) {
	stmt := n.AsIfStatement()
	p, e := c.testCondition(stmt.Expression)
	if e != nil {
		return completion{}, e
	}
	yes, no := stmt.ThenStatement, stmt.ElseStatement
	if p.known {
		if p.truth {
			return c.runArm(yes, yield)
		}
		return c.runArm(no, yield)
	}
	if yield != nil {
		return completion{}, c.fail(c.at(n), "unsupported dynamic branch in generator")
	}
	var writes []*cell
	if e := c.checkRuntimeArms(&writes, yes, no); e != nil {
		return completion{}, e
	}
	for _, b := range writes {
		c.promoteSlot(n, b)
	}
	if p.inverted {
		yes, no = no, yes
	}
	span := c.span(c.at(n))
	c.p = append(c.p, ir.If{Span: span, Condition: p.v.id})
	if e := c.emitRuntimeArm(n, yes); e != nil {
		return completion{}, e
	}
	if no != nil {
		c.p = append(c.p, ir.Else{Span: span})
		if e := c.emitRuntimeArm(n, no); e != nil {
			return completion{}, e
		}
	}
	c.p = append(c.p, ir.EndIf{Span: span})
	return completion{}, nil
}

func (c *compiler) emitRuntimeArm(n, arm *shim.Node) error {
	c.runtimeArmDepth++
	defer func() { c.runtimeArmDepth-- }()
	done, e := c.runArm(arm, nil)
	if e == nil && done.kind != normal && done.kind != runtimeTransfer {
		return c.fail(c.at(n), "unsupported dynamic branch completion")
	}
	return e
}
