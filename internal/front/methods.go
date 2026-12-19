package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type class struct {
	src           *source
	env           *scope
	fields        []*shim.Node
	initializing  bool
	base          *class
	methods       map[string]value
	statics       map[string]value
	staticMethods map[string]value
	staticID      ir.ValueID
	constructor   *closure
}

func (c *compiler) classDeclaration(n *shim.Node) error {
	base, ok := shim.BaseClass(n)
	if !ok || n.Modifiers() != nil && !shim.Exported(n) {
		return c.fail(c.at(n), "unsupported class heritage or modifiers")
	}
	t := &class{src: c.source, env: c.scope, methods: map[string]value{}, statics: map[string]value{}, staticMethods: map[string]value{}}
	if base != nil {
		b := c.lookup(base.Text())
		if b == nil || b.current.class == nil {
			return c.fail(c.at(base), "unknown base class")
		}
		t.base = b.current.class
	}
	var staticFields []*shim.Node
	var overload *shim.Node
	for _, member := range n.AsClassDeclaration().Members.Nodes {
		if shim.DeclaredField(member) {
			continue
		}
		if member.Kind == shim.ClassField && member.Name().Kind == shim.Identifier {
			static, ok := shim.ClassFieldModifiers(member)
			if !ok || static && member.Name().Text() == "prototype" {
				return c.fail(c.at(member), "unsupported class field modifiers or name")
			}
			if static {
				staticFields = append(staticFields, member)
			} else {
				t.fields = append(t.fields, member)
			}
			continue
		}
		if member.Kind == shim.Constructor {
			if member.Body() == nil {
				overload = member
				continue
			}
			if t.base != nil {
				return c.fail(c.at(member), "unsupported derived constructor")
			}
			if t.constructor != nil {
				return c.fail(c.at(member), "duplicate constructor implementation")
			}
			for _, param := range member.Parameters() {
				if param.Modifiers() != nil {
					return c.fail(c.at(param), "unsupported constructor parameter property")
				}
			}
			v, e := c.function(member)
			if e != nil {
				return e
			}
			v.fn.home = t
			t.constructor = v.fn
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
		key := member.Name().Text()
		if shim.StaticMethod(member) {
			if key == "prototype" {
				return c.fail(c.at(member), "unsupported static method name")
			}
			v.fn.staticHome = true
			t.staticMethods[key] = v
		} else {
			t.methods[key] = v
		}
	}
	if overload != nil && t.constructor == nil {
		return c.fail(c.at(overload), "constructor overload has no implementation")
	}
	v := c.apply(n, ir.FunctionToken)
	v.class = t
	t.staticID = v.id
	// Bind the class before running its static initializers. The FunctionToken
	// keeps the class identity separate from every constructed instance.
	c.names[n.Name().Text()] = &cell{current: v}
	oldReceiver, oldHome, oldStatic := c.receiver, c.home, c.staticSuper
	defer func() { c.receiver, c.home, c.staticSuper = oldReceiver, oldHome, oldStatic }()
	c.receiver, c.home, c.staticSuper = &v, t, true
	for _, field := range staticFields {
		key := field.Name().Text()
		var fieldValue value
		if init := field.AsPropertyDeclaration().Initializer; init == nil {
			fieldValue = c.apply(field, ir.Missing)
		} else {
			var e error
			fieldValue, e = c.staticFieldExpression(n, init)
			if e != nil {
				return e
			}
		}
		c.apply(field, ir.Write, v, c.textValue(field, key), fieldValue)
		t.statics[key] = fieldValue
	}
	return nil
}

func (c *compiler) construct(n *shim.Node, t *class) (value, error) {
	// A derived constructor must insert super's initialization before its
	// own fields. Until that path is modeled, reject it instead of silently
	// evaluating the base fields without calling the base constructor.
	for base := t.base; base != nil; base = base.base {
		if base.constructor != nil {
			return value{}, c.fail(c.at(n), "unsupported inherited constructor")
		}
	}
	if t.constructor == nil && len(n.Arguments()) != 0 {
		return value{}, c.fail(c.at(n), "unsupported arguments to an implicit constructor")
	}
	args, e := c.arguments(n)
	if e != nil {
		return value{}, e
	}
	obj := c.apply(n, ir.Plain)
	obj.fields = map[string]value{}
	obj.identity = new(int)
	obj.proto = t
	if e := c.initialize(t, obj); e != nil {
		return value{}, e
	}
	if t.constructor != nil {
		r, e := c.invokeWith(n, t.constructor, &obj, args)
		if e != nil {
			return value{}, e
		}
		if !r.undefined {
			return value{}, c.fail(c.at(n), "unsupported constructor return")
		}
	}
	return obj, nil
}

func (c *compiler) member(n *shim.Node, o value) (value, error) {
	if o.nodeHost != noNodeHost {
		return c.nodePerfMember(n, o)
	}
	key := n.Name().Text()
	if binding := o.namespaceCells[key]; binding != nil {
		field := binding.current
		field.id = c.apply(n, ir.Read, o, c.textValue(n, key)).id
		return field, nil
	}
	if o.class != nil {
		return c.staticMember(n, o.class)
	}
	if field, ok := o.fields[key]; ok {
		if field.getter {
			return c.invokeWith(n, field.fn, &o, nil)
		}
		v := c.apply(n, ir.Read, o, c.textValue(n, key))
		field.id = v.id
		field.deletedOwnField = false // only the object's field table carries absence
		return field, nil
	}
	for t := o.proto; t != nil; t = t.base {
		if f, ok := t.methods[key]; ok {
			return f, nil
		}
	}
	return value{}, c.fail(c.at(n.Name()), "unknown field "+key)
}

// Resolve inherited fields at their owning constructor, and methods at
// their declaration. The caller independently retains the actual receiver.
func (c *compiler) staticMember(n *shim.Node, t *class) (value, error) {
	key := n.Name().Text()
	for ; t != nil; t = t.base {
		if field, ok := t.statics[key]; ok {
			field.id = c.apply(n, ir.Read, value{id: t.staticID}, c.textValue(n, key)).id
			return field, nil
		}
		if method, ok := t.staticMethods[key]; ok {
			return method, nil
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
		if c.staticSuper {
			f, err = c.staticMember(p, c.home.base)
		} else {
			f, err = c.member(p, value{proto: c.home.base})
		}
	} else {
		o, err = c.expr(target)
		if err != nil {
			return value{}, err
		}
		if o.nodeHost != noNodeHost {
			return c.nodePerfCall(call, p, o)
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
	old, home, static := c.receiver, c.home, c.staticSuper
	defer func() { c.receiver, c.home, c.staticSuper = old, home, static }()
	if fn.bound != nil {
		receiver = fn.bound
	}
	if fn.node.Kind == shim.Arrow {
		receiver = fn.lexical
	}
	c.receiver, c.home, c.staticSuper = receiver, fn.home, fn.staticHome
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
	src, env, receiver, home, static := c.source, c.scope, c.receiver, c.home, c.staticSuper
	defer func() {
		t.initializing = false
		c.source, c.scope, c.receiver, c.home, c.staticSuper = src, env, receiver, home, static
	}()
	if err := c.initialize(t.base, obj); err != nil {
		return err
	}
	c.source, c.scope, c.receiver, c.home, c.staticSuper = t.src, t.env, &obj, t, false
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
