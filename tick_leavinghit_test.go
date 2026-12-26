package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

const leavingAHitStateZss = `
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

// State -1 runs once a tick, before the current state (actionRun, Ikemen GO v1.0.0 char.go:11932-11996):
// a fighter that gets out of a hit state has control from the next tick on, as out of any other state. v1.0.0
// has nothing that runs state -1 again (data/system.zss:23-41), so a move held down since the hit starts a
// tick after the hit state ends (kfm-random-22, tick 485: P2 leaves 5001 for state 0, and 200 is at 486).
func TestTick_FighterLeavingAHitStateActsFromTheNextTickOn(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start int
		want  []int
	}{
		{"out of a hit state", 5001, []int{5001, 0, 200}},
		{"out of a state that was no hit", 6, []int{6, 0, 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runStatesWithAirJump(t, tc.start, leavingAHitStateZss, input.TickInput{}, input.TickInput{}, input.TickInput{})
			if !equalStates(got, tc.want) {
				t.Fatalf("states = %v, want %v", got, tc.want)
			}
		})
	}
}
