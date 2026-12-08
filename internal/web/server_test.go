package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"context"

	"skillpath/internal/agent"
	"skillpath/internal/graph"
	"skillpath/internal/profile"
)

func TestEmptyHomeAsksForAProfile(t *testing.T) {
	srv := discardServer(t)
	body := get(t, srv, "/")
	for _, heading := range []string{"Skill profile", "Gap analysis", "Learning path", "Progress check", "Agent feature"} {
		if !strings.Contains(body, heading) {
			t.Fatalf("page missing %q", heading)
		}
	}
	if !strings.Contains(body, "Save a profile") {
		t.Fatal("expected the empty profile form")
	}
	if strings.Contains(body, `data-missing=`) {
		t.Fatal("gap should wait for a profile")
	}
	if !strings.Contains(body, `placeholder="Your name"`) || !strings.Contains(body, "Choose a goal") {
		t.Fatal("empty form should show placeholders")
	}
	if strings.Contains(body, `value="Demo"`) || strings.Contains(body, `selected>Go service`) {
		t.Fatal("startup should not fill the form")
	}
}

func TestSectionsOpenOneAtATime(t *testing.T) {
	srv := discardServer(t)
	body := get(t, srv, "/?page=gap")
	if !strings.Contains(body, `data-page="gap"`) {
		t.Fatal("gap tab not selected")
	}
	if !strings.Contains(body, "Skill profile") || !strings.Contains(body, "Agent feature") {
		t.Fatal("the other sections should stay in the document")
	}
	body = postThenGet(t, srv, "/profile/sample", url.Values{"page": {"progress"}})
	if !strings.Contains(body, `data-page="progress"`) {
		t.Fatal("a form should return to the section it came from")
	}
}

func TestSampleProfileShowsTheSQLHeadStart(t *testing.T) {
	srv := discardServer(t)
	body := postThenGet(t, srv, "/profile/sample", nil)
	if !strings.Contains(body, "You already know SQL") {
		t.Fatal("PostgreSQL should mention the known SQL parent")
	}
	if !strings.Contains(body, `data-missing="14"`) {
		t.Fatal("PostgreSQL should still be missing")
	}
	if !strings.Contains(body, `data-known="92"`) {
		t.Fatal("SQL should be covered")
	}
	if !strings.Contains(body, "intermediate, 4 years") {
		t.Fatal("profile should show the Python level")
	}
}

func TestRemoveAndAddGoalSkills(t *testing.T) {
	srv := discardServer(t)
	postThenGet(t, srv, "/profile/sample", nil)
	body := postThenGet(t, srv, "/gap/remove", url.Values{"id": {"13"}})
	if strings.Contains(body, `data-missing="13"`) {
		t.Fatal("Docker should leave the gap")
	}
	body = postThenGet(t, srv, "/gap/add", url.Values{"id": {"19"}})
	if !strings.Contains(body, `data-missing="19"`) {
		t.Fatal("Redis should join the gap")
	}
}

func TestLearningPathPutsAPIBeforeREST(t *testing.T) {
	srv := discardServer(t)
	body := postThenGet(t, srv, "/profile/sample", nil)
	api := strings.Index(body, `data-step="221"`)
	rest := strings.Index(body, `data-step="377"`)
	if api < 0 || rest < api {
		t.Fatalf("api at %d, REST API at %d", api, rest)
	}
	if !strings.Contains(body, "After API, its parent in the skill tree.") {
		t.Fatal("path did not explain the parent link")
	}
}

func TestProgressSurvivesAPathChange(t *testing.T) {
	srv := discardServer(t)
	postThenGet(t, srv, "/profile/sample", nil)
	body := postThenGet(t, srv, "/progress/done", url.Values{"id": {"221"}})
	if !strings.Contains(body, `data-done="221"`) {
		t.Fatal("API should be marked done")
	}
	if !strings.Contains(body, `data-next="Docker"`) {
		t.Fatal("Docker should be next")
	}
	body = postThenGet(t, srv, "/gap/remove", url.Values{"id": {"13"}})
	if !strings.Contains(body, `data-change="1"`) || !strings.Contains(body, "Removed") || !strings.Contains(body, "Docker") {
		t.Fatal("expected Docker to leave the path")
	}
	if strings.Contains(body, `data-step="13"`) {
		t.Fatal("Docker should not still be a step")
	}
	if !strings.Contains(body, `data-done="221"`) || !strings.Contains(body, "Still done") {
		t.Fatal("API should stay done")
	}
	if !strings.Contains(body, `data-next="Golang"`) {
		t.Fatal("Golang should be next after Docker leaves")
	}
}

func TestAgentReorderAndFallback(t *testing.T) {
	srv := discardServer(t)
	postThenGet(t, srv, "/profile/sample", nil)
	srv.challenger = reverseAgent{}
	body := postThenGet(t, srv, "/agent/challenge", nil)
	if !strings.Contains(body, `data-agent="disagree"`) || !strings.Contains(body, "Start from the database end.") {
		t.Fatal("expected the agent's argument")
	}
	body = postThenGet(t, srv, "/agent/accept", nil)
	rest := strings.Index(body, `data-step="377"`)
	api := strings.Index(body, `data-step="221"`)
	if rest < 0 || api < 0 || rest > api {
		t.Fatalf("REST at %d, API at %d", rest, api)
	}
	if !strings.Contains(body, "This order came from the agent") {
		t.Fatal("path should show the agent as the source")
	}

	body = postThenGet(t, srv, "/agent/fallback", nil)
	if !strings.Contains(body, `data-agent="fallback"`) || !strings.Contains(body, "simulated") {
		t.Fatal("expected the visible timeout fallback")
	}
	rest = strings.Index(body, `data-step="377"`)
	api = strings.Index(body, `data-step="221"`)
	if api < 0 || rest < 0 || api > rest {
		t.Fatal("a failed call should restore the taxonomy order")
	}
}

type reverseAgent struct{}

func (reverseAgent) Challenge(_ context.Context, in agent.Input) agent.Result {
	if in.Simulate == "timeout" {
		return agent.Result{Fallback: true, Attempts: 2, Reason: "The LLM call timed out after 2 attempts (12s each, simulated). Showing the taxonomy order."}
	}
	order := make([]int, len(in.Skills))
	for i, skill := range in.Skills {
		order[len(order)-1-i] = skill.ID
	}
	return agent.Result{Stance: "disagree", Argument: "Start from the database end.", Order: order, Attempts: 1}
}

func TestRejectsABlankProfile(t *testing.T) {
	srv := discardServer(t)
	body := postThenGet(t, srv, "/profile", url.Values{
		"display_name":  {""},
		"years_overall": {"1"},
		"goal_id":       {"go-service"},
	})
	if !strings.Contains(body, "Add a display name") {
		t.Fatal(body)
	}
}

func TestHealth(t *testing.T) {
	srv := discardServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
}

func get(t *testing.T, srv *Server, path string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s status %d", path, rr.Code)
	}
	return rr.Body.String()
}

func postThenGet(t *testing.T, srv *Server, path string, form url.Values) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("POST %s status %d body %s", path, rr.Code, rr.Body.String())
	}
	next := httptest.NewRequest(http.MethodGet, rr.Header().Get("Location"), nil)
	for _, cookie := range rr.Result().Cookies() {
		next.AddCookie(cookie)
	}
	rr = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, next)
	if rr.Code != http.StatusOK {
		t.Fatalf("follow status %d", rr.Code)
	}
	return rr.Body.String()
}

func discardServer(t *testing.T) *Server {
	t.Helper()
	skills, err := graph.Load(filepath.Join(moduleRoot(t), "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	store := profile.NewStore(filepath.Join(t.TempDir(), "profile.json"))
	srv, err := New(slog.New(slog.NewTextHandler(io.Discard, nil)), skills, store, &agent.Client{})
	if err != nil {
		t.Fatal(err)
	}
	return srv
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
