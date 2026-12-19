package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

type nodeHostValue uint8

const (
	noNodeHost nodeHostValue = iota
	nodePerfModule
	nodePerfObject
	nodePerfNowFunction
)

func nodeRequireLiteral(call *shim.Node) (string, bool) {
	args := call.Arguments()
	if len(args) != 1 || shim.Unwrap(args[0]).Kind != shim.String {
		return "", false
	}
	return shim.Unwrap(args[0]).Text(), true
}

func perfHooksSpecifier(name string) bool {
	return name == "perf_hooks" || name == "node:perf_hooks"
}

func (c *compiler) nodeRequire(call *shim.Node) (value, error) {
	name, literal := nodeRequireLiteral(call)
	if !literal {
		return value{}, c.fail(c.at(call), "Node CJS require expects one built-in string literal")
	}
	if !perfHooksSpecifier(name) {
		return value{}, c.fail(c.at(call.Arguments()[0]), "unsupported Node CJS built-in specifier")
	}
	v := c.apply(call, ir.NodePerfModule)
	v.nodeHost, v.runtimeTag = nodePerfModule, "object"
	return v, nil
}

// The catch preflight and the actual binding use the same narrow
// literal specifier and lexical lookup as the CJS loader. In particular,
// preflight alone is not a proof, because its block scope is not entered.
func (c *compiler) confinedPerfBinding(bindings []*shim.Node, initializer *shim.Node) bool {
	if !c.nodeCJS || len(bindings) != 1 || !shim.Named(bindings[0].Name(), "performance") {
		return false
	}
	call := stripAssertions(initializer)
	if !directCall(call) || !shim.Named(stripAssertions(call.Expression()), "require") || !c.global("require") {
		return false
	}
	name, ok := nodeRequireLiteral(call)
	return ok && perfHooksSpecifier(name)
}

func (c *compiler) nodePerformance(n *shim.Node, module value) value {
	v := c.apply(n, ir.NodePerfObject, module)
	v.nodeHost, v.runtimeTag = nodePerfObject, "object"
	return v
}

func (c *compiler) nodePerfMember(n *shim.Node, o value) (value, error) {
	key := n.Name().Text()
	if n.QuestionDotToken() == nil {
		switch {
		case o.nodeHost == nodePerfModule && key == "performance":
			return c.nodePerformance(n, o), nil
		case o.nodeHost == nodePerfObject && key == "timeOrigin":
			return scalarValue(c.apply(n, ir.NodePerfOrigin, o).id, "number"), nil
		case o.nodeHost == nodePerfObject && key == "now":
			v := c.apply(n, ir.NodePerfNowFunction, o)
			v.nodeHost, v.runtimeTag = nodePerfNowFunction, "function"
			return v, nil
		}
	}
	return value{}, c.fail(c.at(n.Name()), "unsupported Node perf_hooks field "+key)
}

func (c *compiler) nodePerfCall(call, p *shim.Node, receiver value) (value, error) {
	if receiver.nodeHost == nodePerfObject && shim.Named(p.Name(), "now") &&
		p.QuestionDotToken() == nil && len(call.Arguments()) == 0 {
		return scalarValue(c.apply(call, ir.NodePerfNow, receiver).id, "number"), nil
	}
	return value{}, c.fail(c.at(p.Name()), "unsupported Node perf_hooks call "+p.Name().Text())
}

// An ordinary object may contain a supported host reference, but generic
// reflection/serialization is not a model of that host's own properties.
func containsNodeHost(v value) bool {
	seen := map[*int]bool{}
	var visit func(value) bool
	visit = func(o value) bool {
		if o.nodeHost != noNodeHost {
			return true
		}
		if o.identity != nil {
			if seen[o.identity] {
				return false
			}
			seen[o.identity] = true
		}
		for _, f := range o.fields {
			if visit(f) {
				return true
			}
		}
		return false
	}
	return visit(v)
}
