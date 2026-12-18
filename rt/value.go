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
