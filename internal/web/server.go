// Package web serves the skillpath pages.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"

	"skillpath/internal/catalog"
	"skillpath/internal/gap"
	"skillpath/internal/graph"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server renders the local UI.
type Server struct {
	log   *slog.Logger
	tpl   *template.Template
	graph *graph.Graph
}

// New parses the page template. The graph is the taxonomy from skills.json.
func New(log *slog.Logger, skills *graph.Graph) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	if skills == nil {
		return nil, fmt.Errorf("skill graph is nil")
	}
	tpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{log: log, tpl: tpl, graph: skills}, nil
}

// Routes returns the service mux.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /health", s.health)
	return mux
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	data, err := s.page(r)
	if err != nil {
		s.log.Error("build page", "err", err)
		http.Error(w, "could not build the page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := s.tpl.ExecuteTemplate(w, "page.html", data); err != nil {
		s.log.Error("render home", "err", err)
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

type pageData struct {
	Goals        []goalView
	Active       catalog.Goal
	Missing      []itemView
	Known        []itemView
	MissingCount int
	Notice       string
}

type goalView struct {
	ID      string
	Name    string
	Kind    catalog.Kind
	Summary string
	Active  bool
}

type itemView struct {
	ID   int
	Name string
	Note string
}

func (s *Server) page(r *http.Request) (pageData, error) {
	active, notice := selectedGoal(r.URL.Query().Get("goal"))
	report, err := gap.Analyze(s.graph, active, active.SkillIDs, nil)
	if err != nil {
		return pageData{}, err
	}
	data := pageData{
		Active:       active,
		Missing:      views(report.Missing),
		Known:        views(report.Known),
		MissingCount: len(report.Missing),
		Notice:       notice,
	}
	for _, goal := range catalog.Goals() {
		data.Goals = append(data.Goals, goalView{
			ID:      goal.ID,
			Name:    goal.Name,
			Kind:    goal.Kind,
			Summary: goal.Summary,
			Active:  goal.ID == active.ID,
		})
	}
	return data, nil
}

func selectedGoal(id string) (catalog.Goal, string) {
	if id == "" {
		return catalog.Goals()[0], ""
	}
	goal, ok := catalog.ByID(id)
	if !ok {
		return catalog.Goals()[0], "That goal is not in the catalog. Showing the Go service goal."
	}
	return goal, ""
}

func views(items []gap.Item) []itemView {
	out := make([]itemView, 0, len(items))
	for _, item := range items {
		out = append(out, itemView{ID: item.ID, Name: item.Name, Note: note(item)})
	}
	return out
}

func note(item gap.Item) string {
	if item.BuildsOn == "" {
		return "Root skill in the taxonomy. Nothing above it to skip."
	}
	if item.BuildsOnKnown {
		return fmt.Sprintf("You already know %s, the parent skill, so this step is shorter. It is still required.", item.BuildsOn)
	}
	if item.KnownAncestor != "" {
		return fmt.Sprintf("Builds on %s. You know %s, further up the tree.", item.BuildsOn, item.KnownAncestor)
	}
	return fmt.Sprintf("Builds on %s. That parent is not on the profile.", item.BuildsOn)
}
