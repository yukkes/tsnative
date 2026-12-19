package lower

import (
	"fmt"
	"github.com/yukkes/tsnative/internal/analysis"
	"github.com/yukkes/tsnative/internal/gir"
	"github.com/yukkes/tsnative/internal/ir"
	"github.com/yukkes/tsnative/internal/repr"
)

func Go(p ir.Program) (gir.Program, error) {
	return lower(p, false, nil)
}

// Optimized enables the closed string record experiment for tests.
func Optimized(p ir.Program, unknown []ir.ValueID) (gir.Program, error) {
	return lower(p, true, unknown)
}
func lower(p ir.Program, opt bool, unknown []ir.ValueID) (gir.Program, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	facts := analysis.Analyze(p, nil, unknown)
	keys := map[ir.ValueID]map[string]bool{}
	for _, op := range p {
		if w, ok := op.(ir.Set); ok {
			if keys[w.Object] == nil {
				keys[w.Object] = map[string]bool{}
			}
			keys[w.Object][w.Key] = true
		}
	}
	out := make(gir.Program, len(p))
	for i, op := range p {
		switch v := op.(type) {
		case ir.If:
			out[i] = gir.Node{Origin: i, Kind: gir.If, Operand: uint32(v.Condition)}
		case ir.Else:
			out[i] = gir.Node{Origin: i, Kind: gir.Else}
		case ir.EndIf:
			out[i] = gir.Node{Origin: i, Kind: gir.EndIf}
		case ir.Try:
			out[i] = gir.Node{Origin: i, Kind: gir.Try, ID: uint32(v.Caught)}
		case ir.Catch:
			out[i] = gir.Node{Origin: i, Kind: gir.Catch}
		case ir.EndCatch:
			out[i] = gir.Node{Origin: i, Kind: gir.EndCatch}
		case ir.CaughtField:
			out[i] = gir.Node{Origin: i, Kind: gir.CaughtField, ID: uint32(v.ID), Operand: uint32(v.Caught), Text: v.Name}
		case ir.ReturnTry:
			out[i] = gir.Node{Origin: i, Kind: gir.ReturnTry, Operand: uint32(v.Caught)}
		case ir.Rethrow:
			out[i] = gir.Node{Origin: i, Kind: gir.Rethrow, Operand: uint32(v.Caught)}
		case ir.Raise:
			out[i] = gir.Node{Origin: i, Kind: gir.Raise, Text: v.Name, Stack: v.Stack, Operand: uint32(v.Message)}
		case ir.Slot:
			out[i] = gir.Node{Origin: i, Kind: gir.Slot, ID: uint32(v.ID), Operand: uint32(v.Initial)}
		case ir.Store:
			out[i] = gir.Node{Origin: i, Kind: gir.Store, Object: uint32(v.Slot), Operand: uint32(v.Value)}
		case ir.Load:
			out[i] = gir.Node{Origin: i, Kind: gir.Load, ID: uint32(v.ID), Object: uint32(v.Slot)}
		case ir.Loop:
			out[i] = gir.Node{Origin: i, Kind: gir.Loop}
		case ir.LoopCheck:
			out[i] = gir.Node{Origin: i, Kind: gir.LoopCheck, Operand: uint32(v.Condition)}
		case ir.LoopPost:
			out[i] = gir.Node{Origin: i, Kind: gir.LoopPost}
		case ir.EndLoop:
			out[i] = gir.Node{Origin: i, Kind: gir.EndLoop}
		case ir.Break:
			out[i] = gir.Node{Origin: i, Kind: gir.Break}
		case ir.Continue:
			out[i] = gir.Node{Origin: i, Kind: gir.Continue}
		case ir.Region:
			out[i] = gir.Node{Origin: i, Kind: gir.Region}
		case ir.Leave:
			out[i] = gir.Node{Origin: i, Kind: gir.Leave}
		case ir.EndRegion:
			out[i] = gir.Node{Origin: i, Kind: gir.EndRegion}
		case ir.Apply:
			out[i] = gir.Node{Origin: i, Kind: gir.RuntimeCall, ID: uint32(v.ID), Callee: string(v.Code), Text: v.Literal, Args: operands(v.Args)}
		case ir.Output:
			out[i] = gir.Node{Origin: i, Kind: gir.Display, Args: operands(v.Args)}
		case ir.NewObject:
			count := len(keys[v.ID])
			caps := repr.Capabilities{repr.Native: opt && count > 0 && count <= 2 && repr.ClosedStrings.Complete()}
			decision := repr.Choose(repr.Facts{Unknown: facts.Escaped[v.ID]}, caps)
			if decision.Storage == repr.Native {
				out[i] = gir.Node{Origin: i, Kind: gir.Record, ID: uint32(v.ID)}
				continue
			}
			if decision.Storage != repr.Dynamic || !repr.Baseline.Complete() {
				return nil, fmt.Errorf("operation %d: unsupported storage", i)
			}
			out[i] = gir.Node{Origin: i, Kind: gir.Allocate, ID: uint32(v.ID)}
		case ir.Get:
			out[i] = gir.Node{Origin: i, Kind: gir.Get, Object: uint32(v.Object), ID: uint32(v.ID), Text: v.Key}
		case ir.Set:
			out[i] = gir.Node{Origin: i, Kind: gir.Set, Object: uint32(v.Object), Operand: uint32(v.Value), Text: v.Key}
		case ir.String:
			out[i] = gir.Node{Origin: i, Kind: gir.Literal, ID: uint32(v.ID), Text: v.Text}
		case ir.LogLine:
			out[i] = gir.Node{Origin: i, Kind: gir.Print, Operand: uint32(v.Value)}
		}
	}
	return out, nil
}

func operands(ids []ir.ValueID) []uint32 {
	args := make([]uint32, len(ids))
	for i, id := range ids {
		args[i] = uint32(id)
	}
	return args
}
