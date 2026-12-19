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
		kind    gir.Kind
		label   int
		locals  []uint32
		slots   []uint32
		hasElse bool
	}
	var branches []branchScope
	top := func() *branchScope {
		if len(branches) == 0 {
			return nil
		}
		return &branches[len(branches)-1]
	}
	pop := func() {
		scope := top()
		for _, id := range scope.locals {
			delete(tagged, id)
		}
		for _, id := range scope.slots {
			delete(slots, id)
		}
		branches = branches[:len(branches)-1]
	}
	activeCatch := func(id uint32) bool {
		for _, b := range branches {
			if b.kind == gir.Try && b.hasElse && uint32(b.label) == id {
				return true
			}
		}
		return false
	}
	prints, raises, nodePerf := false, false, false
	for i, v := range p {
		if (v.Kind == gir.Record || v.Kind == gir.Allocate || v.Kind == gir.Literal || v.Kind == gir.Get) && (objects[v.ID] != nil || values[v.ID] != "") {
			return nil, fmt.Errorf("duplicate v%d", v.ID)
		}
		if len(branches) != 0 {
			switch v.Kind {
			case gir.If, gir.Else, gir.EndIf, gir.RuntimeCall, gir.Display, gir.Slot, gir.Store, gir.Load, gir.Loop, gir.LoopCheck, gir.LoopPost, gir.EndLoop, gir.Break, gir.Continue, gir.Region, gir.Leave, gir.EndRegion, gir.Raise, gir.Try, gir.Catch, gir.EndCatch, gir.CaughtField, gir.Rethrow, gir.ReturnTry:
			default:
				return nil, fmt.Errorf("only tagged Go nodes permitted inside control blocks at %d", v.Origin)
			}
		}
		switch v.Kind {
		case gir.If:
			if !tagged[v.Operand] {
				return nil, fmt.Errorf("undefined condition v%d", v.Operand)
			}
			branches = append(branches, branchScope{kind: gir.If})
			fmt.Fprintf(&body, "if rt.Truthy(v%d) {\n", v.Operand)
		case gir.Else, gir.EndIf:
			if top() == nil || top().kind != gir.If {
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
		case gir.Loop:
			branches = append(branches, branchScope{kind: gir.Loop, label: i})
			fmt.Fprintf(&body, "loop%d: for {\n", i)
		case gir.LoopCheck:
			if top() == nil || top().kind != gir.Loop || top().hasElse || !tagged[v.Operand] {
				return nil, fmt.Errorf("invalid Go loop check at %d", v.Origin)
			}
			label := top().label
			fmt.Fprintf(&body, "if !rt.Truthy(v%d) { break loop%d }\nbody%d: for {\n", v.Operand, label, label)
			branches = append(branches, branchScope{kind: gir.LoopCheck, label: label})
		case gir.LoopPost:
			if top() == nil || top().kind != gir.LoopCheck {
				return nil, fmt.Errorf("unmatched Go loop post at %d", v.Origin)
			}
			fmt.Fprintf(&body, "break body%d\n}\n", top().label)
			pop()
			top().hasElse = true
		case gir.EndLoop:
			if top() == nil || top().kind != gir.Loop || !top().hasElse {
				return nil, fmt.Errorf("unmatched Go loop end at %d", v.Origin)
			}
			pop()
			body.WriteString("}\n")
		case gir.Break, gir.Continue:
			label := -1
			for j := len(branches) - 1; j >= 0; j-- {
				switch branches[j].kind {
				case gir.LoopCheck:
					label = branches[j].label
				case gir.Loop, gir.Region, gir.Try:
					label = -2
				}
				if label != -1 {
					break
				}
			}
			if label < 0 {
				return nil, fmt.Errorf("Go transfer outside a loop body at %d", v.Origin)
			}
			dst := "loop"
			if v.Kind == gir.Continue {
				dst = "body"
			}
			fmt.Fprintf(&body, "break %s%d\n", dst, label)
		case gir.Region:
			branches = append(branches, branchScope{kind: gir.Region, label: i})
			fmt.Fprintf(&body, "region%d: for {\n", i)
		case gir.Leave:
			label := -1
			for j := len(branches) - 1; j >= 0; j-- {
				if branches[j].kind == gir.Try && !branches[j].hasElse {
					break
				}
				if branches[j].kind == gir.Region {
					label = branches[j].label
					break
				}
			}
			if label < 0 {
				return nil, fmt.Errorf("Go leave outside a region at %d", v.Origin)
			}
			fmt.Fprintf(&body, "break region%d\n", label)
		case gir.EndRegion:
			if top() == nil || top().kind != gir.Region {
				return nil, fmt.Errorf("unmatched Go region end at %d", v.Origin)
			}
			fmt.Fprintf(&body, "break region%d\n}\n", top().label)
			pop()
		case gir.Try:
			if defined[v.ID] {
				return nil, fmt.Errorf("duplicate catch token at %d", v.Origin)
			}
			defined[v.ID] = true
			branches = append(branches, branchScope{kind: gir.Try, label: int(v.ID)})
			fmt.Fprintf(&body, "if caught%d, ok%d := rt.CaptureError(func(){\n", v.ID, v.ID)
		case gir.Catch, gir.EndCatch:
			end := v.Kind == gir.EndCatch
			if top() == nil || top().kind != gir.Try || top().hasElse != end {
				return nil, fmt.Errorf("unmatched Go catch boundary at %d", v.Origin)
			}
			s := *top()
			pop()
			if end {
				body.WriteString("}\n")
				continue
			}
			branches = append(branches, branchScope{kind: gir.Try, label: s.label, hasElse: true})
			fmt.Fprintf(&body, "}); ok%d {\n_ = caught%d\n", s.label, s.label)
		case gir.ReturnTry:
			found := false
			for j := len(branches) - 1; j >= 0; j-- {
				if s := branches[j]; s.kind == gir.Try {
					found = !s.hasElse && uint32(s.label) == v.Operand
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("return outside its Go callback at %d", v.Origin)
			}
			body.WriteString("return\n")
		case gir.CaughtField:
			if !activeCatch(v.Operand) || defined[v.ID] || (v.Text != "name" && v.Text != "message") {
				return nil, fmt.Errorf("invalid Go catch field at %d", v.Origin)
			}
			name := "Name"
			if v.Text == "message" {
				name = "Message"
			}
			tagged[v.ID], defined[v.ID] = true, true
			top().locals = append(top().locals, v.ID)
			fmt.Fprintf(&body, "v%d := caught%d.%s()\n_ = v%d\n", v.ID, v.Operand, name, v.ID)
		case gir.Rethrow:
			if !activeCatch(v.Operand) {
				return nil, fmt.Errorf("Go rethrow outside catch at %d", v.Origin)
			}
			raises = true
			fmt.Fprintf(&body, "caught%d.Rethrow()\n", v.Operand)
		case gir.Raise:
			if !tagged[v.Operand] {
				return nil, fmt.Errorf("unknown raise message at %d", v.Origin)
			}
			switch v.Text {
			case "Error", "TypeError", "RangeError":
			default:
				return nil, fmt.Errorf("unknown raise error type at %d", v.Origin)
			}
			raises = true
			if v.Stack == "" {
				fmt.Fprintf(&body, "rt.Raise(%q,v%d)\n", v.Text, v.Operand)
			} else {
				fmt.Fprintf(&body, "rt.RaiseWithStack(%q,v%d,%q)\n", v.Text, v.Operand, v.Stack)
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
			switch v.Callee {
			case "NodePerfModule":
				nodePerf = true
			case "NodePerfMark", "NodePerfClearMarks", "NodePerfMeasure":
				raises = true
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
		return nil, fmt.Errorf("unterminated Go control block")
	}
	header := "package main\n"
	if prints {
		header += "import \"fmt\"\n"
	}
	if len(defined) > 0 || len(objects) > len(records) {
		header += "import \"github.com/yukkes/tsnative/rt\"\n"
	}
	prologue := ""
	if raises {
		prologue = "defer rt.ExitOnUncaught()\n"
	}
	if nodePerf {
		prologue += "rt.StartNodePerformance()\n"
	}
	return format.Source([]byte(header + "func main(){\n" + prologue + body.String() + "}\n"))
}
