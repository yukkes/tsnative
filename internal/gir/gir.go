package gir

type Kind uint8

const (
	Literal Kind = iota + 1
	Print
	RuntimeCall
	Display
	Allocate
	Record
	Set
	Get
)

type Node struct {
	Callee              string
	Args                []uint32
	Origin              int
	Kind                Kind
	ID, Object, Operand uint32
	Text                string
}
type Program []Node
