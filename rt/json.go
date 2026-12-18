package rt

import (
	"fmt"
	"math"
	"strings"
)

func quoteJSON(b *strings.Builder, s string) {
	b.WriteByte('"')
	for len(s) > 0 {
		r, n := jsRune(s)
		s = s[n:]
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 32 || r >= 0xd800 && r <= 0xdfff {
				fmt.Fprintf(b, "\\u%04x", r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// Stringify serializes ordinary data without converting objects to Go maps.
func Stringify(root Value) Value {
	if root.kind == UndefinedKind || root.kind == FunctionKind {
		return Undefined
	}
	var b strings.Builder
	stack := map[Value]bool{}
	var visit func(Value)
	visit = func(v Value) {
		if v.kind == ObjectKind || v.kind == ArrayKind {
			if stack[v] {
				panic("cannot stringify cyclic value")
			}
			stack[v] = true
			defer delete(stack, v)
		}
		switch v.kind {
		case ObjectKind:
			b.WriteByte('{')
			comma := false
			for _, k := range v.object.Keys() {
				child := v.object.Get(k).Value
				if child.kind == UndefinedKind || child.kind == FunctionKind {
					continue
				}
				if comma {
					b.WriteByte(',')
				}
				comma = true
				quoteJSON(&b, k)
				b.WriteByte(':')
				visit(child)
			}
			b.WriteByte('}')
		case ArrayKind:
			b.WriteByte('[')
			for i := uint32(0); i < v.array.Length(); i++ {
				if i != 0 {
					b.WriteByte(',')
				}
				visit(v.array.Get(i).Value)
			}
			b.WriteByte(']')
		case UndefinedKind, FunctionKind:
			b.WriteString("null")
		case StringKind:
			quoteJSON(&b, v.text)
		case NumberKind:
			if math.IsNaN(v.number) || math.IsInf(v.number, 0) {
				b.WriteString("null")
			} else {
				b.WriteString(v.primitiveString())
			}
		default:
			b.WriteString(v.primitiveString())
		}
	}
	visit(root)
	return String(b.String())
}
