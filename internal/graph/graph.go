// Package graph reads the skill taxonomy. Parent links are categories, not prerequisites.
package graph

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// Skill is one node from skills.json.
type Skill struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

// Graph is the taxonomy indexed by id.
type Graph struct {
	byID  map[int]Skill
	order []int
}

// Load reads the flat skill list and checks that every parent exists.
func Load(path string) (*Graph, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read skills: %w", err)
	}
	var skills []Skill
	if err := json.Unmarshal(body, &skills); err != nil {
		return nil, fmt.Errorf("parse skills: %w", err)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("skill file is empty")
	}

	g := &Graph{byID: make(map[int]Skill, len(skills))}
	for _, skill := range skills {
		if skill.Name == "" {
			return nil, fmt.Errorf("skill %d has no name", skill.ID)
		}
		if _, exists := g.byID[skill.ID]; exists {
			return nil, fmt.Errorf("duplicate skill id %d", skill.ID)
		}
		g.byID[skill.ID] = skill
		g.order = append(g.order, skill.ID)
	}
	for _, skill := range skills {
		if skill.ParentID == nil {
			continue
		}
		if _, ok := g.byID[*skill.ParentID]; !ok {
			return nil, fmt.Errorf("skill %d parent %d is not in the tree", skill.ID, *skill.ParentID)
		}
	}
	return g, nil
}

// Get returns the skill with this id.
func (g *Graph) Get(id int) (Skill, bool) {
	skill, ok := g.byID[id]
	return skill, ok
}

// Len returns how many skills were loaded.
func (g *Graph) Len() int { return len(g.byID) }

// All returns every skill, sorted by name.
func (g *Graph) All() []Skill {
	out := make([]Skill, 0, len(g.order))
	for _, id := range g.order {
		out = append(out, g.byID[id])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Parent returns the immediate parent, if this skill has one.
func (g *Graph) Parent(id int) (Skill, bool) {
	skill, ok := g.byID[id]
	if !ok || skill.ParentID == nil {
		return Skill{}, false
	}
	parent, ok := g.byID[*skill.ParentID]
	return parent, ok
}

// Ancestors walks parent links from nearest to furthest and stops on a cycle.
func (g *Graph) Ancestors(id int) []Skill {
	var out []Skill
	seen := map[int]bool{id: true}
	current := id
	for {
		parent, ok := g.Parent(current)
		if !ok || seen[parent.ID] {
			return out
		}
		seen[parent.ID] = true
		out = append(out, parent)
		current = parent.ID
	}
}
