package analysis

import "github.com/yukkes/tsnative/internal/ir"

type ID = ir.ValueID
type Set map[ID]bool
type Edge struct{ To, From ID }
type Facts struct {
	Points           map[ID]Set
	Written, Escaped Set
}

// Analyze computes a conservative union over assignments, including cycles.
// Ordinary const aliases already share a single IR value.
func Analyze(p ir.Program, aliases []Edge, unknown []ID) Facts {
	f := Facts{map[ID]Set{}, Set{}, Set{}}
	for _, op := range p {
		if n, ok := op.(ir.NewObject); ok {
			f.Points[n.ID] = Set{n.ID: true}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, edge := range aliases {
			if f.Points[edge.To] == nil {
				f.Points[edge.To] = Set{}
			}
			for id := range f.Points[edge.From] {
				if !f.Points[edge.To][id] {
					f.Points[edge.To][id] = true
					changed = true
				}
			}
		}
	}
	children := map[ID][]ID{}
	for _, op := range p {
		if w, ok := op.(ir.Set); ok {
			for id := range f.Points[w.Object] {
				f.Written[id] = true
				for child := range f.Points[w.Value] {
					children[id] = append(children[id], child)
				}
			}
		}
	}
	var queue []ID
	for _, v := range unknown {
		for id := range f.Points[v] {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if f.Escaped[id] {
			continue
		}
		f.Escaped[id] = true
		f.Written[id] = true
		queue = append(queue, children[id]...)
	}
	return f
}

// ObserveKeys marks every allocation that can reach an enumerated parameter.
func (f Facts) ObserveKeys(params ...ID) Set {
	observed := Set{}
	for _, param := range params {
		for id := range f.Points[param] {
			observed[id] = true
		}
	}
	return observed
}
