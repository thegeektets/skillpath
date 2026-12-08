package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeListsCapabilities(t *testing.T) {
	srv := discardServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	body := rr.Body.String()
	for _, heading := range []string{"Skill profile", "Gap analysis", "Learning path", "Progress check", "Agent feature"} {
		if !strings.Contains(body, heading) {
			t.Fatalf("page missing %q", heading)
		}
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
	srv, err := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return srv
}
