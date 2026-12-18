package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type class struct {
	src          *source
	env          *scope
	fields       []*shim.Node
	initializing bool
	base         *class
	methods      map[string]value
}

func (c *compiler) classDeclaration(n *shim.Node) error {
	base, ok := shim.BaseClass(n)
	if !ok || n.Modifiers() != nil && !shim.Exported(n) {
		return c.fail(c.at(n), "unsupported class heritage or modifiers")
	}
	t := &class{src: c.source, env: c.scope, methods: map[string]value{}}
	if base != nil {
		b := c.lookup(base.Text())
		if b == nil || b.current.class == nil {
			return c.fail(c.at(base), "unknown base class")
		}
		t.base = b.current.class
	}
	for _, member := range n.AsClassDeclaration().Members.Nodes {
		if member.Kind == shim.ClassField && member.Modifiers() == nil && member.Name().Kind == shim.Identifier {
			t.fields = append(t.fields, member)
			continue
		}
		if member.Kind != shim.Method || member.Name().Kind != shim.Identifier {
			return c.fail(c.at(member), "unsupported class member")
		}
		v, e := c.function(member)
		if e != nil {
			return e
		}
		v.fn.home = t
		t.methods[member.Name().Text()] = v
	}
	v := c.apply(n, ir.FunctionToken)
	v.class = t
	c.names[n.Name().Text()] = &cell{current: v}
	return nil
}

func (c *compiler) member(n *shim.Node, o value) (value, error) {
	key := n.Name().Text()
	if field, ok := o.fields[key]; ok {
		if field.getter {
			return c.invokeWith(n, field.fn, &o, nil)
		}
		v := c.apply(n, ir.Read, o, c.textValue(n, key))
		field.id = v.id
		return field, nil
	}
	for t := o.proto; t != nil; t = t.base {
		if f, ok := t.methods[key]; ok {
			return f, nil
		}
	}
	return value{}, c.fail(c.at(n.Name()), "unknown field "+key)
}

// Select the callable and receiver before evaluating any argument.
func (c *compiler) methodCall(call, p *shim.Node) (value, error) {
	target := shim.Unwrap(p.Expression())
	var o, f value
	var err error
	if target.Kind == shim.Super {
		if c.receiver == nil || c.home == nil || c.home.base == nil {
			return value{}, c.fail(c.at(target), "invalid super call")
		}
		o = *c.receiver
		f, err = c.member(p, value{proto: c.home.base})
	} else {
		o, err = c.expr(target)
		if err != nil {
			return value{}, err
		}
		if o.array && shim.Named(p.Name(), "at") && len(call.Arguments()) <= 1 {
			offset := c.apply(call, ir.Missing)
			if len(call.Arguments()) == 1 {
				offset, err = c.expr(call.Arguments()[0])
				if err != nil {
					return value{}, err
				}
				if !mapScalar(offset) {
					return value{}, c.fail(c.at(call), "expected scalar offset")
				}
			}
			return c.apply(call, ir.ArrayAt, o, offset), nil
		}
		if o.regexp && shim.Named(p.Name(), "test") && len(call.Arguments()) == 1 {
			arg, e := c.expr(call.Arguments()[0])
			if e != nil {
				return value{}, e
			}
			if !mapScalar(arg) {
				return value{}, c.fail(c.at(call), "expected scalar regexp input")
			}
			return c.apply(call, ir.RegexpTest, o, arg), nil
		}
		if o.isMap {
			return c.mapCall(call, o, p.Name().Text())
		}
		if p.QuestionDotToken() != nil {
			return value{}, c.fail(c.at(p), "unsupported optional method")
		}
		if o.fn != nil && (shim.Named(p.Name(), "call") || shim.Named(p.Name(), "bind")) {
			if len(call.Arguments()) == 0 {
				return value{}, c.fail(c.at(call), "expected explicit receiver")
			}
			args, e := c.arguments(call)
			if e != nil {
				return value{}, e
			}
			receiver := &args[0]
			if o.fn.bound != nil {
				receiver = o.fn.bound
			}
			if shim.Named(p.Name(), "bind") {
				bound := *o.fn
				bound.bound = receiver
				bound.prefix = append(append([]value{}, bound.prefix...), args[1:]...)
				v := c.apply(call, ir.FunctionToken)
				v.fn = &bound
				return v, nil
			}
			return c.invokeWith(call, o.fn, receiver, args[1:])
		}
		f, err = c.member(p, o)
	}
	if err != nil {
		return value{}, err
	}
	if f.fn == nil {
		return value{}, c.fail(c.at(p), "unsupported method")
	}
	args, e := c.arguments(call)
	if e != nil {
		return value{}, e
	}
	return c.invokeWith(call, f.fn, &o, args)
}
func (c *compiler) invokeWith(call *shim.Node, fn *closure, receiver *value, args []value) (value, error) {
	old, home := c.receiver, c.home
	defer func() { c.receiver, c.home = old, home }()
	if fn.bound != nil {
		receiver = fn.bound
	}
	if fn.node.Kind == shim.Arrow {
		receiver = fn.lexical
	}
	c.receiver, c.home = receiver, fn.home
	if len(fn.prefix) > 0 {
		args = append(append([]value{}, fn.prefix...), args...)
	}
	if fn.intrinsic != "" {
		if receiver == nil || receiver.fields == nil || (fn.intrinsic == ir.ArrayAt && !receiver.array) {
			return value{}, c.fail(c.at(call), "unsupported intrinsic receiver")
		}
		var key value
		if len(args) == 0 {
			key = c.apply(call, ir.Missing)
		} else {
			key = args[0]
		}
		if !mapScalar(key) {
			return value{}, c.fail(c.at(call), "expected scalar argument")
		}
		return c.apply(call, fn.intrinsic, *receiver, key), nil
	}
	return c.activate(call, fn, args)
}

// Field initializers run once per instance in the class's defining scope.
func (c *compiler) initialize(t *class, obj value) error {
	if t == nil {
		return nil
	}
	if t.initializing {
		return c.fail(0, "unsupported recursive initializer")
	}
	t.initializing = true
	src, env, receiver := c.source, c.scope, c.receiver
	defer func() { t.initializing = false; c.source, c.scope, c.receiver = src, env, receiver }()
	if err := c.initialize(t.base, obj); err != nil {
		return err
	}
	c.source, c.scope, c.receiver = t.src, t.env, &obj
	for _, field := range t.fields {
		key := field.Name().Text()
		var v value
		if init := field.AsPropertyDeclaration().Initializer; init != nil {
			var err error
			v, err = c.expr(init)
			if err != nil {
				return err
			}
		} else {
			v = c.apply(field, ir.Missing)
		}
		obj.fields[key] = v
		c.apply(field, ir.Write, obj, c.textValue(field, key), v)
	}
	return nil
}

// Cache each supported prototype method once per program so aliases
// preserve function identity across modules and explicit receivers.
func (c *compiler) prototypeFunction(x *shim.Node) (value, bool) {
	p := shim.Unwrap(x.Expression())
	for p.Kind == shim.Assertion {
		p = shim.Unwrap(p.Expression())
	}
	if p.Kind != shim.Property || !shim.Named(p.Name(), "prototype") {
		return value{}, false
	}
	target := shim.Unwrap(p.Expression())
	if target.Kind != shim.Identifier || !c.global(target.Text()) {
		return value{}, false
	}
	var op ir.Builtin
	switch {
	case shim.Named(target, "Array") && shim.Named(x.Name(), "at"):
		op = ir.ArrayAt
	case shim.Named(target, "Object") && shim.Named(x.Name(), "hasOwnProperty"):
		op = ir.HasOwn
	default:
		return value{}, false
	}
	if v, ok := c.intrinsics[op]; ok {
		return v, true
	}
	if c.intrinsics == nil {
		c.intrinsics = map[ir.Builtin]value{}
	}
	v := c.apply(x, ir.FunctionToken)
	v.fn = &closure{node: x, intrinsic: op}
	c.intrinsics[op] = v
	return v, true
}
