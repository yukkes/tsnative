package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) newMap(n *shim.Node) (value, error) {
	m := c.apply(n, ir.NewMap)
	m.isMap = true
	m.fields = map[string]value{}
	m.identity = new(int)
	if len(n.Arguments()) == 0 {
		return m, nil
	}
	entries := shim.Unwrap(n.Arguments()[0])
	if len(n.Arguments()) != 1 || entries.Kind != shim.Array {
		return value{}, c.fail(c.at(n), "expected map entry list")
	}
	for _, item := range entries.AsArrayLiteralExpression().Elements.Nodes {
		if item.Kind != shim.Array || len(item.AsArrayLiteralExpression().Elements.Nodes) != 2 {
			return value{}, c.fail(c.at(item), "expected map entry pair")
		}
		pair := item.AsArrayLiteralExpression().Elements.Nodes
		k, e := c.expr(pair[0])
		if e != nil {
			return value{}, e
		}
		v, e := c.expr(pair[1])
		if e != nil {
			return value{}, e
		}
		if !mapScalar(v) {
			return value{}, c.fail(c.at(item), "expected scalar map value")
		}
		c.apply(item, ir.MapSet, m, k, v)
	}
	return m, nil
}
func mapScalar(v value) bool {
	return v.fields == nil && v.fn == nil && v.class == nil && !v.keyAdapter && v.nodeHost == noNodeHost
}
func (c *compiler) mapCall(n *shim.Node, m value, key string) (value, error) {
	args, e := c.arguments(n)
	if e != nil {
		return value{}, e
	}
	if len(args) == 2 && key == "set" && mapScalar(args[1]) {
		m.id = c.apply(n, ir.MapSet, m, args[0], args[1]).id
		return m, nil
	}
	if len(args) == 1 {
		switch key {
		case "get":
			return c.apply(n, ir.MapGet, m, args[0]), nil
		case "has":
			return c.apply(n, ir.MapHas, m, args[0]), nil
		case "delete":
			return c.apply(n, ir.MapDelete, m, args[0]), nil
		}
	}
	return value{}, c.fail(c.at(n), "unsupported map operation "+key)
}
