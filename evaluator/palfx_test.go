package evaluator

import "testing"

// Ikemen GO's PalFX shows while its time is not 0 (image.go:287-290) and the
// time counts down a tick at a time (image.go:340-348): time 3 shows at ages 0,
// 1 and 2; a negative time never ends.
func TestPalFX_Active_FollowsItsTimeAndAge(t *testing.T) {
	cases := []struct {
		time, age int
		want      bool
	}{
		{0, 0, false}, {3, 0, true}, {3, 2, true}, {3, 3, false}, {3, 50, false}, {-1, 0, true}, {-1, 5000, true},
	}
	for _, c := range cases {
		if got := (PalFX{Time: c.time, Age: c.age}).Active(); got != c.want {
			t.Errorf("time %d at age %d: Active = %v, want %v", c.time, c.age, got, c.want)
		}
	}
}

// The ids a fighter counts with NumExplod follow its queued controllers at
// once, and the Context of the tick before, which shares their array, does not
// see them.
func TestContext_QueueExplod_LeavesTheTickBeforesIDsAlone(t *testing.T) {
	spare := make([]int, 1, 8)
	spare[0] = 7
	before := Context{ExplodIDs: spare}
	after := before
	after.QueueExplod(ExplodSpawn{ID: 9})
	if len(before.ExplodIDs) != 1 || spare[:2][1] == 9 {
		t.Errorf("the earlier Context's array was written: %v, spare %v", before.ExplodIDs, spare[:2])
	}
	if !after.HasExplod(9, -1) || !after.HasExplod(7, -1) || after.HasExplod(8, -1) || !after.HasExplod(-1, -1) {
		t.Errorf("ids = %v, want 7 and 9", after.ExplodIDs)
	}
	after.QueueExplodRemoval(ExplodRemoval{ID: 9, Index: -1})
	if after.HasExplod(9, -1) || !after.HasExplod(7, -1) {
		t.Errorf("after removing 9: ids = %v, want 7", after.ExplodIDs)
	}
	after.QueueExplodRemoval(ExplodRemoval{ID: -1, Index: -1})
	if after.HasExplod(-1, -1) {
		t.Errorf("after removing every one: ids = %v, want none", after.ExplodIDs)
	}
	want := []ExplodStep{ExplodStepMake, ExplodStepRemove, ExplodStepRemove}
	if len(after.ExplodSteps) != 3 || after.ExplodSteps[0] != want[0] || after.ExplodSteps[1] != want[1] || after.ExplodSteps[2] != want[2] {
		t.Errorf("steps = %v, want %v", after.ExplodSteps, want)
	}
}
