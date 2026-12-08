package web

import (
	"fmt"
	"net/http"
	"strconv"

	"skillpath/internal/catalog"
	"skillpath/internal/gap"
	"skillpath/internal/graph"
	"skillpath/internal/path"
	"skillpath/internal/profile"
)

type pageData struct {
	HasProfile    bool
	Notice        string
	Profile       profileView
	Goals         []goalView
	Skills        []skillOption
	Missing       []itemView
	KnownRequired []itemView
	MissingCount  int
	Steps         []stepView
	Levels        []string
}

type stepView struct {
	Position int
	ID       int
	Name     string
	Because  string
	Note     string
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
	steps, err := learningSteps(s.graph, report.Missing)
	if err != nil {
		return pageData{}, err
	}
	data.Steps = steps
	for i := range data.Goals {
		data.Goals[i].Active = data.Goals[i].ID == goal.ID
	}
	return data, nil
}

func learningSteps(g *graph.Graph, missing []gap.Item) ([]stepView, error) {
	ids := make([]int, len(missing))
	notes := make(map[int]string, len(missing))
	for i, item := range missing {
		ids[i] = item.ID
		notes[item.ID] = note(item)
	}
	order, err := path.Order(g, ids)
	if err != nil {
		return nil, err
	}
	inPath := make(map[int]bool, len(order))
	for _, id := range order {
		inPath[id] = true
	}
	steps := make([]stepView, 0, len(order))
	for i, id := range order {
		skill, _ := g.Get(id)
		steps = append(steps, stepView{
			Position: i + 1,
			ID:       id,
			Name:     skill.Name,
			Because:  path.Because(g, id, inPath),
			Note:     notes[id],
		})
	}
	return steps, nil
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
