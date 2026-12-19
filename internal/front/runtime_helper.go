package front

import "github.com/microsoft/typescript-go/tsnative"

// Admit a direct, immutable lexical call target. Re-check the body
// after its actual argument values have been bound, in its own scope.
func (c *compiler) runtimeHelper(call *shim.Node) *closure {
	if !directCall(call) {
		return nil
	}
	callee := shim.Unwrap(call.Expression())
	if callee.Kind != shim.Identifier {
		return nil
	}
	b := c.lookup(callee.Text())
	if b == nil || b.mutable || b.slot != nil || !eligibleRuntimeHelper(b.current.fn) {
		return nil
	}
	return b.current.fn
}

func eligibleRuntimeHelper(fn *closure) bool {
	if fn == nil || fn.node == nil || fn.node.Body() == nil || fn.node.Body().Kind != shim.Block ||
		fn.generator || fn.bound != nil || fn.home != nil || len(fn.prefix) != 0 {
		return false
	}
	// Default initializers can run arbitrary code; do not evaluate them
	// before the runtime activation's effect check.
	for _, p := range fn.node.Parameters() {
		if p.Name().Kind != shim.Identifier || p.Initializer() != nil ||
			p.AsParameterDeclaration().DotDotDotToken != nil {
			return false
		}
	}
	return true
}
