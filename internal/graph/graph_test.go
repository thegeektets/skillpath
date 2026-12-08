package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRejectsMissingParent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skills.json")
	body := []byte(`[{"id":2,"name":"Child","parent_id":9}]`)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected missing parent to fail")
	}
}

func TestAncestorsStopAtTheRoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skills.json")
	body := []byte(`[
		{"id":1,"name":"JavaScript","parent_id":null},
		{"id":2,"name":"Node.js","parent_id":1},
		{"id":3,"name":"Express.js","parent_id":2}
	]`)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	ancestors := g.Ancestors(3)
	if len(ancestors) != 2 || ancestors[0].Name != "Node.js" || ancestors[1].Name != "JavaScript" {
		t.Fatalf("ancestors = %+v", ancestors)
	}
	if _, ok := g.Parent(1); ok {
		t.Fatal("root should not have a parent")
	}
}

func TestProvidedTreePlacesTypeScriptUnderJavaScript(t *testing.T) {
	g, err := Load(filepath.Join(moduleRoot(t), "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if g.Len() != 100 {
		t.Fatalf("skill count = %d, want 100", g.Len())
	}
	skill, ok := g.Get(26)
	if !ok || skill.Name != "TypeScript" {
		t.Fatalf("typescript = %+v, ok %v", skill, ok)
	}
	parent, ok := g.Parent(26)
	if !ok || parent.ID != 7 || parent.Name != "JavaScript" {
		t.Fatalf("parent = %+v", parent)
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
