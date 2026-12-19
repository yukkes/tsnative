package ir

// Builtin identifies a fixed runtime operation on tagged values.
type Builtin string

const (
	NodePerfModule                Builtin = "NodePerfModule"
	NodePerfObject                Builtin = "NodePerfObject"
	NodePerfOrigin                Builtin = "NodePerfOrigin"
	NodePerfNow                   Builtin = "NodePerfNow"
	NodePerfNowFunction           Builtin = "NodePerfNowFunction"
	NodePerfMarkFunction          Builtin = "NodePerfMarkFunction"
	NodePerfClearMarksFunction    Builtin = "NodePerfClearMarksFunction"
	NodePerfMark                  Builtin = "NodePerfMark"
	NodePerfClearMarks            Builtin = "NodePerfClearMarks"
	NodePerfEntryField            Builtin = "NodePerfEntryField"
	NodePerfMeasureFunction       Builtin = "NodePerfMeasureFunction"
	NodePerfClearMeasuresFunction Builtin = "NodePerfClearMeasuresFunction"
	NodePerfMeasure               Builtin = "NodePerfMeasure"
	NodePerfClearMeasures         Builtin = "NodePerfClearMeasures"

	ErrorStack    Builtin = "ErrorStack"
	RegexpIndex   Builtin = "RegexpIndex"
	RegexpTest    Builtin = "RegexpTest"
	NewRegexp     Builtin = "NewRegexp"
	MapDelete     Builtin = "MapDelete"
	MapSet        Builtin = "MapSet"
	MapHas        Builtin = "MapHas"
	MapGet        Builtin = "MapGet"
	MapSize       Builtin = "MapSize"
	NewMap        Builtin = "NewMap"
	Multiply      Builtin = "Multiply"
	NumberLT      Builtin = "NumberLT"
	NumberLE      Builtin = "NumberLE"
	NumberGT      Builtin = "NumberGT"
	NumberGE      Builtin = "NumberGE"
	IsArray       Builtin = "IsArray"
	LogicalNot    Builtin = "LogicalNot"
	ArrayAt       Builtin = "ArrayAt"
	Stringify     Builtin = "Stringify"
	FunctionToken Builtin = "FunctionToken"
	TypeOf        Builtin = "TypeOf"
	NotEqual      Builtin = "NotEqual"
	Keys          Builtin = "Keys"
	Join          Builtin = "Join"
	Clone         Builtin = "Clone"
	Spread        Builtin = "Spread"

	Missing      Builtin = "Missing"
	NullValue    Builtin = "NullValue"
	TrueValue    Builtin = "TrueValue"
	FalseValue   Builtin = "FalseValue"
	List         Builtin = "List"
	Length       Builtin = "Length"
	CharCode     Builtin = "CharCode"
	SpreadString Builtin = "SpreadString"
	Push         Builtin = "Push"
	Hole         Builtin = "Hole"
	HasOwn       Builtin = "HasOwn"
	Delete       Builtin = "Delete"

	Text      Builtin = "String"
	ToNumber  Builtin = "ToNumber"
	Negate    Builtin = "Negate"
	Add       Builtin = "Add"
	Equal     Builtin = "Equal"
	SameValue Builtin = "SameValue"
	IsNaN     Builtin = "IsNaN"
	Plain     Builtin = "Plain"
	Read      Builtin = "Read"
	Write     Builtin = "Write"
)

var arity = map[Builtin]int{
	NodePerfModule:                0,
	NodePerfObject:                1,
	NodePerfOrigin:                1,
	NodePerfNow:                   1,
	NodePerfNowFunction:           1,
	NodePerfMarkFunction:          1,
	NodePerfClearMarksFunction:    1,
	NodePerfMark:                  2,
	NodePerfClearMarks:            2,
	NodePerfEntryField:            2,
	NodePerfMeasureFunction:       1,
	NodePerfClearMeasuresFunction: 1,
	NodePerfMeasure:               4,
	NodePerfClearMeasures:         2,

	ErrorStack:    3,
	RegexpIndex:   1,
	RegexpTest:    2,
	NewRegexp:     2,
	MapDelete:     2,
	MapSet:        3,
	MapHas:        2,
	MapGet:        2,
	MapSize:       1,
	NewMap:        0,
	Multiply:      2,
	NumberLT:      2,
	NumberLE:      2,
	NumberGT:      2,
	NumberGE:      2,
	IsArray:       1,
	LogicalNot:    1,
	ArrayAt:       2,
	Stringify:     1,
	FunctionToken: 0, TypeOf: 1,
	NotEqual: 2,
	Keys:     1,
	Join:     2,
	Clone:    1,
	Spread:   2,

	Missing:      0,
	NullValue:    0,
	TrueValue:    0,
	FalseValue:   0,
	List:         0,
	Length:       1,
	CharCode:     2,
	SpreadString: 2,
	Push:         2,
	Hole:         1,
	HasOwn:       2,
	Delete:       2,
	Text:         0, ToNumber: 1, Negate: 1, Add: 2, Equal: 2, SameValue: 2, IsNaN: 1, Plain: 0, Read: 2, Write: 3}

type Apply struct {
	Span
	ID      ValueID
	Code    Builtin
	Args    []ValueID
	Literal string
}

func (Apply) operation() {}

type Output struct {
	Span
	Args []ValueID
}

func (Output) operation() {}
