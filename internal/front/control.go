package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type completionKind uint8

const (
	normal completionKind = iota
	returned
	broken
	runtimeTransfer
)

type completion struct {
	kind completionKind
	v    value
}
type consumer func(value) (completion, error)

func (c *compiler) block(n *shim.Node, yield consumer) (completion, error) {
	old := c.scope
	defer func() { c.scope = old }()
	stmts := n.AsBlock().Statements.Nodes
	if e := c.enter(stmts, old); e != nil {
		return completion{}, e
	}
	return c.sequence(stmts, yield)
}

// A pending return or break crosses every enclosing finally. An abrupt
// completion from cleanup supersedes the pending one.
func (c *compiler) sequence(stmts []*shim.Node, yield consumer) (completion, error) {
	for _, stmt := range stmts {
		var done completion
		var err error
		switch stmt.Kind {
		case shim.If:
			done, err = c.ifStatement(stmt, yield)
		case shim.For:
			if c.catchReturn != nil {
				return completion{}, c.fail(c.at(stmt), "unsupported loop in catch-return activation")
			}
			err = c.forStatement(stmt, yield)
		case shim.Return:
			if c.catchReturn != nil {
				return c.emitCatchReturn(stmt)
			}
			if c.returnTarget != nil {
				return c.runtimeReturn(stmt)
			}
			if stmt.Expression() == nil {
				return completion{returned, c.apply(stmt, ir.Missing)}, nil
			}
			v, e := c.expr(stmt.Expression())
			return completion{returned, v}, e
		case shim.Break:
			if stmt.AsBreakStatement().Label != nil {
				return completion{}, c.fail(c.at(stmt), "unsupported labeled break")
			}
			if c.loopDepth > 0 {
				c.p = append(c.p, ir.Break{Span: c.span(c.at(stmt))})
				return completion{kind: runtimeTransfer}, nil
			}
			return completion{kind: broken}, nil
		case shim.Continue:
			if stmt.AsContinueStatement().Label != nil {
				return completion{}, c.fail(c.at(stmt), "unsupported labeled continue")
			}
			if c.loopDepth == 0 {
				return completion{}, c.fail(c.at(stmt), "unsupported continue outside a runtime loop")
			}
			c.p = append(c.p, ir.Continue{Span: c.span(c.at(stmt))})
			return completion{kind: runtimeTransfer}, nil
		case shim.Try:
			if stmt.AsTryStatement().CatchClause != nil {
				err = c.tryCatch(stmt, yield)
				break
			}
			if c.returnTarget != nil {
				return completion{}, c.fail(c.at(stmt), "unsupported try in a runtime return activation")
			}
			if c.catchReturn != nil {
				return completion{}, c.fail(c.at(stmt), "unsupported finally in catch-return activation")
			}
			t := stmt.AsTryStatement()
			if t.FinallyBlock == nil {
				return completion{}, c.fail(c.at(stmt), "unsupported catch")
			}
			c.tryDepth++
			pending, e := c.block(t.TryBlock, yield)
			if e != nil {
				c.tryDepth--
				return completion{}, e
			}
			done, err = c.block(t.FinallyBlock, yield)
			c.tryDepth--
			if done.kind == normal {
				done = pending
			}
		case shim.Block:
			done, err = c.block(stmt, yield)
		default:
			if stmt.Kind == shim.Statement && stmt.Expression().Kind == shim.Yield {
				y := stmt.Expression()
				if yield == nil || y.AsYieldExpression().AsteriskToken != nil || y.Expression() == nil {
					return completion{}, c.fail(c.at(y), "unsupported yield")
				}
				v, e := c.expr(y.Expression())
				if e != nil {
					return completion{}, e
				}
				done, err = yield(v)
			} else {
				err = c.statement(stmt)
			}
		}
		if err != nil || done.kind != normal {
			return done, err
		}
	}
	return completion{}, nil
}

// For a statically resolved finite generator, interleave the loop body at
// each yield. Break propagates out through generator cleanup before resuming.
func (c *compiler) forOf(n *shim.Node) error {
	name := shim.LoopBinding(n)
	call := shim.Unwrap(n.Expression())
	if name == nil || !directCall(call) || len(call.Arguments()) != 0 || n.Statement().Kind != shim.Block {
		return c.fail(c.at(n), "unsupported for-of")
	}
	f, e := c.expr(call.Expression())
	if e != nil {
		return e
	}
	fn := f.fn
	if fn == nil || !fn.generator || len(fn.node.Parameters()) != 0 || c.active[fn.node] {
		return c.fail(c.at(n), "unsupported iterator")
	}
	loop, src := c.scope, c.source
	c.scope, c.source = fn.env, fn.src
	c.active[fn.node] = true
	defer func() { delete(c.active, fn.node); c.scope, c.source = loop, src }()
	_, e = c.block(fn.node.Body(), func(v value) (completion, error) {
		gen, origin := c.scope, c.source
		defer func() { c.scope, c.source = gen, origin }()
		c.source = src
		c.scope = &scope{parent: loop, names: map[string]*cell{name.Text(): {current: v}}}
		done, err := c.block(n.Statement(), nil)
		if done.kind == returned && err == nil {
			return completion{}, c.fail(c.at(n), "unsupported return from loop")
		}
		return done, err
	})
	return e
}
