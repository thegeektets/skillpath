// Package path orders missing skills using the taxonomy.
// A parent comes before its child when both are steps. Otherwise the order is the skill name.
package path

import (
	"fmt"
	"sort"

	"skillpath/internal/graph"
)

// Order returns a learning order for these skill ids.
func Order(g *graph.Graph, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	set := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := g.Get(id); !ok {
			return nil, fmt.Errorf("skill %d is not in the tree", id)
		}
		if _, exists := set[id]; exists {
			return nil, fmt.Errorf("skill %d is listed twice", id)
		}
		set[id] = struct{}{}
	}

	children := map[int][]int{}
	indegree := make(map[int]int, len(set))
	for id := range set {
		indegree[id] = 0
	}
	for id := range set {
		parent, ok := g.Parent(id)
		if !ok {
			continue
		}
		if _, inSet := set[parent.ID]; !inSet {
			continue
		}
		children[parent.ID] = append(children[parent.ID], id)
		indegree[id]++
	}

	ready := make([]int, 0, len(set))
	for id, degree := range indegree {
		if degree == 0 {
			ready = append(ready, id)
		}
	}
	sortIDs(g, ready)

	out := make([]int, 0, len(set))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		out = append(out, id)
		kids := append([]int(nil), children[id]...)
		sortIDs(g, kids)
		for _, kid := range kids {
			indegree[kid]--
			if indegree[kid] == 0 {
				ready = append(ready, kid)
				sortIDs(g, ready)
			}
		}
	}
	if len(out) != len(set) {
		seen := map[int]bool{}
		for _, id := range out {
			seen[id] = true
		}
		var rest []int
		for id := range set {
			if !seen[id] {
				rest = append(rest, id)
			}
		}
		sortIDs(g, rest)
		out = append(out, rest...)
	}
	return out, nil
}

// Because explains why a skill sits where it does. inPath is the set of step ids.
func Because(g *graph.Graph, id int, inPath map[int]bool) string {
	parent, ok := g.Parent(id)
	if !ok {
		return "No parent in the taxonomy, so it starts with the other root skills."
	}
	if inPath[parent.ID] {
		return fmt.Sprintf("After %s, its parent in the skill tree.", parent.Name)
	}
	return fmt.Sprintf("Builds on %s, which is not one of these steps.", parent.Name)
}

func sortIDs(g *graph.Graph, ids []int) {
	sort.Slice(ids, func(i, j int) bool {
		left, _ := g.Get(ids[i])
		right, _ := g.Get(ids[j])
		if left.Name == right.Name {
			return left.ID < right.ID
		}
		return left.Name < right.Name
	})
}
