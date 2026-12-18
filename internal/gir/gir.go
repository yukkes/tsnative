package gir

type Kind uint8

const (
	Literal Kind = iota + 1
	Print
	Allocate
	Record
	Set
	Get
)

type Node struct {
	Origin              int
	Kind                Kind
	ID, Object, Operand uint32
	Text                string
}
type Program []Node
