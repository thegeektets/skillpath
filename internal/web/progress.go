package web

import (
	"fmt"

	"skillpath/internal/catalog"
	"skillpath/internal/gap"
	"skillpath/internal/path"
	"skillpath/internal/profile"
)

func (s *Server) saveProfileState(p profile.Profile) error {
	if err := s.syncPath(&p); err != nil {
		return err
	}
	return s.store.Save(p)
}

func (s *Server) ensurePath(p *profile.Profile) (bool, error) {
	beforeOrder := append([]int(nil), p.PathSkillIDs...)
	beforeDone := append([]int(nil), p.DoneSkillIDs...)
	beforeChange := p.LastChange
	if err := s.syncPath(p); err != nil {
		return false, err
	}
	dirty := !equalInts(beforeOrder, p.PathSkillIDs) || !equalInts(beforeDone, p.DoneSkillIDs) || beforeChange != p.LastChange
	return dirty, nil
}

func (s *Server) syncPath(p *profile.Profile) error {
	goal, ok := catalog.ByID(p.GoalID)
	if !ok {
		return fmt.Errorf("unknown goal %s", p.GoalID)
	}
	required := gap.Required(goal.SkillIDs, p.ExtraSkillIDs, p.RemovedSkillIDs)
	report, err := gap.Analyze(s.graph, goal, required, p.Known())
	if err != nil {
		return err
	}
	missing := make([]int, len(report.Missing))
	for i, item := range report.Missing {
		missing[i] = item.ID
	}
	fresh, err := path.Order(s.graph, missing)
	if err != nil {
		return err
	}
	change := path.Reconcile(p.PathSkillIDs, fresh, p.DoneSkillIDs)
	p.PathSkillIDs = change.Order
	p.DoneSkillIDs = change.Done
	if p.OrderSource == "" {
		p.OrderSource = "taxonomy"
	}
	if change.Changed {
		p.LastChange = &profile.PathChange{
			Added:       change.Added,
			Removed:     change.Removed,
			KeptDone:    change.KeptDone,
			DroppedDone: change.DroppedDone,
		}
		p.OrderSource = "taxonomy"
		p.Proposal = nil
	}
	return nil
}

func (s *Server) nextName(p profile.Profile) string {
	done := map[int]bool{}
	for _, id := range p.DoneSkillIDs {
		done[id] = true
	}
	for _, id := range p.PathSkillIDs {
		if done[id] {
			continue
		}
		skill, ok := s.graph.Get(id)
		if !ok {
			continue
		}
		return skill.Name
	}
	return "nothing. This path is finished"
}

func equalInts(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
