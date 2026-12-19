package ir

import "fmt"

type Span struct {
	Path         string
	Line, Column int
}
type ValueID uint32
type Operation interface{ operation() }
type String struct {
	Span
	ID   ValueID
	Text string
}
type LogLine struct {
	Span
	Value ValueID
}

func (String) operation()  {}
func (LogLine) operation() {}

type Program []Operation

type NewObject struct {
	Span
	ID ValueID
}
type Set struct {
	Span
	Object, Value ValueID
	Key           string
}
type Get struct {
	Span
	ID, Object ValueID
	Key        string
}

func (NewObject) operation() {}
func (Set) operation()       {}
func (Get) operation()       {}
func (p Program) Validate() error {
	tagged, slots, defined := map[ValueID]bool{}, map[ValueID]bool{}, map[ValueID]bool{}
	var branches []branchScope
	activeCatch := func(id ValueID) bool {
		for _, s := range branches {
			if s.kind == tryScope && s.hasElse && s.caught == id {
				return true
			}
		}
		return false
	}
	strings := map[ValueID]bool{}
	objects := map[ValueID]map[string]bool{}
	for i, op := range p {
		var id ValueID
		if len(branches) != 0 {
			switch op.(type) {
			case Apply, Output, If, Else, EndIf, Slot, Store, Load, Loop, LoopCheck, LoopPost, EndLoop, Break, Continue, Region, Leave, EndRegion, Raise, Try, Catch, EndCatch, CaughtField, Rethrow, ReturnTry:
			default:
				return fmt.Errorf("operation %d: only tagged operations permitted inside control blocks", i)
			}
		}
		switch v := op.(type) {
		case If:
			if !tagged[v.Condition] {
				return fmt.Errorf("operation %d: undefined condition v%d", i, v.Condition)
			}
			branches = append(branches, branchScope{})
			continue
		case Else:
			if len(branches) == 0 || branches[len(branches)-1].kind != ifScope || branches[len(branches)-1].hasElse {
				return fmt.Errorf("operation %d: unmatched else", i)
			}
			scope := &branches[len(branches)-1]
			scope.leave(tagged, slots)
			scope.hasElse = true
			continue
		case EndIf:
			if len(branches) == 0 || branches[len(branches)-1].kind != ifScope {
				return fmt.Errorf("operation %d: unmatched endif", i)
			}
			scope := &branches[len(branches)-1]
			scope.leave(tagged, slots)
			branches = branches[:len(branches)-1]
			continue
		case Loop:
			branches = append(branches, branchScope{kind: loopHead})
			continue
		case LoopCheck:
			if len(branches) == 0 || branches[len(branches)-1].kind != loopHead || branches[len(branches)-1].hasElse || !tagged[v.Condition] {
				return fmt.Errorf("operation %d: invalid loop check", i)
			}
			branches = append(branches, branchScope{kind: loopBody})
			continue
		case LoopPost:
			if len(branches) < 2 || branches[len(branches)-1].kind != loopBody {
				return fmt.Errorf("operation %d: unmatched loop post", i)
			}
			branches[len(branches)-1].leave(tagged, slots)
			branches = branches[:len(branches)-1]
			branches[len(branches)-1].hasElse = true
			continue
		case EndLoop:
			if len(branches) == 0 || branches[len(branches)-1].kind != loopHead || !branches[len(branches)-1].hasElse {
				return fmt.Errorf("operation %d: unmatched loop end", i)
			}
			branches[len(branches)-1].leave(tagged, slots)
			branches = branches[:len(branches)-1]
			continue
		case Break, Continue:
			inBody := false
			for j := len(branches) - 1; j >= 0; j-- {
				if branches[j].kind == loopBody {
					inBody = true
					break
				}
				if branches[j].kind == loopHead || branches[j].kind == regionScope || branches[j].kind == tryScope {
					break
				}
			}
			if !inBody {
				return fmt.Errorf("operation %d: transfer outside a loop body", i)
			}
			continue
		case Region:
			branches = append(branches, branchScope{kind: regionScope})
			continue
		case Leave:
			found := false
			for j := len(branches) - 1; j >= 0; j-- {
				if branches[j].kind == tryScope && !branches[j].hasElse {
					break
				}
				if branches[j].kind == regionScope {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("operation %d: leave outside a region", i)
			}
			continue
		case EndRegion:
			if len(branches) == 0 || branches[len(branches)-1].kind != regionScope {
				return fmt.Errorf("operation %d: unmatched region end", i)
			}
			branches[len(branches)-1].leave(tagged, slots)
			branches = branches[:len(branches)-1]
			continue
		case Try:
			if defined[v.Caught] {
				return fmt.Errorf("operation %d: duplicate catch token", i)
			}
			defined[v.Caught] = true
			branches = append(branches, branchScope{kind: tryScope, caught: v.Caught})
			continue
		case Catch, EndCatch:
			_, end := op.(EndCatch)
			if len(branches) == 0 || branches[len(branches)-1].kind != tryScope || branches[len(branches)-1].hasElse != end {
				return fmt.Errorf("operation %d: unmatched catch boundary", i)
			}
			s := &branches[len(branches)-1]
			s.leave(tagged, slots)
			if end {
				branches = branches[:len(branches)-1]
			} else {
				s.hasElse = true
			}
			continue
		case ReturnTry:
			found := false
			for j := len(branches) - 1; j >= 0; j-- {
				if s := branches[j]; s.kind == tryScope {
					found = !s.hasElse && s.caught == v.Caught
					break
				}
			}
			if !found {
				return fmt.Errorf("operation %d: return outside its protected callback", i)
			}
			continue
		case CaughtField:
			if !activeCatch(v.Caught) || (v.Name != "name" && v.Name != "message") {
				return fmt.Errorf("operation %d: invalid catch field", i)
			}
			id = v.ID
		case Rethrow:
			if !activeCatch(v.Caught) {
				return fmt.Errorf("operation %d: rethrow outside catch", i)
			}
			continue
		case Raise:
			if !IsErrorClass(v.Name) || !tagged[v.Message] {
				return fmt.Errorf("operation %d: invalid raise", i)
			}
			continue
		case Slot:
			if !tagged[v.Initial] || defined[v.ID] {
				return fmt.Errorf("operation %d: invalid slot initialization", i)
			}
			slots[v.ID], defined[v.ID] = true, true
			if len(branches) > 0 {
				frame := &branches[len(branches)-1]
				frame.slots = append(frame.slots, v.ID)
			}
			continue
		case Store:
			if !slots[v.Slot] || !tagged[v.Value] {
				return fmt.Errorf("operation %d: invalid slot store", i)
			}
			continue
		case Load:
			if !slots[v.Slot] {
				return fmt.Errorf("operation %d: invalid slot load", i)
			}
			id = v.ID
		case Apply:
			count, ok := arity[v.Code]
			if !ok || count != len(v.Args) || v.Code != Text && v.Literal != "" {
				return fmt.Errorf("operation %d: invalid %q", i, v.Code)
			}
			for _, arg := range v.Args {
				if !tagged[arg] {
					return fmt.Errorf("operation %d: undefined value v%d", i, arg)
				}
			}
			id = v.ID
		case Output:
			for _, arg := range v.Args {
				if !tagged[arg] {
					return fmt.Errorf("operation %d: undefined output v%d", i, arg)
				}
			}
			continue
		case NewObject:
			id = v.ID
		case String:
			id = v.ID
		case Get:
			if !objects[v.Object][v.Key] {
				return fmt.Errorf("operation %d: undefined field v%d.%s", i, v.Object, v.Key)
			}
			id = v.ID
		case Set:
			if objects[v.Object] == nil || !strings[v.Value] {
				return fmt.Errorf("operation %d: invalid write v%d <- v%d", i, v.Object, v.Value)
			}
			objects[v.Object][v.Key] = true
			continue
		case LogLine:
			if !strings[v.Value] {
				return fmt.Errorf("operation %d: undefined string v%d", i, v.Value)
			}
			continue
		default:
			return fmt.Errorf("operation %d: unknown operation", i)
		}
		if defined[id] {
			return fmt.Errorf("operation %d: duplicate v%d", i, id)
		}
		defined[id] = true
		switch op.(type) {
		case Apply, Load, CaughtField:
			tagged[id] = true
			if len(branches) != 0 {
				scope := &branches[len(branches)-1]
				scope.locals = append(scope.locals, id)
			}
		case NewObject:
			objects[id] = map[string]bool{}
		default:
			strings[id] = true
		}
	}
	if len(branches) != 0 {
		return fmt.Errorf("unterminated control block")
	}
	return nil
}
