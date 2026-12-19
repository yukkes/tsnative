package rt

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

func Boolean(b bool) Value {
	if b {
		return Value{kind: BooleanKind, number: 1}
	}
	return Value{kind: BooleanKind}
}
func Equal(a, b Value) Value { return Boolean(a == b) }
func SameValue(a, b Value) Value {
	if a.kind != NumberKind || b.kind != NumberKind {
		return Equal(a, b)
	}
	return Boolean(math.Float64bits(a.number) == math.Float64bits(b.number) || math.IsNaN(a.number) && math.IsNaN(b.number))
}
func IsNaN(a Value) Value  { return Boolean(a.kind == NumberKind && math.IsNaN(a.number)) }
func Negate(a Value) Value { return Number(-ToNumber(a).number) }
func Add(a, b Value) Value {
	if a.kind == StringKind || b.kind == StringKind {
		return String(concat(a.primitiveString(), b.primitiveString()))
	}
	return Number(ToNumber(a).number + ToNumber(b).number)
}
func ToNumber(a Value) Value {
	switch a.kind {
	case NumberKind, BooleanKind:
		return Number(a.number)
	case NullKind:
		return Number(0)
	case StringKind:
		return Number(parseNumber(a.text))
	default:
		return Number(math.NaN())
	}
}
func parseNumber(input string) float64 {
	s := strings.TrimFunc(input, func(r rune) bool {
		return unicode.Is(unicode.Zs, r) || strings.ContainsRune("\t\n\v\f\r\u2028\u2029\ufeff", r)
	})
	switch s {
	case "":
		return 0
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if strings.Contains(s, "_") {
		return math.NaN()
	}
	if len(s) > 2 && s[0] == '0' && strings.ContainsRune("xXbBoO", rune(s[1])) {
		n, ok := new(big.Int).SetString(s, 0)
		if !ok {
			return math.NaN()
		}
		f, _ := n.Float64()
		return f
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789.eE+-", r) {
			return math.NaN()
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !math.IsInf(f, 0) {
		return math.NaN()
	}
	return f
}
func (v Value) primitiveString() string {
	if v.kind == StringKind {
		return v.text
	}
	if v.kind == NumberKind && v.number == 0 {
		return "0"
	}
	return v.Display()
}
func (v Value) Display() string {
	switch v.kind {
	case StringKind:
		return displayText(v.text)
	case BooleanKind:
		return strconv.FormatBool(v.number != 0)
	case NullKind:
		return "null"
	case UndefinedKind:
		return "undefined"
	case NumberKind:
		n := v.number
		if math.IsInf(n, 1) {
			return "Infinity"
		}
		if math.IsInf(n, -1) {
			return "-Infinity"
		}
		if x := math.Abs(n); x >= 1e21 || x != 0 && x < 1e-6 {
			return strings.Replace(strconv.FormatFloat(n, 'e', -1, 64), "e-0", "e-", 1)
		}
		return strconv.FormatFloat(n, 'f', -1, 64)
	default:
		panic("unsupported object display")
	}
}

func Multiply(a, b Value) Value { return Number(ToNumber(a).number * ToNumber(b).number) }

// These operations receive operands proven to be numbers. Go's IEEE
// comparisons have the required signed-zero and NaN behavior.
func NumberLT(a, b Value) Value { return Boolean(a.number < b.number) }
func NumberLE(a, b Value) Value { return Boolean(a.number <= b.number) }
func NumberGT(a, b Value) Value { return Boolean(a.number > b.number) }
func NumberGE(a, b Value) Value { return Boolean(a.number >= b.number) }
