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

type flowKind uint8

const (
	ifScope flowKind = iota
	loopHead
	loopBody
	regionScope
	tryScope
)

type branchScope struct {
	kind    flowKind
	locals  []ValueID
	slots   []ValueID
	hasElse bool
	caught  ValueID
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

// Loop is a repeated header, then its checked body, then post operations.
// LoopCheck opens the body. LoopPost closes the body's lexical scope.
// Continue runs post; Break skips post and leaves the nearest loop.
type Loop struct{ Span }
type LoopCheck struct {
	Span
	Condition ValueID
}
type LoopPost struct{ Span }
type EndLoop struct{ Span }
type Break struct{ Span }
type Continue struct{ Span }

func (Loop) operation()      {}
func (LoopCheck) operation() {}
func (LoopPost) operation()  {}
func (EndLoop) operation()   {}
func (Break) operation()     {}
func (Continue) operation()  {}

// Region delimits a one-shot activation; Leave bypasses all intervening
// loop posts. The caller owns any result slot stored before leaving.
type Region struct{ Span }
type Leave struct{ Span }
type EndRegion struct{ Span }

func (Region) operation()    {}
func (Leave) operation()     {}
func (EndRegion) operation() {}

// Try, Catch and EndCatch enclose synchronous normal or exceptional flow.
// The caught token is only readable within the handler, not a tagged
// JavaScript object, and never escapes into the protected body.
type Try struct {
	Span
	Caught ValueID
}
type Catch struct{ Span }
type EndCatch struct{ Span }

// ReturnTry exits only the named protected Go callback after the frontend
// has committed a separate result and completion bit.
type ReturnTry struct {
	Span
	Caught ValueID
}

func (ReturnTry) operation() {}

type CaughtField struct {
	Span
	ID, Caught ValueID
	Name       string
}
type Rethrow struct {
	Span
	Caught ValueID
}

func (Try) operation()         {}
func (Catch) operation()       {}
func (EndCatch) operation()    {}
func (CaughtField) operation() {}
func (Rethrow) operation()     {}

// Raise transfers control with a typed JavaScript exception.
type Raise struct {
	Span
	Name    string
	Message ValueID
	Stack   string // optional formatted source frames captured at the source call
}

func (Raise) operation() {}

func IsErrorClass(name string) bool {
	switch name {
	case "Error", "TypeError", "RangeError":
		return true
	default:
		return false
	}
}
