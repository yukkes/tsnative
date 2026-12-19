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

func (c *compiler) nodeRequire(call *shim.Node) (value, error) {
	args := call.Arguments()
	if len(args) != 1 || shim.Unwrap(args[0]).Kind != shim.String {
		return value{}, c.fail(c.at(call), "Node CJS require expects one built-in string literal")
	}
	switch shim.Unwrap(args[0]).Text() {
	case "perf_hooks", "node:perf_hooks":
		v := c.apply(call, ir.NodePerfModule)
		v.nodeHost, v.runtimeTag = nodePerfModule, "object"
		return v, nil
	default:
		return value{}, c.fail(c.at(args[0]), "unsupported Node CJS built-in specifier")
	}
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
