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
	tagged := map[ValueID]bool{}
	strings := map[ValueID]bool{}
	objects := map[ValueID]map[string]bool{}
	for i, op := range p {
		var id ValueID
		switch v := op.(type) {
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
		if tagged[id] || strings[id] || objects[id] != nil {
			return fmt.Errorf("operation %d: duplicate v%d", i, id)
		}
		if _, ok := op.(Apply); ok {
			tagged[id] = true
		} else if _, ok := op.(NewObject); ok {
			objects[id] = map[string]bool{}
		} else {
			strings[id] = true
		}
	}
	return nil
}
