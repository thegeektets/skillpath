package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillpath/internal/graph"
)

func TestHomeShowsTheGapForTheDefaultGoal(t *testing.T) {
	srv := discardServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, heading := range []string{"Skill profile", "Gap analysis", "Learning path", "Progress check", "Agent feature"} {
		if !strings.Contains(body, heading) {
			t.Fatalf("page missing %q", heading)
		}
	}
	if !strings.Contains(body, "PostgreSQL") || !strings.Contains(body, "Builds on SQL") {
		t.Fatal("gap did not show the PostgreSQL skill under SQL")
	}
}

func TestUnknownGoalFallsBack(t *testing.T) {
	srv := discardServer(t)
	req := httptest.NewRequest(http.MethodGet, "/?goal=nope", nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if !strings.Contains(rr.Body.String(), "not in the catalog") {
		t.Fatal("expected a notice for an unknown goal")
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

func discardServer(t *testing.T) *Server {
	t.Helper()
	skills, err := graph.Load(filepath.Join(moduleRoot(t), "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(slog.New(slog.NewTextHandler(io.Discard, nil)), skills)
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
