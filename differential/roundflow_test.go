package differential

import "testing"

// The animation elements of the kfm mirror's intro and fight start, from
// testdata/differential/kfm-mirror/ikemen.jsonl (nightly e9e99364). Both
// engines step the animation after the dump of the tick (see dumpedAnimElem):
// element 1 of anim 190 lasts the 7 ticks 29 to 35, the 10 elements of the
// intro end with the state at tick 96, and the idle element 11 is there at
// tick 207, the last tick before the fight.
func TestRunEngine_KfmMirrorIntroElementsMatchTheIkemenTrace(t *testing.T) {
	m, err := LoadMatch("../testdata/differential/kfm-mirror")
	if err != nil {
		t.Fatal(err)
	}
	frames, err := RunEngine(m, "../testdata/reference")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]struct{ rs, state, elem int }{
		29:  {0, 191, 1},
		30:  {1, 191, 1},
		35:  {1, 191, 1},
		36:  {1, 191, 2},
		95:  {1, 191, 10},
		96:  {1, 0, 1},
		105: {1, 0, 1},
		106: {1, 0, 2},
		207: {1, 0, 11},
		208: {2, 0, 11},
	}
	for tick, w := range want {
		f := frames[tick-1].P[0]
		got := struct{ rs, state, elem int }{frames[tick-1].RoundState, f.StateNo, f.AnimElem}
		if got != w {
			t.Errorf("tick %d: round state %d, state %d, element %d; Ikemen GO has %v", tick, got.rs, got.state, got.elem, w)
		}
	}
}
