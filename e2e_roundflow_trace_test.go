package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// The round flow of the kfm mirror as Ikemen GO plays it, from the recorded
// trace testdata/differential/kfm-mirror/ikemen.jsonl (nightly e9e99364,
// both fighters idle, fight.def timings of the nightly): the clock steps
// before the fighters (system.go:2862, 2935), so RoundState 1 is seen from
// tick 30, kfm's intro 191 (kfm.cns:170-190) ends with its animation at tick
// 96, and the round call holds the round for callfight.time ticks (fightscreen.go:3563-3640)
// and the fight starts at tick 208. The animation elements are compared in
// differential's TestRunEngine_KfmMirrorIntroElementsMatchTheIkemenTrace.
func TestE2E_KfmMirrorRoundFlowTicksLikeIkemenTrace(t *testing.T) {
	r := kfmRunner(t, round.DefaultTimings)
	want := map[int]struct{ rs, state, anim int }{
		29:  {0, 191, 190},
		30:  {1, 191, 190},
		35:  {1, 191, 190},
		36:  {1, 191, 190},
		95:  {1, 191, 190},
		96:  {1, 0, 0},
		148: {1, 0, 0},
		207: {1, 0, 0},
		208: {2, 0, 0},
	}
	cfg := TickConfig{Bounds: testBounds()}
	for tick := 1; tick <= 208; tick++ {
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		w, ok := want[tick]
		if !ok {
			continue
		}
		ctx := r.Runtimes[0].Context
		got := struct{ rs, state, anim int }{r.Clock.State(), ctx.StateNo, ctx.Anim}
		if got != w {
			t.Errorf("tick %d: round state %d, state %d, anim %d; Ikemen GO has %v", tick, got.rs, got.state, got.anim, w)
		}
		if tick == 208 && !ctx.Ctrl {
			t.Errorf("tick 208: no control, Ikemen GO gives it")
		}
		if tick == 207 && ctx.Ctrl {
			t.Errorf("tick 207: control before the fight")
		}
	}
}
