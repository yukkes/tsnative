package front

import "github.com/microsoft/typescript-go/tsnative"

// Only inline expression-bodied arrow predicates whose effects can be
// emitted without changing compile-time state. Regular-expression tests
// may change lastIndex at runtime, never while inspecting the predicate.
func (c *compiler) isRuntimePredicate(call *shim.Node) bool {
	if !directCall(call) {
		return false
	}
	name := shim.Unwrap(call.Expression())
	if name.Kind != shim.Identifier {
		return false
	}
	b := c.lookup(name.Text())
	if b == nil || b.slot != nil {
		return false
	}
	f := b.current.fn
	if f == nil || f.node.Kind != shim.Arrow || f.generator || f.bound != nil ||
		f.home != nil || len(f.prefix) != 0 || f.node.Body().Kind == shim.Block {
		return false
	}
	params := map[string]bool{}
	for _, p := range f.node.Parameters() {
		name := p.Name()
		if name.Kind != shim.Identifier || p.Initializer() != nil || p.AsParameterDeclaration().DotDotDotToken != nil {
			return false
		}
		params[name.Text()] = true
	}
	body := shim.Unwrap(f.node.Body())
	if !directCall(body) || len(body.Arguments()) != 1 {
		return false
	}
	method := shim.Unwrap(body.Expression())
	if method.Kind != shim.Property || !shim.Named(method.Name(), "test") || method.QuestionDotToken() != nil {
		return false
	}
	receiver := shim.Unwrap(method.Expression())
	if receiver.Kind != shim.Identifier || params[receiver.Text()] {
		return false
	}
	regexp := f.env.lookup(receiver.Text())
	if regexp == nil || regexp.mutable || regexp.slot != nil || !regexp.current.regexp {
		return false
	}
	arg := shim.Unwrap(body.Arguments()[0])
	return arg.Kind == shim.String || arg.Kind == shim.Identifier && params[arg.Text()]
}
