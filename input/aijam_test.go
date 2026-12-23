package input

import "testing"

// scriptedRand gives the numbers of a script in turn and counts the draws.
type scriptedRand struct {
	values []int32
	drawn  []([2]int32)
}

func (s *scriptedRand) rand(lo, hi int32) int32 {
	s.drawn = append(s.drawn, [2]int32{lo, hi})
	v := s.values[0]
	s.values = s.values[1:]
	return v
}

// AiInput.Update (input.go:1954-1997): the direction is jammed with a chance of 1
// in 15 for up to 60 ticks, in one of 8 directions; then each of the 8 buttons
// with a chance of 1 in (-11.25 * level + 165) * 7 (525 at level 8) for up to 30
// ticks, and start with a chance of 1 in 3600. Each jam draws only when its
// counter has run out.
func TestAIJam_UpdateDrawsEachCounterThatRanOut_InIkemenGOsOrder(t *testing.T) {
	var jam AIJam
	// dir: chance 1 (jammed), time 7, direction 6 (left); a: chance 1, time 12;
	// the seven other buttons miss; start misses.
	script := &scriptedRand{values: []int32{1, 7, 6, 1, 12, 2, 2, 2, 2, 2, 2, 2, 2}}
	jam.Update(8, true, script.rand)
	wantDraws := [][2]int32{{1, 15}, {1, 60}, {0, 7}, {1, 525}, {1, 30}, {1, 525}, {1, 525}, {1, 525}, {1, 525}, {1, 525}, {1, 525}, {1, 525}, {1, 3600}}
	if len(script.drawn) != len(wantDraws) {
		t.Fatalf("drew %d numbers %v, want %d %v", len(script.drawn), script.drawn, len(wantDraws), wantDraws)
	}
	for i := range wantDraws {
		if script.drawn[i] != wantDraws[i] {
			t.Errorf("draw %d = %v, want %v", i, script.drawn[i], wantDraws[i])
		}
	}
	in := jam.Input()
	if !in.Left || in.Right || in.Up || in.Down || !in.Buttons["a"] || in.Buttons["b"] {
		t.Errorf("input = %+v, want left and a", in)
	}
}

// A counter that has not run out draws nothing: the next tick draws for the
// buttons (their counter is 0) but not for the direction (6 more ticks).
func TestAIJam_UpdateKeepsAJamForItsTime(t *testing.T) {
	var jam AIJam
	script := &scriptedRand{values: []int32{1, 7, 6, 2, 2, 2, 2, 2, 2, 2, 2, 2}}
	jam.Update(8, true, script.rand)
	script2 := &scriptedRand{values: []int32{2, 2, 2, 2, 2, 2, 2, 2, 2}}
	jam.Update(8, true, script2.rand)
	if len(script2.drawn) != 9 {
		t.Errorf("second tick drew %d numbers, want 9 (8 buttons and start)", len(script2.drawn))
	}
	if !jam.Input().Left {
		t.Error("the direction jam stopped before its 7 ticks")
	}
}

// Not during intros and win poses: nothing is drawn and every counter is cleared.
func TestAIJam_UpdateOutsideTheFightDrawsNothingAndClears(t *testing.T) {
	var jam AIJam
	script := &scriptedRand{values: []int32{1, 7, 6, 1, 12, 2, 2, 2, 2, 2, 2, 2, 2}}
	jam.Update(8, true, script.rand)
	none := &scriptedRand{}
	jam.Update(8, false, none.rand)
	if len(none.drawn) != 0 {
		t.Errorf("drew %v outside the fight", none.drawn)
	}
	if in := jam.Input(); in.Left || in.Buttons["a"] {
		t.Errorf("input outside the fight = %+v, want none", in)
	}
}
