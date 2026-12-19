package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Numeric enum members have a reverse entry. String members only bind names.
func (c *compiler) enumeration(n *shim.Node) error {
	obj := c.apply(n, ir.Plain)
	obj.fields = map[string]value{}
	obj.identity = new(int)
	obj.enum = true
	var prior value
	for i, item := range n.AsEnumDeclaration().Members.Nodes {
		if item.Name().Kind != shim.Identifier && item.Name().Kind != shim.String {
			return c.fail(c.at(item), "unsupported enum key")
		}
		name := item.Name().Text()
		if name == "__proto__" {
			return c.fail(c.at(item), "unsupported enum key")
		}
		v, e := c.enumValue(item, i, prior)
		if e != nil {
			return e
		}
		key := c.textValue(item, name)
		c.apply(item, ir.Write, obj, key, v)
		if !v.isString {
			c.apply(item, ir.Write, obj, v, key)
		}
		obj.fields[name] = v
		prior = v
	}
	c.names[n.Name().Text()] = &cell{current: obj}
	return nil
}

func (c *compiler) enumValue(item *shim.Node, index int, prior value) (value, error) {
	if init := item.AsEnumMember().Initializer; init != nil {
		x := shim.Unwrap(init)
		if x.Kind != shim.Numeric && x.Kind != shim.String && !(x.Kind == shim.Prefix && x.AsPrefixUnaryExpression().Operator == shim.Minus && x.AsPrefixUnaryExpression().Operand.Kind == shim.Numeric) {
			return value{}, c.fail(c.at(x), "unsupported enum initializer")
		}
		return c.expr(x)
	}
	if index == 0 {
		return c.apply(item, ir.ToNumber, c.textValue(item, "0")), nil
	}
	if prior.isString {
		return value{}, c.fail(c.at(item), "expected enum initializer")
	}
	one := c.apply(item, ir.ToNumber, c.textValue(item, "1"))
	return c.apply(item, ir.Add, prior, one), nil
}
