package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
	"strings"
)

// Compile retains the smaller string-only representation when every
// operation qualifies. Otherwise lower the whole tree using tagged values.
func Compile(path, text string) (ir.Program, error) {
	s := source{path: path, text: text}
	nodes, e := s.parse()
	if e != nil {
		return nil, e
	}
	if p, err := s.stringsOnly(nodes); err == nil {
		return p, nil
	}
	c := compiler{source: &s, bindings: map[string]value{}, locals: map[string]bool{}}
	for _, n := range nodes {
		for _, name := range []string{"console", "String", "Object", "Number", "undefined"} {
			if shim.Shadows(n, name) {
				c.locals[name] = true
			}
		}
	}
	for _, n := range nodes {
		if e := c.statement(n); e != nil {
			return nil, e
		}
	}
	return c.p, nil
}

type value struct {
	id              ir.ValueID
	fields          map[string]value
	array, isString bool
}
type compiler struct {
	*source
	bindings map[string]value
	locals   map[string]bool
	p        ir.Program
}

func (c *compiler) at(n *shim.Node) int { return shim.Start(c.text, n) }
func (c *compiler) apply(n *shim.Node, op ir.Builtin, args ...value) value {
	id := ir.ValueID(len(c.p))
	ins := ir.Apply{Span: c.span(c.at(n)), Code: op, ID: id}
	for _, a := range args {
		ins.Args = append(ins.Args, a.id)
	}
	c.p = append(c.p, ins)
	return value{id: id}
}
func (c *compiler) textValue(n *shim.Node, s string) value {
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Apply{Span: c.span(c.at(n)), Code: ir.Text, ID: id, Literal: s})
	return value{id: id, isString: true}
}
func (c *compiler) statement(n *shim.Node) error {
	switch n.Kind {
	case shim.Interface:
		return nil
	case shim.Variable:
		name, init := shim.Const(n)
		if name == nil {
			return c.fail(c.at(n), "unsupported declaration")
		}
		if _, ok := c.bindings[name.Text()]; ok {
			return c.fail(c.at(name), "duplicate binding "+name.Text())
		}
		v, e := c.expr(init)
		if e != nil {
			return e
		}
		c.bindings[name.Text()] = v
		return nil
	case shim.Statement:
		x := shim.Unwrap(n.Expression())
		if directCall(x) && method(x, "console", "log") {
			if c.locals["console"] {
				return c.fail(c.at(x), "uninitialized local console")
			}
			out := ir.Output{Span: c.span(c.at(n))}
			for _, arg := range x.Arguments() {
				v, e := c.expr(arg)
				if e != nil {
					return e
				}
				if v.fields != nil {
					return c.fail(c.at(arg), "unsupported object display")
				}
				out.Args = append(out.Args, v.id)
			}
			c.p = append(c.p, out)
			return nil
		}
		if x.Kind == shim.Delete || directCall(x) || x.Kind == shim.Assignment && x.AsBinaryExpression().OperatorToken.Kind == shim.Equals {
			_, e := c.expr(x)
			return e
		}
		return c.fail(c.at(x), "unsupported expression statement")
	default:
		word := strings.Fields(c.text[c.at(n):n.End()])[0]
		return c.fail(c.at(n), "unsupported statement: "+strings.TrimSuffix(word, ";"))
	}
}
func directCall(x *shim.Node) bool {
	return x.Kind == shim.Call && x.QuestionDotToken() == nil && len(x.TypeArguments()) == 0
}
func method(call *shim.Node, receiver, name string) bool {
	p := shim.Unwrap(call.Expression())
	return p.Kind == shim.Property && p.QuestionDotToken() == nil && shim.Named(p.Name(), name) && shim.Named(shim.Unwrap(p.Expression()), receiver)
}
func (c *compiler) expr(n *shim.Node) (value, error) {
	x := shim.Unwrap(n)
	switch x.Kind {
	case shim.String:
		return c.textValue(x, x.Text()), nil
	case shim.Numeric:
		return c.apply(x, ir.ToNumber, c.textValue(x, x.Text())), nil
	case shim.True:
		return c.apply(x, ir.TrueValue), nil
	case shim.False:
		return c.apply(x, ir.FalseValue), nil
	case shim.Null:
		return c.apply(x, ir.NullValue), nil
	case shim.Identifier:
		if x.Text() == "undefined" && !c.locals["undefined"] {
			return c.apply(x, ir.Missing), nil
		}
		if v, ok := c.bindings[x.Text()]; ok {
			return v, nil
		}
		return value{}, c.fail(c.at(x), "unknown name "+x.Text())
	case shim.Prefix:
		u := x.AsPrefixUnaryExpression()
		if u.Operator == shim.Minus {
			v, e := c.expr(u.Operand)
			if e != nil {
				return value{}, e
			}
			if v.fields == nil {
				return c.apply(x, ir.Negate, v), nil
			}
		}
	case shim.Array:
		return c.arrayLiteral(x)
	case shim.Index:
		if x.QuestionDotToken() != nil {
			break
		}
		o, e := c.expr(x.Expression())
		if e != nil {
			return value{}, e
		}
		if !o.array {
			break
		}
		key, e := c.expr(x.AsElementAccessExpression().ArgumentExpression)
		if e != nil {
			return value{}, e
		}
		if key.fields != nil {
			break
		}
		return c.apply(x, ir.Read, o, key), nil
	case shim.Delete:
		target := shim.Unwrap(x.Expression())
		if target.Kind != shim.Property || target.QuestionDotToken() != nil || target.Name().Kind != shim.Identifier {
			break
		}
		o, e := c.expr(target.Expression())
		if e != nil {
			return value{}, e
		}
		if o.fields == nil || o.array {
			break
		}
		key := target.Name().Text()
		if _, known := o.fields[key]; !known {
			break
		}
		o.fields[key] = value{}
		return c.apply(x, ir.Delete, o, c.textValue(target, key)), nil
	case shim.Object:
		o := c.apply(x, ir.Plain)
		o.fields = map[string]value{}
		for _, prop := range x.AsObjectLiteralExpression().Properties.Nodes {
			if prop.Kind != shim.FieldAssignment || prop.Name().Kind != shim.Identifier || prop.Name().Text() == "__proto__" {
				return value{}, c.fail(c.at(prop), "unsupported property")
			}
			key := prop.Name().Text()
			v, e := c.expr(prop.AsPropertyAssignment().Initializer)
			if e != nil {
				return value{}, e
			}
			c.apply(prop, ir.Write, o, c.textValue(prop, key), v)
			o.fields[key] = v
		}
		return o, nil
	case shim.Property:
		if x.QuestionDotToken() != nil || x.Name().Kind != shim.Identifier {
			break
		}
		o, e := c.expr(x.Expression())
		if e != nil {
			return value{}, e
		}
		key := x.Name().Text()
		if key == "length" && (o.array || o.isString) {
			return c.apply(x, ir.Length, o), nil
		}
		field, ok := o.fields[key]
		if !ok {
			return value{}, c.fail(c.at(x.Name()), "unknown field "+key)
		}
		v := c.apply(x, ir.Read, o, c.textValue(x, key))
		v.fields, v.array, v.isString = field.fields, field.array, field.isString
		return v, nil
	case shim.Assignment:
		b := x.AsBinaryExpression()
		op := b.OperatorToken.Kind
		if op == shim.Equals {
			left := shim.Unwrap(b.Left)
			if left.Kind != shim.Property || left.QuestionDotToken() != nil || left.Name().Kind != shim.Identifier {
				break
			}
			o, e := c.expr(left.Expression())
			if e != nil {
				return value{}, e
			}
			key := left.Name().Text()
			if o.array || o.fields == nil || key == "__proto__" {
				break
			}
			v, e := c.expr(b.Right)
			if e != nil {
				return value{}, e
			}
			o.fields[key] = v
			c.apply(x, ir.Write, o, c.textValue(left, key), v)
			return v, nil
		}
		a, e := c.expr(b.Left)
		if e != nil {
			return value{}, e
		}
		z, e := c.expr(b.Right)
		if e != nil {
			return value{}, e
		}
		if op == shim.In && z.array && a.fields == nil {
			return c.apply(x, ir.HasOwn, z, a), nil
		}
		if op == shim.StrictEqual {
			return c.apply(x, ir.Equal, a, z), nil
		}
		if op == shim.Plus && a.fields == nil && z.fields == nil {
			return c.apply(x, ir.Add, a, z), nil
		}
	case shim.Call:
		if !directCall(x) {
			break
		}
		args := x.Arguments()
		callee := shim.Unwrap(x.Expression())
		if len(args) == 1 && callee.Kind == shim.Property && callee.QuestionDotToken() == nil && (shim.Named(callee.Name(), "push") || shim.Named(callee.Name(), "charCodeAt")) {
			o, e := c.expr(callee.Expression())
			if e != nil {
				return value{}, e
			}
			arg, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if o.array && shim.Named(callee.Name(), "push") && arg.fields == nil {
				return c.apply(x, ir.Push, o, arg), nil
			}
			if o.isString && shim.Named(callee.Name(), "charCodeAt") && arg.fields == nil {
				return c.apply(x, ir.CharCode, o, arg), nil
			}
			break
		}
		switch {
		case len(args) == 2 && !c.locals["Object"] && method(x, "Object", "hasOwn"):
			o, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			k, e := c.expr(args[1])
			if e != nil {
				return value{}, e
			}
			if o.fields != nil && k.fields == nil {
				return c.apply(x, ir.HasOwn, o, k), nil
			}
		case len(args) == 1 && !c.locals["Number"] && shim.Named(x.Expression(), "Number"):
			v, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			if v.fields == nil {
				return c.apply(x, ir.ToNumber, v), nil
			}
		case len(args) == 1 && !c.locals["Number"] && method(x, "Number", "isNaN"):
			v, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			return c.apply(x, ir.IsNaN, v), nil
		case len(args) == 2 && !c.locals["Object"] && method(x, "Object", "is"):
			a, e := c.expr(args[0])
			if e != nil {
				return value{}, e
			}
			b, e := c.expr(args[1])
			if e != nil {
				return value{}, e
			}
			return c.apply(x, ir.SameValue, a, b), nil
		}
	}
	return value{}, c.fail(c.at(x), "unsupported expression")
}

func (c *compiler) arrayLiteral(x *shim.Node) (value, error) {
	a := c.apply(x, ir.List)
	a.array = true
	a.fields = map[string]value{}
	for _, item := range x.AsArrayLiteralExpression().Elements.Nodes {
		switch item.Kind {
		case shim.Hole:
			c.apply(item, ir.Hole, a)
		case shim.Spread:
			v, e := c.expr(item.Expression())
			if e != nil {
				return value{}, e
			}
			if !v.isString {
				return value{}, c.fail(c.at(item), "unsupported array spread")
			}
			c.apply(item, ir.SpreadString, a, v)
		default:
			v, e := c.expr(item)
			if e != nil {
				return value{}, e
			}
			if v.fields != nil {
				return value{}, c.fail(c.at(item), "unsupported nested array element")
			}
			c.apply(item, ir.Push, a, v)
		}
	}
	return a, nil
}
