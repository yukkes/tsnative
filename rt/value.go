package rt

type Kind uint8

const (
	UndefinedKind Kind = iota
	NullKind
	StringKind
	NumberKind
	ObjectKind
	BooleanKind
	ArrayKind
	FunctionKind
	PerformanceMarkKind
	PerformanceMeasureKind
)

type Value struct {
	kind   Kind
	text   string
	number float64
	object *Object
	array  *Array
}

var Undefined = Value{}
var Null = Value{kind: NullKind}

func String(s string) Value  { return Value{kind: StringKind, text: s} }
func (v Value) Kind() Kind   { return v.kind }
func (v Value) Text() string { return v.text }

type Lookup struct {
	Value   Value
	Present bool
}

func Number(n float64) Value    { return Value{kind: NumberKind, number: n} }
func Reference(o *Object) Value { return Value{kind: ObjectKind, object: o} }
func (v Value) Number() float64 { return v.number }
func (v Value) Object() *Object { return v.object }

// FunctionToken supplies identity for statically resolved calls.
func FunctionToken() Value { return Value{kind: FunctionKind, object: NewObject()} }
func TypeOf(v Value) Value {
	switch v.kind {
	case UndefinedKind:
		return String("undefined")
	case StringKind:
		return String("string")
	case BooleanKind:
		return String("boolean")
	case NumberKind:
		return String("number")
	case FunctionKind:
		return String("function")
	default:
		return String("object")
	}
}

// IsArray uses the runtime array tag, not the presence of a length field.
func IsArray(v Value) Value { return Boolean(v.kind == ArrayKind) }

// Truthy applies ToBoolean without invoking user conversion hooks.
func Truthy(v Value) bool {
	switch v.kind {
	case UndefinedKind, NullKind:
		return false
	case BooleanKind, NumberKind:
		return v.number != 0 && v.number == v.number
	case StringKind:
		return v.text != ""
	default:
		return true
	}
}

func LogicalNot(v Value) Value { return Boolean(!Truthy(v)) }
