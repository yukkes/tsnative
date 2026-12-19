package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) scalarSlotTag(b *cell) string {
	if b.slot != nil {
		return b.slotTag
	}
	switch tag := c.knownType(b.current); tag {
	case "number", "string", "boolean":
		return tag
	}
	return ""
}

func (c *compiler) promoteSlot(n *shim.Node, b *cell) {
	if b.slot != nil {
		return
	}
	id := ir.ValueID(len(c.p))
	b.slotTag = c.scalarSlotTag(b)
	b.slot = &id
	c.p = append(c.p, ir.Slot{Span: c.span(c.at(n)), ID: id, Initial: b.current.id})
}

func (c *compiler) readCell(n *shim.Node, b *cell) value {
	if b.slot == nil {
		return b.current
	}
	id := ir.ValueID(len(c.p))
	c.p = append(c.p, ir.Load{Span: c.span(c.at(n)), ID: id, Slot: *b.slot})
	if b.moduleLet {
		// Writes on this lane have a statically known order; this
		// shape describes the current runtime value, not a snapshot
		// used instead of the persistent slot.
		v := b.current
		v.runtimeTag = c.knownType(v)
		v.id = id
		return v
	}
	return value{id: id, runtimeTag: b.slotTag, isString: b.slotTag == "string"}
}

func (c *compiler) assignCell(n *shim.Node, b *cell, v value) error {
	if b.slot == nil || b.moduleLet {
		c.setCell(n, b, v)
		return nil
	}
	if c.knownType(v) != b.slotTag {
		return c.fail(c.at(n), "unsupported dynamic binding type change")
	}
	c.p = append(c.p, ir.Store{Span: c.span(c.at(n)), Slot: *b.slot, Value: v.id})
	return nil
}
