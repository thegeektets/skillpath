package path

// Change is the result of keeping finished steps when the missing set moves.
type Change struct {
	Changed     bool
	Added       []int
	Removed     []int
	KeptDone    []int
	DroppedDone []int
	Order       []int
	Done        []int
}

// Reconcile keeps a stored order when the missing set is unchanged.
// The first order is not reported as a change. Finished steps that leave the path are dropped.
func Reconcile(previous, next, done []int) Change {
	if len(previous) == 0 {
		return Change{Order: copyIDs(next), Done: keepIDs(done, next)}
	}
	if sameSet(previous, next) {
		return Change{Order: copyIDs(previous), Done: keepIDs(done, next)}
	}
	prev := idSet(previous)
	nextSet := idSet(next)
	var added, removed, dropped []int
	for _, id := range next {
		if !prev[id] {
			added = append(added, id)
		}
	}
	for _, id := range previous {
		if !nextSet[id] {
			removed = append(removed, id)
		}
	}
	kept := keepIDs(done, next)
	keptSet := idSet(kept)
	for _, id := range done {
		if prev[id] && !nextSet[id] && !keptSet[id] {
			dropped = append(dropped, id)
			keptSet[id] = true
		}
	}
	return Change{
		Changed:     true,
		Added:       added,
		Removed:     removed,
		KeptDone:    kept,
		DroppedDone: dropped,
		Order:       copyIDs(next),
		Done:        kept,
	}
}

func copyIDs(ids []int) []int {
	if len(ids) == 0 {
		return nil
	}
	return append([]int(nil), ids...)
}

func keepIDs(done, allowed []int) []int {
	ok := idSet(allowed)
	seen := map[int]bool{}
	var out []int
	for _, id := range done {
		if ok[id] && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func sameSet(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	have := idSet(left)
	if len(have) != len(left) {
		return false
	}
	for _, id := range right {
		if !have[id] {
			return false
		}
	}
	return true
}

func idSet(ids []int) map[int]bool {
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}
