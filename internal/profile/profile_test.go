package profile

import (
	"path/filepath"
	"testing"
)

func TestAddAndRemoveRequiredSkills(t *testing.T) {
	p := Profile{GoalID: "go-service"}
	base := []int{52, 92, 14}
	p.AddRequired(19, base)
	p.RemoveRequired(92, base)
	if len(p.ExtraSkillIDs) != 1 || p.ExtraSkillIDs[0] != 19 {
		t.Fatalf("extra %v", p.ExtraSkillIDs)
	}
	if len(p.RemovedSkillIDs) != 1 || p.RemovedSkillIDs[0] != 92 {
		t.Fatalf("removed %v", p.RemovedSkillIDs)
	}
	p.AddRequired(92, base)
	if len(p.RemovedSkillIDs) != 0 {
		t.Fatalf("SQL should be restored, removed %v", p.RemovedSkillIDs)
	}
}

func TestSetGoalClearsEdits(t *testing.T) {
	p := Profile{GoalID: "go-service", ExtraSkillIDs: []int{19}, RemovedSkillIDs: []int{13}}
	p.SetGoal("go-service")
	if len(p.ExtraSkillIDs) != 1 {
		t.Fatal("same goal should keep edits")
	}
	p.SetGoal("node-api")
	if p.GoalID != "node-api" || p.ExtraSkillIDs != nil || p.RemovedSkillIDs != nil {
		t.Fatalf("%+v", p)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "profile.json")
	store := NewStore(path)
	_, ok, err := store.Load()
	if err != nil || ok {
		t.Fatalf("empty store ok=%v err=%v", ok, err)
	}
	sample := Sample()
	if err := store.Save(sample); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Load()
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	if got.DisplayName != "Demo" || len(got.Skills) != 4 || got.YearsOverall != 4 {
		t.Fatalf("%+v", got)
	}
	if err := store.Delete(); err != nil {
		t.Fatal(err)
	}
	_, ok, err = store.Load()
	if err != nil || ok {
		t.Fatalf("after delete ok=%v err=%v", ok, err)
	}
}
