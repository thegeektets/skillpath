// Package profile stores one learner: skills, levels, experience, and a goal.
package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"skillpath/internal/gap"
)

const (
	LevelBeginner     = "beginner"
	LevelIntermediate = "intermediate"
	LevelAdvanced     = "advanced"
)

// Skill is one skill the learner already has.
type Skill struct {
	ID    int     `json:"id"`
	Level string  `json:"level"`
	Years float64 `json:"years"`
}

// PathChange records how the learning path moved while some steps were already done.
type PathChange struct {
	Added       []int `json:"added,omitempty"`
	Removed     []int `json:"removed,omitempty"`
	KeptDone    []int `json:"kept_done,omitempty"`
	DroppedDone []int `json:"dropped_done,omitempty"`
}

// Proposal is the latest LLM attempt to reorder the path.
type Proposal struct {
	Fallback bool   `json:"fallback"`
	Reason   string `json:"reason,omitempty"`
	Attempts int    `json:"attempts"`
	Stance   string `json:"stance,omitempty"`
	Argument string `json:"argument,omitempty"`
	Order    []int  `json:"order,omitempty"`
}

// Profile is the saved learner. A missing file means nobody is stored yet.
type Profile struct {
	DisplayName     string      `json:"display_name"`
	Experience      string      `json:"experience"`
	YearsOverall    float64     `json:"years_overall"`
	GoalID          string      `json:"goal_id"`
	ExtraSkillIDs   []int       `json:"extra_skill_ids,omitempty"`
	RemovedSkillIDs []int       `json:"removed_skill_ids,omitempty"`
	Skills          []Skill     `json:"skills"`
	DoneSkillIDs    []int       `json:"done_skill_ids,omitempty"`
	PathSkillIDs    []int       `json:"path_skill_ids,omitempty"`
	OrderSource     string      `json:"order_source,omitempty"`
	LastChange      *PathChange `json:"last_change,omitempty"`
	Proposal        *Proposal   `json:"proposal,omitempty"`
}

// ValidLevel reports whether the level is one of the three stored values.
func ValidLevel(level string) bool {
	switch level {
	case LevelBeginner, LevelIntermediate, LevelAdvanced:
		return true
	default:
		return false
	}
}

// Sample is a fictional profile for the local demo. It is not a real person.
func Sample() Profile {
	return Profile{
		DisplayName:  "Demo",
		Experience:   "Builds web APIs in Python and wants to ship a small Go service.",
		YearsOverall: 4,
		GoalID:       "go-service",
		Skills: []Skill{
			{ID: 75, Level: LevelIntermediate, Years: 4},
			{ID: 92, Level: LevelBeginner, Years: 1},
			{ID: 233, Level: LevelAdvanced, Years: 4},
			{ID: 7, Level: LevelBeginner, Years: 1},
		},
	}
}

// Known converts stored skills into the form gap analysis expects.
func (p Profile) Known() []gap.Known {
	out := make([]gap.Known, 0, len(p.Skills))
	for _, skill := range p.Skills {
		out = append(out, gap.Known{ID: skill.ID, Level: skill.Level, Years: skill.Years})
	}
	return out
}

// UpsertSkill adds a skill or replaces its level and years.
func (p *Profile) UpsertSkill(skill Skill) {
	for i := range p.Skills {
		if p.Skills[i].ID == skill.ID {
			p.Skills[i] = skill
			return
		}
	}
	p.Skills = append(p.Skills, skill)
}

// RemoveSkill drops a skill from the profile.
func (p *Profile) RemoveSkill(id int) {
	next := p.Skills[:0]
	for _, skill := range p.Skills {
		if skill.ID != id {
			next = append(next, skill)
		}
	}
	p.Skills = next
}

// AddRequired puts a skill back on the goal, or adds it when the catalog does not list it.
func (p *Profile) AddRequired(id int, base []int) {
	p.RemovedSkillIDs = dropID(p.RemovedSkillIDs, id)
	if contains(base, id) || contains(p.ExtraSkillIDs, id) {
		return
	}
	p.ExtraSkillIDs = append(p.ExtraSkillIDs, id)
}

// RemoveRequired drops a catalog skill into the removed list, or drops an extra skill.
func (p *Profile) RemoveRequired(id int, base []int) {
	if contains(p.ExtraSkillIDs, id) {
		p.ExtraSkillIDs = dropID(p.ExtraSkillIDs, id)
		return
	}
	if contains(base, id) && !contains(p.RemovedSkillIDs, id) {
		p.RemovedSkillIDs = append(p.RemovedSkillIDs, id)
	}
}

// SetGoal switches the target and clears skill edits that belonged to the previous goal.
func (p *Profile) SetGoal(id string) {
	if p.GoalID == id {
		return
	}
	p.GoalID = id
	p.ExtraSkillIDs = nil
	p.RemovedSkillIDs = nil
}

func contains(ids []int, id int) bool {
	for _, existing := range ids {
		if existing == id {
			return true
		}
	}
	return false
}

func dropID(ids []int, id int) []int {
	next := make([]int, 0, len(ids))
	for _, existing := range ids {
		if existing != id {
			next = append(next, existing)
		}
	}
	if len(next) == 0 {
		return nil
	}
	return next
}

// Store is a JSON file guarded by a mutex. Writes are atomic.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore saves profiles at path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load reads the profile. The bool is false when the file is not there yet.
func (s *Store) Load() (Profile, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, fmt.Errorf("read profile: %w", err)
	}
	var profile Profile
	if err := json.Unmarshal(body, &profile); err != nil {
		return Profile{}, false, fmt.Errorf("parse profile: %w", err)
	}
	return profile, true, nil
}

// Save writes the profile atomically.
func (s *Store) Save(profile Profile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("make data dir: %w", err)
	}
	body, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile: %w", err)
	}
	body = append(body, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace profile: %w", err)
	}
	return nil
}

// Delete removes the stored profile.
func (s *Store) Delete() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	return nil
}
