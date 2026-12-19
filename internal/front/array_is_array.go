package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) arrayIsArray(n *shim.Node) (value, error) {
	// Extra arguments are ignored by the builtin, not by the caller:
	// retain their effects and evaluation order even when folding.
	args, e := c.arguments(n)
	if e != nil {
		return value{}, e
	}
	if len(args) == 0 {
		return c.boolean(n, false), nil
	}
	v := args[0]
	switch c.valueOp(v).Code {
	case ir.List, ir.Keys:
		return c.boolean(n, true), nil
	case ir.NullValue, ir.Plain, ir.NewMap, ir.NewRegexp:
		return c.boolean(n, false), nil
	}
	switch c.knownType(v) {
	case "undefined", "string", "number", "boolean", "function":
		return c.boolean(n, false), nil
	}
	return c.apply(n, ir.IsArray, v), nil
}
