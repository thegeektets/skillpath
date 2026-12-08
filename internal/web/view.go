package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"skillpath/internal/catalog"
	"skillpath/internal/gap"
	"skillpath/internal/path"
	"skillpath/internal/profile"
)

type pageData struct {
	Page          string
	HasProfile    bool
	Notice        string
	Profile       profileView
	Goals         []goalView
	Skills        []skillOption
	Missing       []itemView
	KnownRequired []itemView
	MissingCount  int
	Steps         []stepView
	Next          *stepView
	Change        *changeView
	Finished      bool
	OrderSource   string
	Proposal      *proposalView
	Levels        []string
}

type proposalView struct {
	Fallback bool
	Reason   string
	Attempts int
	Stance   string
	Argument string
	Same     bool
	Steps    []stepView
}

type stepView struct {
	Position int
	ID       int
	Name     string
	Because  string
	Note     string
	Status   string
}

type changeView struct {
	Added    string
	Removed  string
	KeptDone string
	Dropped  string
}

type profileView struct {
	DisplayName string
	Experience  string
	YearsLabel  string
	YearsValue  string
	GoalID      string
	GoalName    string
	GoalSummary string
	Skills      []skillView
}

type skillView struct {
	ID     int
	Name   string
	Level  string
	Years  string
	OnGoal bool
}

type goalView struct {
	ID      string
	Name    string
	Kind    catalog.Kind
	Summary string
	Active  bool
}

type skillOption struct {
	ID   int
	Name string
}

type itemView struct {
	ID   int
	Name string
	Note string
}

func (s *Server) page(r *http.Request, notice string) (pageData, error) {
	current, ok, err := s.store.Load()
	if err != nil {
		return pageData{}, err
	}
	data := pageData{
		Page:   knownPage(r.URL.Query().Get("page")),
		Notice: notice,
		Levels: []string{profile.LevelBeginner, profile.LevelIntermediate, profile.LevelAdvanced},
	}
	for _, skill := range s.graph.All() {
		data.Skills = append(data.Skills, skillOption{ID: skill.ID, Name: skill.Name})
	}
	for _, goal := range catalog.Goals() {
		data.Goals = append(data.Goals, goalView{
			ID: goal.ID, Name: goal.Name, Kind: goal.Kind, Summary: goal.Summary,
		})
	}
	if !ok {
		if len(data.Goals) > 0 {
			data.Goals[0].Active = true
		}
		return data, nil
	}

	goal, found := catalog.ByID(current.GoalID)
	if !found {
		goal = catalog.Goals()[0]
		current.SetGoal(goal.ID)
	}
	dirty, err := s.ensurePath(&current)
	if err != nil {
		return pageData{}, err
	}
	if !found || dirty {
		if err := s.store.Save(current); err != nil {
			return pageData{}, err
		}
	}
	required := gap.Required(goal.SkillIDs, current.ExtraSkillIDs, current.RemovedSkillIDs)
	report, err := gap.Analyze(s.graph, goal, required, current.Known())
	if err != nil {
		return pageData{}, err
	}
	onGoal := map[int]bool{}
	for _, id := range required {
		onGoal[id] = true
	}
	data.HasProfile = true
	data.Profile = profileView{
		DisplayName: current.DisplayName,
		Experience:  current.Experience,
		YearsLabel:  formatYears(current.YearsOverall),
		YearsValue:  strconv.FormatFloat(current.YearsOverall, 'f', -1, 64),
		GoalID:      goal.ID,
		GoalName:    goal.Name,
		GoalSummary: goal.Summary,
	}
	for _, skill := range current.Skills {
		name := fmt.Sprintf("Skill %d", skill.ID)
		if node, found := s.graph.Get(skill.ID); found {
			name = node.Name
		}
		data.Profile.Skills = append(data.Profile.Skills, skillView{
			ID: skill.ID, Name: name, Level: skill.Level,
			Years: formatYears(skill.Years), OnGoal: onGoal[skill.ID],
		})
	}
	data.Missing = itemViews(report.Missing)
	data.KnownRequired = itemViews(report.Known)
	data.MissingCount = len(report.Missing)
	data.Steps = s.learningSteps(current, report.Missing)
	for i := range data.Steps {
		if data.Steps[i].Status == "pending" {
			step := data.Steps[i]
			data.Next = &step
			break
		}
	}
	data.Finished = data.Next == nil
	data.Change = s.changeView(current.LastChange)
	data.OrderSource = current.OrderSource
	data.Proposal = s.proposalView(current)
	for i := range data.Goals {
		data.Goals[i].Active = data.Goals[i].ID == goal.ID
	}
	return data, nil
}

func (s *Server) learningSteps(p profile.Profile, missing []gap.Item) []stepView {
	notes := make(map[int]string, len(missing))
	for _, item := range missing {
		notes[item.ID] = note(item)
	}
	done := map[int]bool{}
	for _, id := range p.DoneSkillIDs {
		done[id] = true
	}
	inPath := map[int]bool{}
	for _, id := range p.PathSkillIDs {
		inPath[id] = true
	}
	steps := make([]stepView, 0, len(p.PathSkillIDs))
	for i, id := range p.PathSkillIDs {
		skill, _ := s.graph.Get(id)
		status := "pending"
		if done[id] {
			status = "done"
		}
		steps = append(steps, stepView{
			Position: i + 1,
			ID:       id,
			Name:     skill.Name,
			Because:  path.Because(s.graph, id, inPath),
			Note:     notes[id],
			Status:   status,
		})
	}
	return steps
}

func (s *Server) proposalView(p profile.Profile) *proposalView {
	if p.Proposal == nil {
		return nil
	}
	view := &proposalView{
		Fallback: p.Proposal.Fallback,
		Reason:   p.Proposal.Reason,
		Attempts: p.Proposal.Attempts,
		Stance:   p.Proposal.Stance,
		Argument: p.Proposal.Argument,
		Same:     equalInts(p.Proposal.Order, p.PathSkillIDs),
	}
	for i, id := range p.Proposal.Order {
		name := fmt.Sprintf("#%d", id)
		if skill, ok := s.graph.Get(id); ok {
			name = skill.Name
		}
		view.Steps = append(view.Steps, stepView{Position: i + 1, ID: id, Name: name})
	}
	return view
}

func (s *Server) changeView(change *profile.PathChange) *changeView {
	if change == nil {
		return nil
	}
	return &changeView{
		Added:    s.skillNames(change.Added),
		Removed:  s.skillNames(change.Removed),
		KeptDone: s.skillNames(change.KeptDone),
		Dropped:  s.skillNames(change.DroppedDone),
	}
}

func (s *Server) skillNames(ids []int) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		skill, ok := s.graph.Get(id)
		if !ok {
			names = append(names, fmt.Sprintf("#%d", id))
			continue
		}
		names = append(names, skill.Name)
	}
	return strings.Join(names, ", ")
}

func itemViews(items []gap.Item) []itemView {
	out := make([]itemView, 0, len(items))
	for _, item := range items {
		out = append(out, itemView{ID: item.ID, Name: item.Name, Note: note(item)})
	}
	return out
}

func note(item gap.Item) string {
	tree := "Root skill in the taxonomy."
	switch {
	case item.BuildsOn != "" && item.BuildsOnKnown:
		tree = fmt.Sprintf("You already know %s, the parent skill, so this step is shorter. It is still required.", item.BuildsOn)
	case item.BuildsOn != "" && item.KnownAncestor != "":
		tree = fmt.Sprintf("Builds on %s. You know %s, further up the tree.", item.BuildsOn, item.KnownAncestor)
	case item.BuildsOn != "":
		tree = fmt.Sprintf("Builds on %s. That parent is not on the profile.", item.BuildsOn)
	}
	if item.Missing {
		return tree
	}
	return fmt.Sprintf("On the profile at %s, %s. %s", item.Level, formatYears(item.Years), tree)
}

func formatYears(years float64) string {
	text := strconv.FormatFloat(years, 'f', -1, 64)
	if years == 1 {
		return text + " year"
	}
	return text + " years"
}
