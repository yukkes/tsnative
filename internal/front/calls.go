package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// A binding is a cell. Copying a value snapshots its current IR definition,
// while closures keep the defining environment and resolve the cell on use.
type cell struct {
	current value
	mutable bool
}
type scope struct {
	parent *scope
	names  map[string]*cell
}

func (s *scope) lookup(name string) *cell {
	for ; s != nil; s = s.parent {
		if b, ok := s.names[name]; ok {
			return b
		}
	}
	return nil
}
func (c *compiler) enter(nodes []*shim.Node, parent *scope) error {
	c.scope = &scope{parent: parent, names: map[string]*cell{}}
	for _, n := range nodes {
		var name *shim.Node
		switch n.Kind {
		case shim.Class, shim.Function:
			name = n.Name()
		case shim.Variable:
			name, _, _ = shim.Local(n)
		default:
			continue
		}
		if name == nil {
			return c.fail(c.at(n), "unsupported declaration")
		}
		if _, ok := c.names[name.Text()]; ok {
			return c.fail(c.at(name), "duplicate binding "+name.Text())
		}
		c.names[name.Text()] = nil
	}
	for _, n := range nodes {
		if n.Kind == shim.Function {
			v, e := c.function(n)
			if e != nil {
				return e
			}
			c.names[n.Name().Text()] = &cell{current: v}
		}
	}
	return nil
}

type closure struct {
	home           *class
	bound, lexical *value
	prefix         []value
	generator      bool
	src            *source
	node           *shim.Node
	env            *scope
}

func (c *compiler) function(n *shim.Node) (value, error) {
	if (n.Modifiers() != nil && !shim.Exported(n)) || n.Body() == nil {
		return value{}, c.fail(c.at(n), "unsupported function")
	}
	for _, param := range n.Parameters() {
		if param.Name().Kind != shim.Identifier || param.AsParameterDeclaration().DotDotDotToken != nil {
			return value{}, c.fail(c.at(param), "unsupported parameter")
		}
	}
	v := c.apply(n, ir.FunctionToken)
	v.fn = &closure{node: n, env: c.scope, src: c.source, lexical: c.receiver, generator: n.BodyData().AsteriskToken != nil}
	return v, nil
}

// Inline only statically known, finite calls. Evaluate every argument in the
// caller before creating a fresh activation, including excess arguments.
func (c *compiler) invoke(call *shim.Node, fn *closure) (value, error) {
	if fn.generator {
		return value{}, c.fail(c.at(call), "unsupported generator use outside for-of")
	}
	args, e := c.arguments(call)
	if e != nil {
		return value{}, e
	}
	return c.invokeWith(call, fn, nil, args)
}
func (c *compiler) arguments(call *shim.Node) ([]value, error) {
	args := make([]value, len(call.Arguments()))
	for i, arg := range call.Arguments() {
		v, e := c.expr(arg)
		if e != nil {
			return nil, e
		}
		args[i] = v
	}
	return args, nil
}
func (c *compiler) activate(call *shim.Node, fn *closure, args []value) (value, error) {
	if c.active[fn.node] || len(c.active) >= 100 || len(c.p) > 100000 {
		return value{}, c.fail(c.at(call), "unsupported recursive or oversized call expansion")
	}
	old, src := c.scope, c.source
	c.source = fn.src
	c.active[fn.node] = true
	defer func() { delete(c.active, fn.node); c.scope, c.source = old, src }()
	body := fn.node.Body()
	var stmts []*shim.Node
	if body.Kind == shim.Block {
		stmts = body.AsBlock().Statements.Nodes
	}
	if e := c.enter(stmts, fn.env); e != nil {
		return value{}, e
	}
	for _, param := range fn.node.Parameters() {
		name := param.Name().Text()
		if _, exists := c.names[name]; exists {
			return value{}, c.fail(c.at(param), "duplicate parameter")
		}
		c.names[name] = nil
	}
	for i, param := range fn.node.Parameters() {
		var v value
		if i < len(args) {
			v = args[i]
		} else {
			v = c.apply(param, ir.Missing)
		}
		if init := param.AsParameterDeclaration().Initializer; init != nil && v.undefined {
			var e error
			v, e = c.expr(init)
			if e != nil {
				return value{}, e
			}
		}
		c.names[param.Name().Text()] = &cell{current: v, mutable: true}
	}
	if body.Kind != shim.Block {
		return c.expr(body)
	}
	completion, e := c.sequence(stmts, nil)
	if e != nil {
		return value{}, e
	}
	if completion.kind == returned {
		return completion.v, nil
	}
	return c.apply(body, ir.Missing), nil
}
func (c *compiler) increment(x, operand *shim.Node) (value, error) {
	target := shim.Unwrap(operand)
	if target.Kind != shim.Identifier {
		return value{}, c.fail(c.at(target), "unsupported increment target")
	}
	b := c.lookup(target.Text())
	if b == nil || !b.mutable || b.current.fields != nil || b.current.fn != nil {
		return value{}, c.fail(c.at(target), "expected mutable primitive")
	}
	one := c.apply(x, ir.ToNumber, c.textValue(x, "1"))
	b.current = c.apply(x, ir.Add, c.apply(x, ir.ToNumber, b.current), one)
	return b.current, nil
}
func (c *compiler) global(name string) bool {
	for s := c.scope; s != nil; s = s.parent {
		if _, ok := s.names[name]; ok {
			return false
		}
	}
	return true
}
