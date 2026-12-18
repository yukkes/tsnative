package rt

import "strings"

func NotEqual(a, b Value) Value { return Boolean(a != b) }
func Keys(o Value) Value {
	a := List()
	for _, k := range o.Object().Keys() {
		Push(a, String(k))
	}
	return a
}
func Join(a, sep Value) Value {
	var b strings.Builder
	for i := uint32(0); i < a.array.Length(); i++ {
		if i > 0 {
			b.WriteString(sep.primitiveString())
		}
		v := a.array.Get(i).Value
		if v.kind != UndefinedKind && v.kind != NullKind {
			b.WriteString(v.primitiveString())
		}
	}
	return String(b.String())
}
func Spread(dst, src Value) Value {
	for _, k := range src.Object().Keys() {
		dst.Object().Set(k, src.Object().Get(k).Value)
	}
	return dst
}
func Clone(root Value) Value {
	seen := map[Value]Value{}
	var visit func(Value) Value
	visit = func(v Value) Value {
		if existing, ok := seen[v]; ok {
			return existing
		}
		switch v.kind {
		case ObjectKind:
			dst := Plain()
			seen[v] = dst
			for _, k := range v.object.Keys() {
				dst.object.Set(k, visit(v.object.Get(k).Value))
			}
			return dst
		case ArrayKind:
			dst := List()
			seen[v] = dst
			dst.array.length = v.array.length
			for i, child := range v.array.items {
				dst.array.Set(i, visit(child))
			}
			return dst
		default:
			return v
		}
	}
	return visit(root)
}
