package front

import "github.com/microsoft/typescript-go/tsnative"

// Start with local declarations in a known function activation. Module and
// namespace export binding discovery, and runtime arm admission, are separate.
func (c *compiler) localConstObject(n *shim.Node) ([]*shim.Node, *shim.Node, bool) {
	if c.scope.namespace || c.scope.parent == nil || len(c.active) == 0 {
		return nil, nil, false
	}
	return shim.ConstObjectBindings(n)
}

func (c *compiler) bindConstObject(n *shim.Node, bindings []*shim.Node, init *shim.Node) error {
	inRegion := c.runtimeArmDepth != 0
	if inRegion && (c.catchDepth == 0 || c.runtimeArmDepth != c.catchDepth || !c.confinedPerfBinding(bindings, init)) {
		return c.fail(c.at(n), "unsupported dynamic const object binding")
	}
	object, err := c.expr(init)
	if err != nil {
		return err
	}
	if inRegion && object.nodeHost != nodePerfModule {
		return c.fail(c.at(init), "expected confined Node perf_hooks binding")
	}
	if object.nodeHost == nodePerfModule {
		if len(bindings) != 1 || !shim.Named(bindings[0].Name(), "performance") {
			return c.fail(c.at(n), "unsupported Node perf_hooks binding")
		}
		if _, reserved := c.names["performance"]; !reserved || c.names["performance"] != nil {
			return c.fail(c.at(bindings[0]), "duplicate or unreserved performance binding")
		}
		c.names["performance"] = &cell{current: c.nodePerformance(bindings[0], object)}
		return nil
	}
	if object.fields == nil || object.array || object.class != nil || object.proto != nil ||
		object.namespace || object.namespaceCells != nil || object.regexp || object.isMap || object.fn != nil {
		return c.fail(c.at(init), "expected known plain object in const binding")
	}
	if _, special := object.fields["__proto__"]; special {
		return c.fail(c.at(init), "unsupported prototype in const object binding")
	}
	for _, binding := range bindings {
		key := binding.Name().Text()
		if _, reserved := c.names[key]; !reserved || c.names[key] != nil {
			return c.fail(c.at(binding), "duplicate or unreserved const object binding "+key)
		}
		field, present := object.fields[key]
		if !present || field.getter || field.deletedOwnField || key == "__proto__" {
			return c.fail(c.at(binding), "unsupported const object binding member "+key)
		}
		if !object.plainConstData {
			return c.fail(c.at(binding), "unsupported const object provenance (accessor or spread)")
		}
		v, err := c.member(binding, object)
		if err != nil {
			return err
		}
		c.names[key] = &cell{current: v}
	}
	return nil
}
