package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// A binding is a cell. Copying a value snapshots its current IR definition,
// while closures keep the defining environment and resolve the cell on use.
type cell struct {
	// exception is a confined built-in Error binding, not a general object
	// value. Only throw may consume it.
	exception *boundError
	caught    *ir.ValueID
	current   value
	mutable   bool
	moduleLet bool
	owner     *value
	slot      *ir.ValueID
	slotTag   string
	key       string
}
type scope struct {
	parent      *scope
	names       map[string]*cell
	importNames map[string]bool
	namespace   bool
	module      bool
}

func (s *scope) lookup(name string) *cell {
	for ; s != nil; s = s.parent {
		if b, ok := s.names[name]; ok {
			return b
		}
	}
	return nil
}

// Read and write authority are separate: lexical imports read the
// original cell, and only its owner (not the alias) can update it.
func (c *compiler) writableCell(target *shim.Node) (*cell, error) {
	name := target.Text()
	for s := c.scope; s != nil; s = s.parent {
		b, found := s.names[name]
		if !found {
			continue
		}
		if s.importNames[name] {
			return nil, c.fail(c.at(target), "cannot assign to read-only import "+name)
		}
		if b == nil || !b.mutable {
			break
		}
		if b.moduleLet && (c.runtimeArmDepth != 0 || c.loopDepth != 0 || c.tryDepth != 0 || c.catchDepth != 0 || c.returnTarget != nil) {
			return nil, c.fail(c.at(target), "unsupported dynamic write to module export "+name)
		}
		return b, nil
	}
	return nil, c.fail(c.at(target), "expected mutable binding")
}

func (c *compiler) enter(nodes []*shim.Node, parent *scope) error {
	return c.enterScope(nodes, parent, false, false)
}

func (c *compiler) enterScope(nodes []*shim.Node, parent *scope, namespace, module bool) error {
	c.scope = &scope{parent: parent, names: map[string]*cell{}, namespace: namespace, module: module}
	functions, augmented := map[string]bool{}, map[string]bool{}
	for _, n := range nodes {
		if shim.Ambient(n) {
			continue
		}
		var name *shim.Node
		switch n.Kind {
		case shim.Enum, shim.Class, shim.Function:
			name = n.Name()
		case shim.Namespace:
			name, _ = shim.NamespaceBlock(n)
		case shim.Variable:
			if bindings, _, ok := c.localConstObject(n); ok {
				// Reserve every name before evaluating any initializer:
				// lookup must not fall through to an outer binding.
				for _, binding := range bindings {
					name := binding.Name()
					if _, exists := c.names[name.Text()]; exists {
						return c.fail(c.at(name), "duplicate binding "+name.Text())
					}
					c.names[name.Text()] = nil
				}
				continue
			}
			if module {
				name = shim.ModuleLet(n)
			}
			if name == nil {
				name, _, _ = shim.Local(n, namespace)
			}
		default:
			continue
		}
		if name == nil {
			return c.fail(c.at(n), "unsupported declaration")
		}
		key := name.Text()
		if _, ok := c.names[key]; ok {
			if n.Kind == shim.Namespace && functions[key] && !augmented[key] {
				augmented[key] = true
				continue
			}
			return c.fail(c.at(name), "duplicate binding "+key)
		}
		c.names[key] = nil
		functions[key] = n.Kind == shim.Function
	}
	for _, n := range nodes {
		if shim.Ambient(n) {
			continue
		}
		if n.Kind == shim.Function {
			v, e := c.function(n)
			if e != nil {
				return e
			}
			key := n.Name().Text()
			if augmented[key] {
				v = namespaceValue(v)
			}
			c.names[key] = &cell{current: v}
		}
	}
	return nil
}

type closure struct {
	intrinsic      ir.Builtin
	home           *class
	staticHome     bool
	bound, lexical *value
	prefix         []value
	generator      bool
	src            *source
	node           *shim.Node
	env            *scope
}

func (c *compiler) function(n *shim.Node) (value, error) {
	if (n.Modifiers() != nil && !shim.Exported(n) && !shim.StaticMethod(n)) || n.Body() == nil {
		return value{}, c.fail(c.at(n), "unsupported function")
	}
	params := parameters(n)
	for i, param := range params {
		if _, ok := shim.ParameterBindings(param); !ok || (param.AsParameterDeclaration().DotDotDotToken != nil && (i != len(params)-1 || param.AsParameterDeclaration().Initializer != nil)) {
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
	frame := c.pushSourceFrame(call, fn)
	defer frame()
	oldReturn, oldLoop, oldCatchReturn := c.returnTarget, c.loopDepth, c.catchReturn
	c.returnTarget, c.loopDepth, c.catchReturn = nil, 0, nil
	defer func() { c.returnTarget, c.loopDepth, c.catchReturn = oldReturn, oldLoop, oldCatchReturn }()
	c.source = fn.src
	c.active[fn.node] = true
	defer func() { delete(c.active, fn.node); c.scope, c.source = old, src }()
	body := fn.node.Body()
	var stmts []*shim.Node
	guardHelper := c.runtimeArmDepth > 0 && body.Kind == shim.Block
	if guardHelper && !eligibleRuntimeHelper(fn) {
		return value{}, c.fail(c.at(body), "unsupported runtime helper activation")
	}
	if body.Kind == shim.Block {
		stmts = body.AsBlock().Statements.Nodes
	}
	if e := c.enter(stmts, fn.env); e != nil {
		return value{}, e
	}
	for _, param := range parameters(fn.node) {
		bindings, ok := shim.ParameterBindings(param)
		if !ok {
			return value{}, c.fail(c.at(param), "unsupported parameter")
		}
		for _, binding := range bindings {
			name := binding.Name().Text()
			if _, exists := c.names[name]; exists {
				return value{}, c.fail(c.at(param), "duplicate parameter")
			}
			c.names[name] = nil
		}
	}
	for i, param := range parameters(fn.node) {
		var v value
		if param.AsParameterDeclaration().DotDotDotToken != nil {
			v = c.apply(param, ir.List)
			v.array = true
			v.fields = map[string]value{}
			for j := i; j < len(args); j++ {
				if args[j].fields != nil || args[j].fn != nil {
					return value{}, c.fail(c.at(param), "unsupported nested rest argument")
				}
				c.apply(param, ir.Push, v, args[j])
			}
		} else if i < len(args) {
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
		bindings, _ := shim.ParameterBindings(param)
		if param.Name().Kind != shim.Identifier && (v.fields == nil || v.array) {
			return value{}, c.fail(c.at(param), "expected object argument")
		}
		for _, binding := range bindings {
			field := v
			if binding != param {
				var e error
				field, e = c.member(binding, v)
				if e != nil {
					return value{}, e
				}
			}
			c.names[binding.Name().Text()] = &cell{current: field, mutable: true}
		}
	}
	if body.Kind != shim.Block {
		return c.expr(body)
	}
	if guardHelper {
		var writes []*cell
		if e := c.checkRuntimeArm(body, &writes); e != nil {
			return value{}, e
		}
		// A call emitted in one runtime arm may not change compiler
		// state or introduce a slot that another arm expects to exist.
		if len(writes) != 0 {
			return value{}, c.fail(c.at(body), "unsupported write in runtime helper")
		}
	}
	if c.enableCatchReturn && fn.node.Kind != shim.Constructor && !fn.generator && containsCatchReturn(body, false) {
		if guardHelper {
			return value{}, c.fail(c.at(body), "unsupported catch return in runtime helper")
		}
		return c.runCatchReturnRegion(body, stmts)
	}
	if fn.node.Kind != shim.Constructor && includesLoopReturn(stmts) {
		return c.runReturnRegion(body, stmts)
	}
	completion, e := c.sequence(stmts, nil)
	if e != nil {
		return value{}, e
	}
	if completion.kind == returned {
		return completion.v, nil
	}
	if completion.kind != normal {
		return value{}, c.fail(c.at(body), "unsupported abrupt function completion")
	}
	return c.apply(body, ir.Missing), nil
}
func (c *compiler) increment(x, operand *shim.Node, postfix bool) (value, error) {
	target := shim.Unwrap(operand)
	var current value
	var store func(value)
	switch target.Kind {
	case shim.Identifier:
		b, e := c.writableCell(target)
		if e != nil {
			return value{}, e
		}
		if b.slot != nil && !b.moduleLet {
			return value{}, c.fail(c.at(target), "unsupported increment of a dynamic binding")
		}
		current = c.readCell(target, b)
		store = func(v value) { c.setCell(target, b, v) }
	case shim.Property:
		if target.QuestionDotToken() != nil || target.Name().Kind != shim.Identifier {
			return value{}, c.fail(c.at(target), "unsupported increment target")
		}
		o, e := c.expr(target.Expression())
		if e != nil {
			return value{}, e
		}
		key := target.Name().Text()
		if o.namespaceCells != nil {
			b := o.namespaceCells[key]
			if b == nil || !b.mutable {
				return value{}, c.fail(c.at(target), "expected mutable namespace field")
			}
			current = b.current
			store = func(v value) { c.setCell(target, b, v) }
			break
		}
		field, ok := o.fields[key]
		if o.namespace || !ok || field.getter {
			return value{}, c.fail(c.at(target), "expected writable field")
		}
		current, e = c.member(target, o)
		if e != nil {
			return value{}, e
		}
		store = func(v value) { o.fields[key] = v; c.apply(target, ir.Write, o, c.textValue(target, key), v) }
	default:
		return value{}, c.fail(c.at(target), "unsupported increment target")
	}
	if current.fields != nil || current.fn != nil || current.nodeHost != noNodeHost {
		return value{}, c.fail(c.at(target), "expected primitive")
	}
	before := c.apply(x, ir.ToNumber, current)
	one := c.apply(x, ir.ToNumber, c.textValue(x, "1"))
	after := c.apply(x, ir.Add, before, one)
	store(after)
	if postfix {
		return before, nil
	}
	return after, nil
}
func (c *compiler) global(name string) bool {
	for s := c.scope; s != nil; s = s.parent {
		if _, ok := s.names[name]; ok {
			return false
		}
	}
	return true
}

// TypeScript's leading this parameter describes the receiver only.
func parameters(fn *shim.Node) []*shim.Node {
	p := fn.Parameters()
	if len(p) > 0 && shim.Named(p[0].Name(), "this") {
		return p[1:]
	}
	return p
}
