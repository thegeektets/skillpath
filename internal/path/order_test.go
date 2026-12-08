package path

import (
	"os"
	"path/filepath"
	"testing"

	"skillpath/internal/graph"
)

func TestParentsComeBeforeChildren(t *testing.T) {
	g := testGraph(t)
	got, err := Order(g, []int{49, 14, 233, 92, 13, 33, 7})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Docker", "Git", "JavaScript", "Node.js", "Express.js", "SQL", "PostgreSQL"}
	if len(got) != len(want) {
		t.Fatalf("len %d", len(got))
	}
	for i, id := range got {
		skill, _ := g.Get(id)
		if skill.Name != want[i] {
			t.Fatalf("position %d = %s, want %s (full %v)", i, skill.Name, want[i], names(g, got))
		}
	}
	set := map[int]bool{}
	for _, id := range got {
		set[id] = true
	}
	express, _ := g.Get(49)
	if Because(g, express.ID, set) != "After Node.js, its parent in the skill tree." {
		t.Fatal(Because(g, express.ID, set))
	}
}

func TestParentOutsideThePathDoesNotBlock(t *testing.T) {
	g := testGraph(t)
	got, err := Order(g, []int{14})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != 14 {
		t.Fatalf("%v", got)
	}
	if Because(g, 14, map[int]bool{14: true}) != "Builds on SQL, which is not one of these steps." {
		t.Fatal(Because(g, 14, map[int]bool{14: true}))
	}
}

func TestUnknownSkill(t *testing.T) {
	g := testGraph(t)
	if _, err := Order(g, []int{999}); err == nil {
		t.Fatal("expected an error")
	}
}

func names(g *graph.Graph, ids []int) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		skill, _ := g.Get(id)
		out[i] = skill.Name
	}
	return out
}

func testGraph(t *testing.T) *graph.Graph {
	t.Helper()
	path := filepath.Join(t.TempDir(), "skills.json")
	body := []byte(`[
		{"id":7,"name":"JavaScript","parent_id":null},
		{"id":33,"name":"Node.js","parent_id":7},
		{"id":49,"name":"Express.js","parent_id":33},
		{"id":92,"name":"SQL","parent_id":null},
		{"id":14,"name":"PostgreSQL","parent_id":92},
		{"id":13,"name":"Docker","parent_id":null},
		{"id":233,"name":"Git","parent_id":null}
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
