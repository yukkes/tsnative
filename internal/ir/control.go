package ir

// If, Else, and EndIf form structured control flow within the linear
// operation stream. The condition is a tagged value evaluated exactly
// once before entering either arm. Values created in an arm do not escape.
type If struct {
	Span
	Condition ValueID
}
type Else struct{ Span }
type EndIf struct{ Span }

func (If) operation()    {}
func (Else) operation()  {}
func (EndIf) operation() {}

type branchScope struct {
	locals  []ValueID
	slots   []ValueID
	hasElse bool
}

func (s *branchScope) leave(tagged, slots map[ValueID]bool) {
	for _, id := range s.locals {
		delete(tagged, id)
	}
	s.locals = nil
	for _, id := range s.slots {
		delete(slots, id)
	}
	s.slots = nil
}

// Slots are initialized tagged locations scoped to their declaring block.
// Stores may update an outer slot; loads snapshot the current tagged value.
type Slot struct {
	Span
	ID, Initial ValueID
}
type Store struct {
	Span
	Slot, Value ValueID
}
type Load struct {
	Span
	ID, Slot ValueID
}

func (Slot) operation()  {}
func (Store) operation() {}
func (Load) operation()  {}
