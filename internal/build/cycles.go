package build

import (
	"maps"
	"slices"
)

type Group struct {
	Modules []string
	Imports []int
}

// Packages uses Tarjan's algorithm to emit dependency groups before users.
// This determines packaging only. It does not execute module initializers.
func Packages(graph map[string][]string) []Group {
	index, low, group := map[string]int{}, map[string]int{}, map[string]int{}
	var stack []string
	var groups []Group
	var visit func(string)
	visit = func(v string) {
		n := len(index) + 1
		index[v], low[v] = n, n
		stack = append(stack, v)
		for _, w := range slices.Sorted(slices.Values(graph[v])) {
			if index[w] == 0 {
				visit(w)
				low[v] = min(low[v], low[w])
			} else if _, done := group[w]; !done {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] != index[v] {
			return
		}
		var g Group
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			g.Modules = append(g.Modules, w)
			group[w] = len(groups)
			if w == v {
				break
			}
		}
		slices.Sort(g.Modules)
		deps := map[int]bool{}
		for _, w := range g.Modules {
			for _, u := range graph[w] {
				if group[u] != len(groups) {
					deps[group[u]] = true
				}
			}
		}
		g.Imports = slices.Sorted(maps.Keys(deps))
		groups = append(groups, g)
	}
	for _, v := range slices.Sorted(maps.Keys(graph)) {
		if index[v] == 0 {
			visit(v)
		}
	}
	return groups
}
