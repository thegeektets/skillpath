package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"skillpath/internal/graph"
)

func TestGoalsUseRealSkillIDs(t *testing.T) {
	g, err := graph.Load(filepath.Join(moduleRoot(t), "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(g); err != nil {
		t.Fatal(err)
	}
	goal, ok := ByID("go-service")
	if !ok {
		t.Fatal("missing go-service goal")
	}
	if goal.Kind != KindStack {
		t.Fatalf("kind %s", goal.Kind)
	}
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
