// Package web serves the skillpath pages.
package web

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"skillpath/internal/agent"
	"skillpath/internal/catalog"
	"skillpath/internal/gap"
	"skillpath/internal/graph"
	"skillpath/internal/path"
	"skillpath/internal/profile"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server renders the local UI and stores one profile.
type Server struct {
	log        *slog.Logger
	tpl        *template.Template
	graph      *graph.Graph
	store      *profile.Store
	challenger agent.Challenger
}

// New parses the page template.
func New(log *slog.Logger, skills *graph.Graph, store *profile.Store, challenger agent.Challenger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	if skills == nil {
		return nil, fmt.Errorf("skill graph is nil")
	}
	if store == nil {
		return nil, fmt.Errorf("profile store is nil")
	}
	if challenger == nil {
		return nil, fmt.Errorf("agent is nil")
	}
	tpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{log: log, tpl: tpl, graph: skills, store: store, challenger: challenger}, nil
}

// Routes returns the service mux.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /profile", s.saveProfile)
	mux.HandleFunc("POST /profile/sample", s.loadSample)
	mux.HandleFunc("POST /profile/reset", s.resetProfile)
	mux.HandleFunc("POST /skills/add", s.addSkill)
	mux.HandleFunc("POST /skills/remove", s.removeSkill)
	mux.HandleFunc("POST /gap/add", s.addGapSkill)
	mux.HandleFunc("POST /gap/remove", s.removeGapSkill)
	mux.HandleFunc("POST /progress/done", s.markDone)
	mux.HandleFunc("POST /progress/undo", s.undoDone)
	mux.HandleFunc("POST /agent/challenge", s.challenge)
	mux.HandleFunc("POST /agent/fallback", s.challengeFallback)
	mux.HandleFunc("POST /agent/accept", s.acceptOrder)
	mux.HandleFunc("POST /agent/reset", s.resetOrder)
	return mux
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	data, err := s.page(r, takeFlash(w, r))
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

func (s *Server) saveProfile(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	current, _, err := s.store.Load()
	if err != nil {
		s.fail(w, "load profile", err)
		return
	}
	name := strings.TrimSpace(r.FormValue("display_name"))
	if name == "" {
		s.redirect(w, r, "Add a display name.")
		return
	}
	years, err := parseYears(r.FormValue("years_overall"))
	if err != nil {
		s.redirect(w, r, err.Error())
		return
	}
	goal, ok := catalog.ByID(r.FormValue("goal_id"))
	if !ok {
		s.redirect(w, r, "Pick a goal from the list.")
		return
	}
	current.DisplayName = name
	current.Experience = strings.TrimSpace(r.FormValue("experience"))
	current.YearsOverall = years
	current.SetGoal(goal.ID)
	if err := s.saveProfileState(current); err != nil {
		s.fail(w, "save profile", err)
		return
	}
	s.redirect(w, r, "Profile saved.")
}

func (s *Server) loadSample(w http.ResponseWriter, r *http.Request) {
	if err := s.saveProfileState(profile.Sample()); err != nil {
		s.fail(w, "save sample", err)
		return
	}
	s.redirect(w, r, "Loaded the demo profile. SQL is already known, so PostgreSQL is a shorter step, not a skipped one.")
}

func (s *Server) resetProfile(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Delete(); err != nil {
		s.fail(w, "delete profile", err)
		return
	}
	s.redirect(w, r, "Profile deleted.")
}

func (s *Server) addSkill(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, level, years, err := s.skillForm(r)
		if err != nil {
			return "", err
		}
		p.UpsertSkill(profile.Skill{ID: id, Level: level, Years: years})
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("Saved %s on the profile.", skill.Name), nil
	})
}

func (s *Server) removeSkill(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, err := s.skillID(r)
		if err != nil {
			return "", err
		}
		p.RemoveSkill(id)
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("Removed %s from the profile.", skill.Name), nil
	})
}

func (s *Server) addGapSkill(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, err := s.skillID(r)
		if err != nil {
			return "", err
		}
		goal, _ := catalog.ByID(p.GoalID)
		p.AddRequired(id, goal.SkillIDs)
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("Added %s to this goal.", skill.Name), nil
	})
}

func (s *Server) removeGapSkill(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, err := s.skillID(r)
		if err != nil {
			return "", err
		}
		goal, _ := catalog.ByID(p.GoalID)
		required := gap.Required(goal.SkillIDs, p.ExtraSkillIDs, p.RemovedSkillIDs)
		if !contains(required, id) {
			return "", inputError("That skill is not on this goal.")
		}
		p.RemoveRequired(id, goal.SkillIDs)
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("Removed %s from this goal.", skill.Name), nil
	})
}

func (s *Server) markDone(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, err := s.skillID(r)
		if err != nil {
			return "", err
		}
		if !contains(p.PathSkillIDs, id) {
			return "", inputError("That step is not on the current path.")
		}
		if !contains(p.DoneSkillIDs, id) {
			p.DoneSkillIDs = append(p.DoneSkillIDs, id)
		}
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("Marked %s done. Next: %s.", skill.Name, s.nextName(*p)), nil
	})
}

func (s *Server) challenge(w http.ResponseWriter, r *http.Request) {
	s.askAgent(w, r, "")
}

func (s *Server) challengeFallback(w http.ResponseWriter, r *http.Request) {
	s.askAgent(w, r, "timeout")
}

func (s *Server) askAgent(w http.ResponseWriter, r *http.Request, simulate string) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		if len(p.PathSkillIDs) == 0 {
			return "", inputError("There are no steps to reorder.")
		}
		result := s.challenger.Challenge(r.Context(), s.agentInput(*p, simulate))
		if result.Fallback {
			if err := s.useTaxonomy(p); err != nil {
				return "", err
			}
			s.log.Info("agent fallback", "attempts", result.Attempts, "reason", result.Reason)
		}
		p.Proposal = &profile.Proposal{
			Fallback: result.Fallback,
			Reason:   result.Reason,
			Attempts: result.Attempts,
			Stance:   result.Stance,
			Argument: result.Argument,
			Order:    result.Order,
		}
		if result.Fallback {
			return result.Reason, nil
		}
		return "The agent answered. Accept the order if you want the path to change.", nil
	})
}

func (s *Server) acceptOrder(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		if p.Proposal == nil || p.Proposal.Fallback || !agent.ValidOrder(p.Proposal.Order, p.PathSkillIDs) {
			return "", inputError("There is no usable agent order.")
		}
		p.PathSkillIDs = append([]int(nil), p.Proposal.Order...)
		p.OrderSource = "agent"
		return "Using the agent's order. Finished steps stay finished.", nil
	})
}

func (s *Server) resetOrder(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		if err := s.useTaxonomy(p); err != nil {
			return "", err
		}
		p.Proposal = nil
		return "Back to the taxonomy order.", nil
	})
}

func (s *Server) useTaxonomy(p *profile.Profile) error {
	goal, ok := catalog.ByID(p.GoalID)
	if !ok {
		return inputError("Pick a goal first.")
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
	p.PathSkillIDs = fresh
	p.OrderSource = "taxonomy"
	return nil
}

func (s *Server) undoDone(w http.ResponseWriter, r *http.Request) {
	s.edit(w, r, func(p *profile.Profile) (string, error) {
		id, err := s.skillID(r)
		if err != nil {
			return "", err
		}
		p.DoneSkillIDs = dropInt(p.DoneSkillIDs, id)
		skill, _ := s.graph.Get(id)
		return fmt.Sprintf("%s is pending again. Next: %s.", skill.Name, s.nextName(*p)), nil
	})
}

func (s *Server) edit(w http.ResponseWriter, r *http.Request, fn func(*profile.Profile) (string, error)) {
	if !s.parseForm(w, r) {
		return
	}
	current, ok, err := s.store.Load()
	if err != nil {
		s.fail(w, "load profile", err)
		return
	}
	if !ok {
		s.redirect(w, r, "Save a profile first.")
		return
	}
	msg, err := fn(&current)
	if err != nil {
		var bad inputError
		if errors.As(err, &bad) {
			s.redirect(w, r, bad.Error())
			return
		}
		s.fail(w, "edit profile", err)
		return
	}
	if err := s.saveProfileState(current); err != nil {
		s.fail(w, "save profile", err)
		return
	}
	s.redirect(w, r, msg)
}

func (s *Server) skillForm(r *http.Request) (int, string, float64, error) {
	id, err := s.skillID(r)
	if err != nil {
		return 0, "", 0, err
	}
	level := r.FormValue("level")
	if !profile.ValidLevel(level) {
		return 0, "", 0, inputError("Pick a level: beginner, intermediate, or advanced.")
	}
	years, err := parseYears(r.FormValue("years"))
	if err != nil {
		return 0, "", 0, err
	}
	return id, level, years, nil
}

func (s *Server) skillID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(r.FormValue("id")))
	if err != nil {
		return 0, inputError("Pick a skill from the list.")
	}
	if _, ok := s.graph.Get(id); !ok {
		return 0, inputError("That skill is not in the taxonomy.")
	}
	return id, nil
}

func (s *Server) parseForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		s.redirect(w, r, "Could not read that form.")
		return false
	}
	return true
}

func (s *Server) fail(w http.ResponseWriter, action string, err error) {
	s.log.Error(action, "err", err)
	http.Error(w, "could not update the profile", http.StatusInternalServerError)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request, flash string) {
	if flash != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "flash",
			Value:    url.QueryEscape(flash),
			Path:     "/",
			MaxAge:   60,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	http.Redirect(w, r, "/?page="+formPage(r), http.StatusSeeOther)
}

func knownPage(page string) string {
	switch page {
	case "gap", "path", "progress", "agent":
		return page
	default:
		return "profile"
	}
}

func formPage(r *http.Request) string {
	if r.Form == nil {
		return "profile"
	}
	return knownPage(r.Form.Get("page"))
}

func takeFlash(w http.ResponseWriter, r *http.Request) string {
	cookie, err := r.Cookie("flash")
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: "flash", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	msg, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return ""
	}
	return msg
}

type inputError string

func (e inputError) Error() string { return string(e) }

func parseYears(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, inputError("Enter years as a number.")
	}
	years, err := strconv.ParseFloat(raw, 64)
	if err != nil || years < 0 || years > 80 {
		return 0, inputError("Years must be a number from 0 to 80.")
	}
	return years, nil
}

func (s *Server) agentInput(p profile.Profile, simulate string) agent.Input {
	goal, _ := catalog.ByID(p.GoalID)
	in := agent.Input{Goal: goal.Name, Experience: p.Experience, Simulate: simulate}
	for _, skill := range p.Skills {
		node, ok := s.graph.Get(skill.ID)
		if !ok {
			continue
		}
		in.Known = append(in.Known, agent.KnownSkill{Name: node.Name, Level: skill.Level, Years: formatYears(skill.Years)})
	}
	for i, id := range p.PathSkillIDs {
		node, _ := s.graph.Get(id)
		parent := ""
		if parentNode, ok := s.graph.Parent(id); ok {
			parent = parentNode.Name
		}
		in.Skills = append(in.Skills, agent.Skill{ID: id, Name: node.Name, Parent: parent, Position: i + 1})
	}
	return in
}

func contains(ids []int, id int) bool {
	for _, existing := range ids {
		if existing == id {
			return true
		}
	}
	return false
}

func dropInt(ids []int, id int) []int {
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
