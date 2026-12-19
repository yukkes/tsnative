package emit

import (
	"fmt"
	"github.com/yukkes/tsnative/internal/gir"
	"go/format"
	"go/token"
	"strconv"
	"strings"
)

func Source(p gir.Program) ([]byte, error) {
	var body strings.Builder
	values := map[uint32]string{}
	objects := map[uint32]map[string]bool{}
	records := map[uint32]map[string]int{}
	tagged, slots, defined := map[uint32]bool{}, map[uint32]bool{}, map[uint32]bool{}
	type branchScope struct {
		locals  []uint32
		slots   []uint32
		hasElse bool
	}
	var branches []branchScope
	prints := false
	for _, v := range p {
		if (v.Kind == gir.Record || v.Kind == gir.Allocate || v.Kind == gir.Literal || v.Kind == gir.Get) && (objects[v.ID] != nil || values[v.ID] != "") {
			return nil, fmt.Errorf("duplicate v%d", v.ID)
		}
		if len(branches) != 0 {
			switch v.Kind {
			case gir.If, gir.Else, gir.EndIf, gir.RuntimeCall, gir.Display, gir.Slot, gir.Store, gir.Load:
			default:
				return nil, fmt.Errorf("only tagged Go nodes permitted inside control blocks at %d", v.Origin)
			}
		}
		switch v.Kind {
		case gir.If:
			if !tagged[v.Operand] {
				return nil, fmt.Errorf("undefined condition v%d", v.Operand)
			}
			branches = append(branches, branchScope{})
			fmt.Fprintf(&body, "if rt.Truthy(v%d) {\n", v.Operand)
		case gir.Else, gir.EndIf:
			if len(branches) == 0 {
				return nil, fmt.Errorf("unmatched Go control node at %d", v.Origin)
			}
			scope := &branches[len(branches)-1]
			for _, id := range scope.locals {
				delete(tagged, id)
			}
			scope.locals = nil
			for _, id := range scope.slots {
				delete(slots, id)
			}
			scope.slots = nil
			if v.Kind == gir.Else {
				if scope.hasElse {
					return nil, fmt.Errorf("duplicate else at %d", v.Origin)
				}
				scope.hasElse = true
				body.WriteString("} else {\n")
			} else {
				branches = branches[:len(branches)-1]
				body.WriteString("}\n")
			}
		case gir.Slot:
			if !tagged[v.Operand] || defined[v.ID] {
				return nil, fmt.Errorf("invalid slot initialization at %d", v.Origin)
			}
			slots[v.ID], defined[v.ID] = true, true
			if len(branches) > 0 {
				frame := &branches[len(branches)-1]
				frame.slots = append(frame.slots, v.ID)
			}
			fmt.Fprintf(&body, "s%d := v%d\n_ = s%d\n", v.ID, v.Operand, v.ID)
		case gir.Store:
			if !slots[v.Object] || !tagged[v.Operand] {
				return nil, fmt.Errorf("invalid slot store at %d", v.Origin)
			}
			fmt.Fprintf(&body, "s%d = v%d\n", v.Object, v.Operand)
		case gir.Load:
			if !slots[v.Object] || defined[v.ID] {
				return nil, fmt.Errorf("invalid slot load at %d", v.Origin)
			}
			tagged[v.ID], defined[v.ID] = true, true
			if len(branches) > 0 {
				frame := &branches[len(branches)-1]
				frame.locals = append(frame.locals, v.ID)
			}
			fmt.Fprintf(&body, "v%d := s%d\n_ = v%d\n", v.ID, v.Object, v.ID)
		case gir.RuntimeCall, gir.Display:
			args := make([]string, len(v.Args))
			for i, id := range v.Args {
				if !tagged[id] {
					return nil, fmt.Errorf("undefined tagged v%d", id)
				}
				args[i] = fmt.Sprintf("v%d", id)
				if v.Kind == gir.Display {
					args[i] += ".Display()"
				}
			}
			if v.Kind == gir.Display {
				prints = true
				fmt.Fprintf(&body, "fmt.Println(%s)\n", strings.Join(args, ","))
				continue
			}
			if defined[v.ID] || !token.IsIdentifier(v.Callee) {
				return nil, fmt.Errorf("invalid runtime call at %d", v.Origin)
			}
			if v.Callee == "String" {
				args = []string{strconv.Quote(v.Text)}
			}
			tagged[v.ID], defined[v.ID] = true, true
			if len(branches) != 0 {
				scope := &branches[len(branches)-1]
				scope.locals = append(scope.locals, v.ID)
			}
			fmt.Fprintf(&body, "v%d := rt.%s(%s)\n_ = v%d\n", v.ID, v.Callee, strings.Join(args, ","), v.ID)
		case gir.Literal:
			values[v.ID] = strconv.Quote(v.Text)
		case gir.Record:
			records[v.ID] = map[string]int{}
			objects[v.ID] = map[string]bool{}
			fmt.Fprintf(&body, "v%d := &struct{ F0,F1 string }{}\n", v.ID)
		case gir.Allocate:
			objects[v.ID] = map[string]bool{}
			fmt.Fprintf(&body, "v%d := rt.NewObject()\n", v.ID)
		case gir.Set:
			if objects[v.Object] == nil || values[v.Operand] == "" {
				return nil, fmt.Errorf("invalid set at %d", v.Origin)
			}
			objects[v.Object][v.Text] = true
			if fields := records[v.Object]; fields != nil {
				if _, ok := fields[v.Text]; !ok {
					if len(fields) >= 2 {
						return nil, fmt.Errorf("record overflow at %d", v.Origin)
					}
					fields[v.Text] = len(fields)
				}
				fmt.Fprintf(&body, "v%d.F%d = %s\n", v.Object, fields[v.Text], values[v.Operand])
				continue
			}
			fmt.Fprintf(&body, "v%d.Set(%q,rt.String(%s))\n", v.Object, v.Text, values[v.Operand])
		case gir.Get:
			if !objects[v.Object][v.Text] {
				return nil, fmt.Errorf("unknown field at %d", v.Origin)
			}
			values[v.ID] = fmt.Sprintf("v%d", v.ID)
			if fields := records[v.Object]; fields != nil {
				fmt.Fprintf(&body, "v%d := v%d.F%d\n", v.ID, v.Object, fields[v.Text])
				continue
			}
			fmt.Fprintf(&body, "v%d := v%d.Get(%q).Value.Text()\n", v.ID, v.Object, v.Text)
		case gir.Print:
			if values[v.Operand] == "" {
				return nil, fmt.Errorf("undefined v%d", v.Operand)
			}
			prints = true
			fmt.Fprintf(&body, "fmt.Println(%s)\n", values[v.Operand])
		default:
			return nil, fmt.Errorf("unknown Go node %d", v.Kind)
		}
	}
	if len(branches) != 0 {
		return nil, fmt.Errorf("unterminated Go if block")
	}
	header := "package main\n"
	if prints {
		header += "import \"fmt\"\n"
	}
	if len(defined) > 0 || len(objects) > len(records) {
		header += "import \"github.com/yukkes/tsnative/rt\"\n"
	}
	return format.Source([]byte(header + "func main(){\n" + body.String() + "}\n"))
}
