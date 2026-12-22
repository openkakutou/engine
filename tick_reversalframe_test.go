package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

const reversalFrameZss = `
[StateDef 0; type: S; physics: N; ctrl: 1;]
null{}

[StateDef 6; type: S; movetype: I; physics: N; ctrl: 1;]
if time = 1 {
	changeState{value: 0}
}

[StateDef 200; type: S; movetype: A; physics: N; ctrl: 0;]
null{}

[StateDef 5001; type: S; movetype: H; physics: N; ctrl: 0;]
ctrlSet{value: 0}
if time = 1 {
	changeState{value: 0; ctrl: 1}
}

[StateDef -1]
if stateNo = 0 && ctrl {
	changeState{value: 200}
}
`

// Ikemen GO's data/system.zss, State +1 (system.zss:25-37, run after the
// current state, char.go:12548-12561): a fighter that gets out of a hit state
// with control, this tick (time 0, move type I, no control the tick before,
// hit before), runs state -1 again, so that its first free tick can already
// start a move (recorded in seed 22 of the kfm mirror, tick 485: P2 holds x
// the tick it leaves 5001 and is in state 200 that tick, 0 in the engine).
func TestTick_FighterLeavingAHitStateRunsState1AgainThatTick(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start int
		want  []int
	}{
		{"out of a hit state", 5001, []int{5001, 200, 200}},
		{"out of a state that was no hit", 6, []int{6, 0, 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runStatesWithAirJump(t, tc.start, reversalFrameZss, input.TickInput{}, input.TickInput{}, input.TickInput{})
			if !equalStates(got, tc.want) {
				t.Fatalf("states = %v, want %v", got, tc.want)
			}
		})
	}
}
