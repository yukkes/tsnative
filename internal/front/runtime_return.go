package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type returnRegion struct {
	slot    ir.ValueID
	tag     string
	count   int
	nullish bool
}

func includesLoopReturn(stmts []*shim.Node) bool {
	for _, s := range stmts {
		if loopReturn(s, false) {
			return true
		}
	}
	return false
}

// Select only ordinary-loop activations. Function declarations, nested
// closures, and constructor returns retain their existing lowering.
func loopReturn(n *shim.Node, inLoop bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case shim.Return:
		return inLoop
	case shim.For:
		return loopReturn(n.Statement(), true)
	case shim.Block:
		for _, s := range n.AsBlock().Statements.Nodes {
			if loopReturn(s, inLoop) {
				return true
			}
		}
	case shim.If:
		b := n.AsIfStatement()
		switch shim.Unwrap(b.Expression).Kind {
		case shim.True:
			return loopReturn(b.ThenStatement, inLoop)
		case shim.False, shim.Null:
			return loopReturn(b.ElseStatement, inLoop)
		}
		return loopReturn(b.ThenStatement, inLoop) || loopReturn(b.ElseStatement, inLoop)
	case shim.Try:
		b := n.AsTryStatement()
		return loopReturn(b.TryBlock, inLoop) || loopReturn(b.FinallyBlock, inLoop)
	}
	return false
}

func (c *compiler) runReturnRegion(n *shim.Node, stmts []*shim.Node) (value, error) {
	initial := c.apply(n, ir.Missing)
	span := c.span(c.at(n))
	region := &returnRegion{slot: ir.ValueID(len(c.p))}
	c.returnTarget = region
	c.p = append(c.p, ir.Slot{Span: span, ID: region.slot, Initial: initial.id}, ir.Region{Span: span})
	done, e := c.sequence(stmts, nil)
	if e != nil {
		return value{}, e
	}
	if done.kind != normal && done.kind != runtimeTransfer {
		return value{}, c.fail(c.at(n), "unsupported runtime activation completion")
	}
	c.p = append(c.p, ir.EndRegion{Span: span})
	if done.kind == normal {
		// Falling through a JavaScript function leaves the initial
		// undefined in the slot, even if another path returns a value.
		region.noteResult("undefined")
	}
	if region.tag == "" && region.nullish {
		return value{}, c.fail(c.at(n), "unsupported mixed nullish runtime return")
	}
	v := value{id: ir.ValueID(len(c.p))}
	switch region.tag {
	case "null":
		v.null = true
	case "undefined":
		v.undefined = true
	default:
		v.runtimeTag = region.tag
		v.isString = region.tag == "string"
	}
	c.p = append(c.p, ir.Load{Span: span, ID: v.id, Slot: region.slot})
	return v, nil
}

func (c *compiler) runtimeReturn(n *shim.Node) (completion, error) {
	var v value
	var e error
	if n.Expression() == nil {
		v = c.apply(n, ir.Missing)
	} else {
		v, e = c.expr(n.Expression())
	}
	if e != nil {
		return completion{}, e
	}
	tag := c.strictTag(v)
	switch tag {
	case "undefined", "null", "boolean", "number", "string":
	default:
		return completion{}, c.fail(c.at(n), "unsupported non-scalar runtime return")
	}
	r := c.returnTarget
	r.noteResult(tag)
	span := c.span(c.at(n))
	c.p = append(c.p, ir.Store{Span: span, Slot: r.slot, Value: v.id}, ir.Leave{Span: span})
	return completion{kind: runtimeTransfer}, nil
}

func (r *returnRegion) noteResult(tag string) {
	if r.count == 0 {
		r.tag = tag
	} else if r.tag != tag {
		r.tag = ""
	}
	r.nullish = r.nullish || tag == "null" || tag == "undefined"
	r.count++
}
