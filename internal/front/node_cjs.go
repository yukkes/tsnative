package front

import (
	"path/filepath"
	"strings"

	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func explicitESModule(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mjs", ".mts":
		return true
	default:
		return false
	}
}

func (c *compiler) nodeProcessProperty(n *shim.Node, name string) bool {
	if !c.nodeCJS {
		return false
	}
	n = stripAssertions(n)
	return n.Kind == shim.Property && n.QuestionDotToken() == nil &&
		shim.Named(n.Name(), name) && shim.Named(stripAssertions(n.Expression()), "process") && c.global("process")
}

// This recognizes only real capabilities of the selected CJS port. It
// does not turn unknown names into undefined or bypass a lexical/TDZ binding.
func (c *compiler) nodeTypeOf(n *shim.Node) (string, bool, error) {
	if !c.nodeCJS {
		return "", false, nil
	}
	x := stripAssertions(n)
	if c.nodeProcessProperty(x, "nextTick") {
		return "function", true, nil
	}
	if c.nodeProcessProperty(x, "browser") {
		return "undefined", true, nil
	}
	if x.Kind != shim.Identifier || !c.global(x.Text()) {
		return "", false, nil
	}
	switch x.Text() {
	case "process":
		return "object", true, nil
	case "require":
		return "", true, c.fail(c.at(x), "unsupported Node CJS host binding require")
	}
	return "", false, nil
}

func (c *compiler) scheduleNextTick(call *shim.Node) (value, error) {
	if c.esmJobs {
		return value{}, c.fail(c.at(call), "process.nextTick scheduling requires a synchronous CJS entry")
	}
	if c.runtimeArmDepth != 0 || c.loopDepth != 0 || c.tryDepth != 0 {
		return value{}, c.fail(c.at(call), "unsupported dynamic process.nextTick scheduling")
	}
	args, err := c.arguments(call)
	if err != nil {
		return value{}, err
	}
	if len(args) == 0 || args[0].fn == nil || args[0].fn.generator {
		return value{}, c.fail(c.at(call), "unsupported process.nextTick callback")
	}
	c.ticks = append(c.ticks, job{args[0].fn, args[1:]})
	return c.apply(call, ir.Missing), nil
}
