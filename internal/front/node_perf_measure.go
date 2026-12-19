package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

// Keep the Node timing milestones separate from the portable user timeline.
// The runtime validates the same set when users try to create or clear marks.
// A dynamically chosen endpoint is not known to avoid these reserved names.
func (c *compiler) nodePerfUserEndpoint(arg *shim.Node, v value) error {
	if v.undefined {
		return nil
	}
	op := c.valueOp(v)
	if !v.isString || op.Code != ir.Text {
		return c.fail(c.at(arg), "Node performance.measure expects a proven user mark name or undefined")
	}
	switch op.Literal {
	case "nodeStart", "v8Start", "environment", "loopStart", "loopExit", "bootstrapComplete":
		return c.fail(c.at(arg), "unsupported Node process timing endpoint "+op.Literal)
	}
	return nil
}

func (c *compiler) nodePerfMeasureCall(call, p *shim.Node, receiver value) (value, error) {
	args := call.Arguments()
	if len(args) < 1 || len(args) > 3 {
		return value{}, c.fail(c.at(p.Name()), "Node performance.measure expects a string name and up to two user mark endpoints")
	}
	var values [3]value
	for i, arg := range args {
		v, err := c.expr(arg)
		if err != nil {
			return value{}, err
		}
		if i == 0 && !v.isString {
			return value{}, c.fail(c.at(arg), "Node performance.measure expects a proven string measure name")
		}
		if i > 0 {
			if err := c.nodePerfUserEndpoint(arg, v); err != nil {
				return value{}, err
			}
		}
		values[i] = v
	}
	for i := len(args); i < len(values); i++ {
		values[i] = c.apply(call, ir.Missing)
	}
	entry := c.apply(call, ir.NodePerfMeasure, receiver, values[0], values[1], values[2])
	entry.nodeHost, entry.runtimeTag = nodePerfMeasureEntry, "object"
	return entry, nil
}
