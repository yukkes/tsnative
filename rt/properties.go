package rt

import (
	"math"
	"strconv"
)

func Plain() Value      { return Reference(NewObject()) }
func Missing() Value    { return Undefined }
func NullValue() Value  { return Null }
func TrueValue() Value  { return Boolean(true) }
func FalseValue() Value { return Boolean(false) }
func List() Value       { return Value{kind: ArrayKind, array: NewArray(0)} }
func Length(v Value) Value {
	if v.kind == ArrayKind {
		return Number(float64(v.array.Length()))
	}
	return Number(float64(len(units(v.text))))
}
func CharCode(s, idx Value) Value {
	units := units(s.text)
	i := math.Trunc(ToNumber(idx).number)
	if math.IsNaN(i) {
		i = 0
	}
	if i < 0 || i >= float64(len(units)) {
		return Number(math.NaN())
	}
	return Number(float64(units[int(i)]))
}
func SpreadString(a, s Value) Value {
	for text := s.text; len(text) > 0; {
		_, n := jsRune(text)
		Push(a, String(text[:n]))
		text = text[n:]
	}
	return a
}
func Push(a, v Value) Value { a.array.Set(a.array.Length(), v); return Length(a) }
func Hole(a Value) Value    { a.array.length++; return a }
func index(key string) (uint32, bool) {
	n, e := strconv.ParseUint(key, 10, 32)
	return uint32(n), e == nil && n < math.MaxUint32 && strconv.FormatUint(n, 10) == key
}
func lookup(o, key Value) Lookup {
	k := key.primitiveString()
	if o.kind == ArrayKind {
		if k == "length" {
			return Lookup{Length(o), true}
		}
		if i, ok := index(k); ok {
			return o.array.Get(i)
		}
		return Lookup{}
	}
	return o.Object().Get(k)
}
func Read(o, key Value) Value   { return lookup(o, key).Value }
func HasOwn(o, key Value) Value { return Boolean(lookup(o, key).Present) }
func Delete(o, key Value) Value { o.Object().Delete(key.primitiveString()); return Boolean(true) }
func Write(o, key, v Value) Value {
	if o.kind == ArrayKind {
		i, ok := index(key.primitiveString())
		if !ok {
			panic("invalid array index")
		}
		o.array.Set(i, v)
	} else {
		o.Object().Set(key.primitiveString(), v)
	}
	return v
}

// ArrayAt uses relative offsets and treats a missing element as undefined.
func ArrayAt(a, offset Value) Value {
	i := math.Trunc(ToNumber(offset).number)
	if math.IsNaN(i) {
		i = 0
	}
	size := float64(a.array.Length())
	if i < 0 {
		i += size
	}
	if i < 0 || i >= size {
		return Undefined
	}
	return a.array.Get(uint32(i)).Value
}
