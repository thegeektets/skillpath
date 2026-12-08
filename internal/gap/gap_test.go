package gap

import (
	"os"
	"path/filepath"
	"testing"

	"skillpath/internal/catalog"
	"skillpath/internal/graph"
)

func TestRequiredKeepsAddedSkillsAndDropsRemovedOnes(t *testing.T) {
	got := Required([]int{7, 26, 33}, []int{9, 26}, []int{33})
	want := []int{7, 26, 9}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestKnownParentIsAHeadStartNotASkip(t *testing.T) {
	g := testGraph(t)
	goal := catalog.Goal{ID: "ui", Name: "UI", SkillIDs: []int{1, 2}}
	report, err := Analyze(g, goal, goal.SkillIDs, []Known{{ID: 1, Level: "intermediate", Years: 3}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Known) != 1 || report.Known[0].Name != "JavaScript" {
		t.Fatalf("known %+v", report.Known)
	}
	if len(report.Missing) != 1 {
		t.Fatalf("missing %+v", report.Missing)
	}
	ts := report.Missing[0]
	if ts.Name != "TypeScript" || !ts.BuildsOnKnown || ts.BuildsOn != "JavaScript" {
		t.Fatalf("typescript item %+v", ts)
	}
}

func TestMissingParentStaysAGapWhenTheChildIsRequired(t *testing.T) {
	g := testGraph(t)
	goal := catalog.Goal{ID: "db", Name: "DB", SkillIDs: []int{14}}
	report, err := Analyze(g, goal, []int{14}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Missing) != 1 || report.Missing[0].BuildsOn != "SQL" || report.Missing[0].BuildsOnKnown {
		t.Fatalf("item %+v", report.Missing)
	}
}

func testGraph(t *testing.T) *graph.Graph {
	t.Helper()
	path := filepath.Join(t.TempDir(), "skills.json")
	body := []byte(`[
		{"id":1,"name":"JavaScript","parent_id":null},
		{"id":2,"name":"TypeScript","parent_id":1},
		{"id":92,"name":"SQL","parent_id":null},
		{"id":14,"name":"PostgreSQL","parent_id":92}
	]`)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := graph.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
