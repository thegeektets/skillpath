// Package gap decides which required skills a person does not have yet.
package gap

import (
	"fmt"

	"skillpath/internal/catalog"
	"skillpath/internal/graph"
)

// Known is a skill already on the profile.
type Known struct {
	ID    int
	Level string
	Years float64
}

// Item is one required skill, either missing or already known.
type Item struct {
	ID            int
	Name          string
	Missing       bool
	Level         string
	Years         float64
	BuildsOn      string
	BuildsOnKnown bool
	KnownAncestor string
}

// Report is the gap for one goal.
type Report struct {
	Goal    catalog.Goal
	Missing []Item
	Known   []Item
}

// Required applies added and removed skill ids to a goal's starting list.
func Required(base, extra, removed []int) []int {
	skip := map[int]bool{}
	for _, id := range removed {
		skip[id] = true
	}
	seen := map[int]bool{}
	var out []int
	for _, id := range append(append([]int{}, base...), extra...) {
		if skip[id] || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// Analyze compares required skill ids with the profile. Every id must be in the tree.
func Analyze(g *graph.Graph, goal catalog.Goal, required []int, known []Known) (Report, error) {
	have := make(map[int]Known, len(known))
	for _, skill := range known {
		have[skill.ID] = skill
	}
	report := Report{Goal: goal}
	for _, id := range required {
		skill, ok := g.Get(id)
		if !ok {
			return Report{}, fmt.Errorf("required skill %d is not in the tree", id)
		}
		item := Item{ID: skill.ID, Name: skill.Name}
		if parent, ok := g.Parent(id); ok {
			item.BuildsOn = parent.Name
			if _, knownParent := have[parent.ID]; knownParent {
				item.BuildsOnKnown = true
				item.KnownAncestor = parent.Name
			} else {
				for _, ancestor := range g.Ancestors(id) {
					if _, ok := have[ancestor.ID]; ok {
						item.KnownAncestor = ancestor.Name
						break
					}
				}
			}
		}
		if profile, ok := have[id]; ok {
			item.Level = profile.Level
			item.Years = profile.Years
			report.Known = append(report.Known, item)
			continue
		}
		item.Missing = true
		report.Missing = append(report.Missing, item)
	}
	return report, nil
}
