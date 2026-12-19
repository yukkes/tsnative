package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func namespaceValue(obj value) value {
	obj.fields = map[string]value{}
	obj.namespaceCells = map[string]*cell{}
	obj.identity = new(int)
	return obj
}

func (c *compiler) setCell(n *shim.Node, b *cell, v value) {
	b.current = v
	if b.moduleLet {
		c.p = append(c.p, ir.Store{Span: c.span(c.at(n)), Slot: *b.slot, Value: v.id})
	}
	if b.owner != nil {
		obj := *b.owner
		obj.fields[b.key] = v
		c.apply(n, ir.Write, obj, c.textValue(n, b.key), v)
	}
}

func (c *compiler) runtimeNamespace(n *shim.Node) error {
	name, nodes := shim.NamespaceBlock(n)
	if name == nil {
		return c.fail(c.at(n), "unsupported namespace declaration")
	}
	var hasRuntime bool
	for _, stmt := range nodes {
		hasRuntime = hasRuntime || !shim.Ambient(stmt) && stmt.Kind != shim.Interface && stmt.Kind != shim.TypeAlias
	}
	if !hasRuntime {
		return c.fail(c.at(n), "unsupported erased namespace")
	}
	key := name.Text()
	b := c.names[key]
	if b == nil {
		b = &cell{current: namespaceValue(c.apply(n, ir.Plain))}
		c.names[key] = b
	}
	// A function followed by a namespace keeps the existing callable token.
	// Its declaration preallocates the shared member maps so earlier aliases
	// also observe the augmentation.
	obj := b.current
	if obj.namespaceCells == nil {
		return c.fail(c.at(n), "unsupported namespace merge")
	}
	outer, receiver, home := c.scope, c.receiver, c.home
	defer func() { c.scope, c.receiver, c.home = outer, receiver, home }()
	c.receiver, c.home = nil, nil
	if e := c.enterScope(nodes, outer, true, false); e != nil {
		return e
	}
	for _, stmt := range nodes {
		if shim.Ambient(stmt) {
			continue
		}
		if e := c.statement(stmt); e != nil {
			return e
		}
		if !shim.Exported(stmt) {
			continue
		}
		var member *shim.Node
		present := true
		switch stmt.Kind {
		case shim.Variable:
			var init *shim.Node
			member, init, _ = shim.Local(stmt, true)
			// The TS transform does not materialize an unused exported let
			// at declaration when there is no initializer.
			present = init != nil
		case shim.Namespace, shim.Function, shim.Class, shim.Enum:
			member = stmt.Name()
		default:
			continue // Erased type/interface export.
		}
		if member == nil || member.Text() == "__proto__" {
			return c.fail(c.at(stmt), "unsupported namespace member name")
		}
		k := member.Text()
		binding := c.names[k]
		if binding == nil {
			return c.fail(c.at(stmt), "uninitialized namespace export "+k)
		}
		if prior := obj.namespaceCells[k]; prior != nil {
			if prior == binding {
				continue
			}
			return c.fail(c.at(stmt), "duplicate namespace export "+k)
		}
		obj.namespaceCells[k] = binding
		if binding.mutable {
			binding.owner, binding.key = &obj, k
		}
		if present {
			c.setNamespaceField(stmt, obj, k, binding.current)
		}
	}
	return nil
}

func (c *compiler) setNamespaceField(n *shim.Node, obj value, key string, v value) {
	obj.fields[key] = v
	c.apply(n, ir.Write, obj, c.textValue(n, key), v)
}
