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
	If
	Else
	EndIf
	Slot
	Store
	Load
	Loop
	LoopCheck
	LoopPost
	EndLoop
	Break
	Continue
	Region
	Leave
	EndRegion
	Raise
	Try
	Catch
	EndCatch
	CaughtField
	Rethrow
	ReturnTry
)

type Node struct {
	Callee              string
	Args                []uint32
	Origin              int
	Kind                Kind
	ID, Object, Operand uint32
	Text, Stack         string
}
type Program []Node
