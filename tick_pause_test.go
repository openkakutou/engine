package engine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// counterProgram's state 0 counts its ticks in var(0), and runs extra.
func counterProgram(extra ...cns.Controller) FighterProgram {
	controllers := append([]cns.Controller{ctrlWith("VarAdd", "1", map[string]string{"var(0)": "1"})}, extra...)
	return FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Controllers: controllers}},
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
}

// char.go:9384-9440 and 2791-2802: a SuperPause asked on tick 1 starts on
// tick 2 for its time; the opponent stands frozen through it, the pauser
// moves only for its movetime; it darkens, adds power and shows its effect.
func TestTick_SuperPauseFreezesTheOthers(t *testing.T) {
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3", "poweradd": "500"}))
	state, progs, rts := projMatch(t, pauser, 900)
	progs[1] = counterProgram()
	rt2, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	_, all := runProj(t, state, progs, rts, 14)
	first := all[0]
	if first.State.SuperTime != 10 || !first.State.SuperDarken || first.State.Fighters[0].Power != 500 {
		t.Fatalf("after tick 1: super time %d darken %v power %d, want 10, true, 500", first.State.SuperTime, first.State.SuperDarken, first.State.Fighters[0].Power)
	}
	if n := len(first.Explods[match.SideP1]); n != 1 || !first.Explods[match.SideP1][0].Common || first.Explods[match.SideP1][0].Anim != 100 {
		t.Errorf("super effect = %+v, want the common fightfx 100", first.Explods[match.SideP1])
	}
	opp := func(i int) int { return all[i].Fighters[match.SideP2].Context.Vars[0] }
	own := func(i int) int { return all[i].Fighters[match.SideP1].Context.Vars[0] }
	if opp(10) != opp(0) {
		t.Errorf("opponent counted %d ticks during the pause, want 0", opp(10)-opp(0))
	}
	if own(10)-own(0) != 3 {
		t.Errorf("pauser counted %d ticks during the pause, want its movetime 3", own(10)-own(0))
	}
	if opp(13) == opp(10) {
		t.Error("the opponent never moved again after the pause")
	}
}

// A fighter the pause leaves moving draws from the match's seed, and the
// frozen one that acts after it must not put its own old seed back: Ikemen GO
// has one generator (common.go Random), so the draws of C18's Super (state
// 3000, two Random per tick) stay in the sequence the lying Kung Fu Man's
// fast recovery later draws from. 16807 is the generator's multiplier: from a
// seed of 1 the successive draws leave 16807, 16807^2 mod 2147483647 = 282475249,
// 1622650073.
func TestTick_AFighterThePauseLeavesMoving_KeepsItsDrawsInTheSeedWhenTheFrozenOneActsAfterIt(t *testing.T) {
	random := cns.Controller{Type: "VarSet", Triggers: []string{"1"}, Parameters: map[string]string{"v": "5", "value": "Random"}}
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3"}), random)
	state, progs, rts := projMatch(t, pauser, 900)
	progs[1] = counterProgram()
	rt2, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	state.RandSeed = 1
	_, all := runProj(t, state, progs, rts, 3)
	// Tick 1 draws once, the SuperPause starts on tick 2 and its mover draws
	// again on ticks 2 and 3 while the opponent stands frozen.
	for i, want := range []int32{16807, 282475249, 1622650073} {
		if got := all[i].State.RandSeed; got != want {
			t.Errorf("seed after tick %d = %d, want %d", i+1, got, want)
		}
	}
}

// Only a move time of 0 is held by a pause (v1.0.0, char.go:11725-11730): the gauge of Pikachu gives
// its helper one of thirty nines, which wraps below 0 (cavendish-vs-pikachu of the collection, tick 744).
func TestTick_AHelperOfAHugeMoveTimeMovesInThePause(t *testing.T) {
	for _, c := range []struct {
		moveTime string
		want     int
	}{{"999999999999999999999999999999", 3}, {"0", 1}} {
		state, progs, rts := projMatch(t, spawnerProgram(map[string]string{"pausemovetime": c.moveTime}), 70)
		_, all := runProj(t, state, progs, rts, 1)
		last := all[0]
		next := last.State
		next.PauseTime = 100
		for tick := 2; tick < 4; tick++ {
			res, err := Tick(next, progs, last.Fighters, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
			if err != nil {
				t.Fatal(err)
			}
			last, next = res, res.State
		}
		if got := last.Fighters[0].Helpers[0].Context.Time; got != c.want {
			t.Errorf("pausemovetime %s: helper at time %d, want %d", c.moveTime, got, c.want)
		}
	}
}

// A helper made during a pause acts once before the pause holds it (v1.0.0, char.go:11717-11731,
// 12524-12536; drill-born-in-pause, tick 230).
func TestTick_AHelperMadeInAPauseActsOnce(t *testing.T) {
	prog := spawnerProgram(nil)
	maker := prog.States[0]
	maker.Controllers = []cns.Controller{
		ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "20", "movetime": "20", "darken": "0"}),
		ctrlWith("Helper", "Time = 3", map[string]string{"id": "5", "stateno": "1000", "pos": "30, 0"}),
	}
	prog.States[0] = maker
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 23)
	made := 0
	for i, r := range all {
		for _, h := range r.Helpers[0] {
			made++
			if r.State.SuperTime > 0 && (h.Context.Time != 1 || h.Context.Anim != 100) {
				t.Fatalf("tick %d, in the pause: helper at time %d in animation %d, want 1 and 100", i+1, h.Context.Time, h.Context.Anim)
			}
		}
	}
	if last := all[len(all)-1].Helpers[0][0].Context.Time; made == 0 || last <= 1 {
		t.Errorf("after the pause the helper is at time %d, want it to go on", last)
	}
}

// The effect of a SuperPause is an explod of the fighter: written in its space and placed where it is drawn, its
// size.draw.offset included (v1.0.0, bytecode.go:10534-10550, char.go:1768-1777, 1986-1992).
func TestTick_TheEffectOfASuperPauseIsInTheSpaceOfTheFighterWhereItIsDrawn(t *testing.T) {
	consts, err := evaluator.ParseConstantFilesAt(640, 480, strings.NewReader("[Size]\ndraw.offset = 6, -4\n"))
	if err != nil {
		t.Fatal(err)
	}
	prog := explodProgram(nil, ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "anim": "S100", "pos": "20, -30"}))
	prog.Constants = consts
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	for _, e := range all[0].Explods[match.SideP1] {
		if e.ID >= 0 {
			continue
		}
		if e.LocalScl() != 0.5 || e.Position.X != 26 || e.Position.Y != 34 {
			t.Errorf("effect at %v, ratio %v, want 26,34 and 0.5", e.Position, e.LocalScl())
		}
		return
	}
	t.Fatal("no effect")
}

// Statedef -4 is run for a fighter a pause holds, as for any other (actionRun runs it before it looks at the pause,
// v1.0.0, char.go:11926-11931, and data/training.zss says it is "not halted by Pause/SuperPause"), while its current state
// and the other negative states stand still.
func TestTick_AFighterThePauseHoldsStillRunsItsStatedefMinus4(t *testing.T) {
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3"}))
	state, progs, rts := projMatch(t, pauser, 900)
	held := counterProgram()
	held.States[-4] = cns.StateDef{Number: -4, Controllers: []cns.Controller{ctrlWith("VarAdd", "1", map[string]string{"var(1)": "1"})}}
	held.States[-2] = cns.StateDef{Number: -2, Controllers: []cns.Controller{ctrlWith("VarAdd", "1", map[string]string{"var(2)": "1"})}}
	progs[1] = held
	rt2, err := held.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	_, all := runProj(t, state, progs, rts, 14)
	vars := func(i, n int) int { return all[i].Fighters[match.SideP2].Context.Vars[n] }
	if got := vars(10, 1) - vars(0, 1); got != 10 {
		t.Errorf("Statedef -4 ran %d times in the 10 ticks of the pause, want 10", got)
	}
	if got := vars(10, 0) - vars(0, 0); got != 0 {
		t.Errorf("its current state ran %d times in the pause, want 0", got)
	}
	if got := vars(10, 2) - vars(0, 2); got != 0 {
		t.Errorf("Statedef -2 ran %d times in the pause, want 0", got)
	}
}

// A helper held by a pause runs its Statedef -4 too, when it would outside the pause (v1.0.0, char.go:13385-13393,
// 11926-11931); its events and its sounds are handed on as a player's.
func TestTick_AHelperThePauseHoldsStillRunsItsStatedefMinus4(t *testing.T) {
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3"}))
	state, progs, rts := projMatch(t, pauser, 900)
	owner := counterProgram(ctrlWith("Helper", "Time = 0", map[string]string{"stateno": "2000", "id": "5"}))
	owner.States[2000] = cns.StateDef{Number: 2000, Type: cns.StateTypeStanding}
	owner.States[-4] = cns.StateDef{Number: -4, Controllers: []cns.Controller{ctrlWith("VarAdd", "1", map[string]string{"var(4)": "1"})}}
	progs[1] = owner
	rt2, err := owner.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	_, all := runProj(t, state, progs, rts, 14)
	counted := func(i int) int { return all[i].Fighters[match.SideP2].Helpers[0].Context.Vars[4] }
	if got := counted(10) - counted(0); got != 10 {
		t.Errorf("the helper ran Statedef -4 %d times in the 10 ticks of the pause, want 10", got)
	}
}

// heldHelperMatch is a match where P1 asks a SuperPause on tick 1 (it holds the others from tick 2, for 10 ticks) and P2 makes a
// helper on tick 1, whose Statedef -4 (the owner's, for the helper alone) runs the controller. before is called ahead of
// each tick.
func heldHelperMatch(t *testing.T, minus4 cns.Controller, before func(tick int, s *match.MatchState, rts *[2]FighterRuntime)) []TickResult {
	t.Helper()
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "3"}))
	state, progs, rts := projMatch(t, pauser, 900)
	owner := counterProgram(ctrlWith("Helper", "Time = 0", map[string]string{"stateno": "2000", "id": "5"}))
	owner.States[2000] = cns.StateDef{Number: 2000, Type: cns.StateTypeStanding}
	owner.States[-4] = cns.StateDef{Number: -4, Controllers: []cns.Controller{minus4}}
	owner.Animations = append(owner.Animations, air.Animation{Number: 100, Frames: []air.Frame{{Time: -1}}})
	progs[1] = owner
	rt2, err := owner.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	state.RoundTimer = 5000
	// A round with a time limit, which RoundTimeAdd keeps the clock within.
	round := &RoundProgress{State: 2, TimerMax: 5000}
	var all []TickResult
	s := *state
	for tick := 1; tick <= 6; tick++ {
		if before != nil {
			before(tick, &s, &rts)
		}
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60, Round: round})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		all = append(all, res)
	}
	return all
}

// What a held helper's Statedef -4 asks for happens as it does for a helper that acts (v1.0.0, char.go:11926-11931,
// 13385-13393): a Helper controller makes its helper in the pause.
func TestTick_AHeldHelpersStatedefMinus4_MakesAHelper(t *testing.T) {
	all := heldHelperMatch(t, ctrlWith("Helper", "IsHelper && RoundTime = 2 && NumHelper = 1", map[string]string{"stateno": "2000", "id": "6"}), nil)
	if got := len(all[2].Helpers[match.SideP2]); got != 2 {
		t.Errorf("P2 has %d helpers in the third tick, in the pause, want 2", got)
	}
}

// A target controller of a held helper acts on its target.
func TestTick_AHeldHelpersStatedefMinus4_ActsOnItsTarget(t *testing.T) {
	target := func(tick int, _ *match.MatchState, rts *[2]FighterRuntime) {
		if tick == 3 {
			rts[1].Helpers[0].Context.Targets = []evaluator.TargetRef{{Slot: 0}}
			rts[0].Context.MoveType = 'H' // a target is in a hit state, or it is dropped (dropTargets)
		}
	}
	all := heldHelperMatch(t, ctrlWith("TargetLifeAdd", "IsHelper", map[string]string{"value": "-7"}), target)
	health := func(i int) int { return all[i].Fighters[match.SideP1].Context.Health }
	if got := health(1) - health(2); got != 7 {
		t.Errorf("the target lost %d life in the third tick, in the pause, want 7", got)
	}
}

// The clock is the match's: a RoundTimeAdd of a held helper moves it (sys.curRoundTime, v1.0.0).
func TestTick_AHeldHelpersStatedefMinus4_MovesTheRoundTimer(t *testing.T) {
	all := heldHelperMatch(t, ctrlWith("RoundTimeAdd", "IsHelper", map[string]string{"value": "-7"}), nil)
	if got := all[1].State.RoundTimer - all[2].State.RoundTimer; got != 7 {
		t.Errorf("the round timer went down %d in the third tick, in the pause, want 7", got)
	}
}

// A projectile a held helper throws exists in the tick it was asked for.
func TestTick_AHeldHelpersStatedefMinus4_ThrowsAProjectileAtOnce(t *testing.T) {
	all := heldHelperMatch(t, ctrlWith("Projectile", "IsHelper && RoundTime = 2", map[string]string{"projanim": "100", "velocity": "0, 0"}), nil)
	if got := len(all[2].Projectiles[match.SideP2]); got != 1 {
		t.Errorf("P2 has %d projectiles in the third tick, in the pause, want 1", got)
	}
}
