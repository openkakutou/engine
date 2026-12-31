package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The one that asks for a SuperPause is out of its darkening for its time and one tick more, its opponent never is
// (setSuperPauseTime, v1.0.0, char.go:9197-9199, 11904-11906).
func TestTick_ASuperPauseDarkensAllButTheOneThatAskedForIt(t *testing.T) {
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3"}))
	state, progs, rts := projMatch(t, pauser, 900)
	_, all := runProj(t, state, progs, rts, 14)
	undarkened := func(tick int, side match.Side) int {
		return all[tick-1].Fighters[side].Context.UndarkenedTime
	}
	for tick, want := range map[int]int{1: 11, 2: 10, 11: 1, 12: 0} {
		if got := undarkened(tick, match.SideP1); got != want {
			t.Errorf("tick %d: undarkened for %d ticks, want %d", tick, got, want)
		}
	}
	if got := undarkened(2, match.SideP2); got != 0 {
		t.Errorf("the opponent is undarkened for %d ticks, want 0", got)
	}
}

// How bright the screen stays: half with darken, whole without, and brightness / 256 whatever darken says
// (superPause.Run, v1.0.0, bytecode.go:10473, 10493-10502).
func TestTick_ASuperPauseLeavesTheScreenAsBrightAsItSays(t *testing.T) {
	for _, c := range []struct {
		params  map[string]string
		darkens bool
		want    float64
	}{
		{map[string]string{}, true, 0.5},
		{map[string]string{"darken": "0"}, false, 1},
		{map[string]string{"brightness": "64"}, true, 0.25},
		{map[string]string{"darken": "0", "brightness": "128"}, true, 0.5},
		{map[string]string{"brightness": "300"}, false, 1},
		{map[string]string{"brightness": "-3"}, true, 0},
	} {
		state, progs, rts := projMatch(t, counterProgram(ctrlWith("SuperPause", "Time = 0", c.params)), 900)
		_, all := runProj(t, state, progs, rts, 1)
		got := all[0].State
		if got.SuperDarken != c.darkens || got.SuperBrightness != c.want {
			t.Errorf("%v: darkens %v at %v, want %v at %v", c.params, got.SuperDarken, got.SuperBrightness, c.darkens, c.want)
		}
	}
}

// The helpers that share the palette of the one that asks for a SuperPause are out of its darkening too, one with a
// palette of its own is not; asked for by a helper that shares it, the player is (propagateIgnoreDarkenTime, v1.0.0,
// char.go:9213-9253).
func TestUndarkenForItsPause_FollowsTheSharedPalette(t *testing.T) {
	for _, c := range []struct {
		name  string
		asker int
		want  [5]int // the player, then helpers 1 to 4
	}{
		{"the player", 0, [5]int{11, 11, 0, 11, 0}},
		{"a helper that shares the player's palette", 3, [5]int{11, 11, 0, 11, 0}},
		{"a helper with its own palette", 2, [5]int{0, 0, 11, 0, 11}},
		{"a helper whose maker is gone", 6, [5]int{0, 0, 0, 0, 0}},
	} {
		var runtimes [match.MaxPlayers]FighterRuntime
		// 1 shares the player's palette and made 3, which shares it; 2 has its own and made 4, which shares that.
		runtimes[0].Helpers = []Helper{{Serial: 1}, {Serial: 2, OwnPal: true}, {Serial: 3, Parent: 1}, {Serial: 4, Parent: 2}, {Serial: 6, Parent: 5}}
		ref := evaluator.TargetRef{Serial: c.asker}
		asked := runtimeOf(&runtimes, ref)
		asked.Context.SuperPause.Set, asked.Context.SuperPause.Time = true, 10
		undarkenForItsPause(&runtimes, ref)
		got := [5]int{runtimes[0].Context.UndarkenedTime}
		for i := range 4 {
			got[i+1] = runtimes[0].Helpers[i].Context.UndarkenedTime
		}
		if got != c.want {
			t.Errorf("%s asks: %v, want %v", c.name, got, c.want)
		}
	}
}

// A helper made during the SuperPause starts with what is left to its maker, unless it has its own palette (helperInit,
// v1.0.0, char.go:6920-6933).
func TestTick_AHelperMadeInASuperPauseIsUndarkenedAsItsMaker(t *testing.T) {
	for ownpal, want := range map[string]int{"0": 10, "1": 0} {
		pauser := counterProgram(
			ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "8"}),
			ctrlWith("Helper", "Time = 1", map[string]string{"id": "5", "stateno": "1000", "ownpal": ownpal}))
		pauser.States[1000] = cns.StateDef{Number: 1000, Type: cns.StateTypeStanding}
		state, progs, rts := projMatch(t, pauser, 900)
		_, all := runProj(t, state, progs, rts, 2)
		helpers := all[1].Fighters[match.SideP1].Helpers
		if len(helpers) != 1 || helpers[0].Context.UndarkenedTime != want {
			t.Errorf("ownpal %s: helpers %d, want one undarkened for %d ticks", ownpal, len(helpers), want)
		}
	}
}

// Two SuperPauses asked in one tick: the longer one runs, and the one that ran last says how bright the screen is
// (superPause.Run, v1.0.0, bytecode.go:10473; setSuperPauseTime, char.go:9184-9187).
func TestStartPause_TheLastSuperPauseToRunSaysHowBrightTheScreenIs(t *testing.T) {
	var state match.TeamState
	var runtimes [match.MaxPlayers]FighterRuntime
	var running runningPauses
	runtimes[0].Context.SuperPause = evaluator.PauseRequest{Set: true, Time: 60, Darken: true, Brightness: 0.5, Anim: -1}
	runtimes[1].Context.SuperPause = evaluator.PauseRequest{Set: true, Time: 30, Brightness: 1, Anim: -1}
	for slot := range 2 {
		startPause(&state, &runtimes, actor{slot: slot}, &runtimes[slot], nil, &running)
	}
	if state.SuperTime != 60 || state.SuperDarken || state.SuperBrightness != 1 {
		t.Errorf("SuperPause of %d, darkens %v at %v, want 60 and a bright screen", state.SuperTime, state.SuperDarken, state.SuperBrightness)
	}
}
