// Package catalog is the hand-written map from a goal to skill ids in the taxonomy.
package catalog

import (
	"fmt"

	"skillpath/internal/graph"
)

// Kind says whether the goal is a role, a project, or a new stack.
type Kind string

const (
	KindRole    Kind = "role"
	KindProject Kind = "project"
	KindStack   Kind = "stack"
)

// Goal is one target a learner can pick. SkillIDs are the skills that goal needs.
type Goal struct {
	ID       string
	Kind     Kind
	Name     string
	Summary  string
	SkillIDs []int
}

// Goals returns the built-in targets. Ids are checked against the tree at startup.
func Goals() []Goal {
	return []Goal{
		{
			ID:       "go-service",
			Kind:     KindStack,
			Name:     "Go service",
			Summary:  "Build a small HTTP service in Go, with a SQL database.",
			SkillIDs: []int{52, 221, 377, 92, 14, 13, 233, 204},
		},
		{
			ID:       "node-api",
			Kind:     KindRole,
			Name:     "Node.js API developer",
			Summary:  "Build HTTP APIs on Node.js.",
			SkillIDs: []int{7, 26, 33, 49, 221, 377, 92, 14, 233, 13},
		},
		{
			ID:       "react-ui",
			Kind:     KindProject,
			Name:     "React interface",
			Summary:  "Build a React interface on top of JavaScript.",
			SkillIDs: []int{21, 22, 129, 7, 26, 9, 33, 113, 233},
		},
		{
			ID:       "django-app",
			Kind:     KindProject,
			Name:     "Django application",
			Summary:  "Build a Python web application with Django.",
			SkillIDs: []int{75, 57, 92, 14, 21, 22, 233, 13},
		},
		{
			ID:       "data-analyst",
			Kind:     KindRole,
			Name:     "Data analyst",
			Summary:  "Analyze data with SQL, Python, and a reporting tool.",
			SkillIDs: []int{92, 14, 75, 173, 167, 315, 454},
		},
		{
			ID:       "browser-tests",
			Kind:     KindProject,
			Name:     "Browser test suite",
			Summary:  "Automate end-to-end checks in a browser.",
			SkillIDs: []int{386, 414, 521, 7, 74, 233},
		},
		{
			ID:       "cloud-platform",
			Kind:     KindRole,
			Name:     "Cloud platform",
			Summary:  "Run services in containers on AWS.",
			SkillIDs: []int{177, 204, 97, 13, 88, 152, 17, 233, 1183},
		},
		{
			ID:       "ai-feature",
			Kind:     KindProject,
			Name:     "AI feature",
			Summary:  "Add a retrieval-backed assistant to a Python app.",
			SkillIDs: []int{75, 1336, 1574, 559, 558, 1319, 612},
		},
	}
}

// ByID finds a goal by its id.
func ByID(id string) (Goal, bool) {
	for _, goal := range Goals() {
		if goal.ID == id {
			return goal, true
		}
	}
	return Goal{}, false
}

// Validate fails if a goal points at a skill that is not in the tree.
func Validate(g *graph.Graph) error {
	seen := map[string]bool{}
	for _, goal := range Goals() {
		if goal.ID == "" || goal.Name == "" {
			return fmt.Errorf("a goal is missing an id or a name")
		}
		if seen[goal.ID] {
			return fmt.Errorf("duplicate goal id %s", goal.ID)
		}
		seen[goal.ID] = true
		if len(goal.SkillIDs) == 0 {
			return fmt.Errorf("goal %s has no skills", goal.ID)
		}
		ids := map[int]bool{}
		for _, id := range goal.SkillIDs {
			if ids[id] {
				return fmt.Errorf("goal %s lists skill %d twice", goal.ID, id)
			}
			ids[id] = true
			if _, ok := g.Get(id); !ok {
				return fmt.Errorf("goal %s skill %d is not in the tree", goal.ID, id)
			}
		}
	}
	return nil
}
