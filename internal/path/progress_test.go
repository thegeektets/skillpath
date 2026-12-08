package path

import "testing"

func TestFirstPathIsNotAChange(t *testing.T) {
	got := Reconcile(nil, []int{1, 2}, []int{9})
	if got.Changed {
		t.Fatal("the first path should not be a change")
	}
	if len(got.Done) != 0 || len(got.Order) != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestFinishedStepStaysWhenTheSetIsTheSame(t *testing.T) {
	got := Reconcile([]int{1, 2, 3}, []int{3, 1, 2}, []int{2})
	if got.Changed {
		t.Fatal("same skills should keep the stored order")
	}
	if got.Order[0] != 1 || got.Order[1] != 2 || len(got.Done) != 1 || got.Done[0] != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestPathChangeDropsFinishedSkillsThatLeft(t *testing.T) {
	got := Reconcile([]int{1, 2, 3}, []int{1, 4}, []int{2, 1})
	if !got.Changed {
		t.Fatal("expected a change")
	}
	if len(got.Added) != 1 || got.Added[0] != 4 {
		t.Fatalf("added %+v", got.Added)
	}
	if len(got.Removed) != 2 || got.Removed[0] != 2 || got.Removed[1] != 3 {
		t.Fatalf("removed %+v", got.Removed)
	}
	if len(got.KeptDone) != 1 || got.KeptDone[0] != 1 {
		t.Fatalf("kept %+v", got.KeptDone)
	}
	if len(got.DroppedDone) != 1 || got.DroppedDone[0] != 2 {
		t.Fatalf("dropped %+v", got.DroppedDone)
	}
}
