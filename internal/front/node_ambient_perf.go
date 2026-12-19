package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) nodeAmbientPerformanceMember(n *shim.Node) bool {
	return c.nodeCJS && n.Kind == shim.Property && n.QuestionDotToken() == nil &&
		shim.Named(n.Name(), "performance") && shim.Named(stripAssertions(n.Expression()), "globalThis") &&
		c.global("globalThis")
}

// The explicit stock CJS profile ports only this own ambient read. Its
// runtime value is the actual existing local clock singleton, not a
// different object or a special answer to just a typeof inquiry.
func (c *compiler) nodeAmbientPerformance(n *shim.Node) value {
	module := c.apply(n, ir.NodePerfModule)
	return c.nodePerformance(n, module)
}
