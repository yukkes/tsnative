package front

import (
	"maps"

	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

const catchRecordTag = "closed catch-return record"

type catchFieldShape struct {
	tag  string
	host nodeHostValue
}

// Admit only a fresh literal with static, unique own data keys. The
// existing scalar/immutable runtime-helper proof applies to each operand.
func (c *compiler) catchRecordOperand(n *shim.Node) bool {
	seen := map[string]bool{}
	for _, field := range n.AsObjectLiteralExpression().Properties.Nodes {
		var init *shim.Node
		switch field.Kind {
		case shim.Shorthand:
			init = field.Name()
			if field.AsShorthandPropertyAssignment().ObjectAssignmentInitializer != nil {
				return false
			}
		case shim.FieldAssignment:
			if field.Name().Kind != shim.Identifier && field.Name().Kind != shim.String {
				return false
			}
			init = field.AsPropertyAssignment().Initializer
		default:
			return false
		}
		key := field.Name().Text()
		if key == "__proto__" || seen[key] || !c.catchScalarReturnOperand(init) {
			return false
		}
		seen[key] = true
	}
	return true
}

func (c *compiler) noteCatchRecord(n *shim.Node, v value) error {
	if v.fields == nil || !v.plainConstData || v.identity == nil {
		return c.fail(c.at(n), "expected fresh own-data catch-return record")
	}
	fields := make(map[string]catchFieldShape, len(v.fields))
	for key, field := range v.fields {
		if field.nodeHost == nodePerfObject {
			fields[key] = catchFieldShape{tag: "object", host: nodePerfObject}
			continue
		}
		if tag, ok := c.primitiveTag(field); ok && tag != "" {
			fields[key] = catchFieldShape{tag: tag}
			continue
		}
		return c.fail(c.at(n), "unsupported catch-return record field "+key)
	}
	r := c.catchReturn
	if r.record == nil {
		r.record = fields
	} else if !maps.Equal(r.record, fields) {
		return c.fail(c.at(n), "incompatible catch-return record shapes")
	}
	// Track only presence/tag/proven host capability: branch-local IDs
	// or cached values cannot survive into the caller.
	return nil
}

func catchRecordResult(id ir.ValueID, shape map[string]catchFieldShape) value {
	out := value{id: id, fields: make(map[string]value, len(shape)), runtimeTag: "object", plainConstData: true, identity: new(int)}
	for key, field := range shape {
		if field.host != noNodeHost {
			out.fields[key] = value{runtimeTag: field.tag, nodeHost: field.host}
		} else {
			out.fields[key] = scalarValue(0, field.tag)
		}
	}
	return out
}
