package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// Rules found by the matches built from the moves of 20 more characters (decision 071); each
// names the match that showed it.

// A projectile thrown backward faces the way it goes from its first tick, and its remove velocity
// goes the way its thrower faced (v1.0.0, char.go:7638-7643, 2655-2657; match
// ramlethal-ex-moves-4, tick 516).
func TestTick_AProjectileThrownBackwardFacesTheWayItGoes(t *testing.T) {
	prog := casterProgram(map[string]string{"velocity": "-4, 0", "velmul": "0, 0", "remvelocity": "3, 0", "projremovetime": "3", "projremanim": "102"})
	prog.Animations = append(prog.Animations, air.Animation{Number: 102, Frames: []air.Frame{{Time: 50}}})
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 6)
	first := all[0].Projectiles[match.SideP1][0]
	if first.Facing != match.FacingLeft || first.Position.X != 16 {
		t.Errorf("tick 1: facing %v at %v, want left at 16 (20 less 4)", first.Facing, first.Position.X)
	}
	before, after := all[4].Projectiles[match.SideP1][0], all[5].Projectiles[match.SideP1][0]
	if after.Position.X-before.Position.X != 3 {
		t.Errorf("once removed it goes from %v to %v, want 3 a tick to the right, its thrower's facing", before.Position.X, after.Position.X)
	}
}

// A projectile whose animation the character lacks takes the one its thrower shows, boxes
// included (v1.0.0, char.go:7605-7617; match ramlethal-ex-moves-2, tick 2819).
func TestTick_AProjectileWithoutItsAnimationTakesItsThrowers(t *testing.T) {
	state, progs, rts := projMatch(t, casterProgram(map[string]string{"projanim": "777"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	if got := all[0].Projectiles[match.SideP1][0].Anim; got != 0 {
		t.Errorf("animation %d, want 0, its thrower's", got)
	}
}

// The projectiles of a tick are in the order their throwers act, a player before the helpers
// that act after it: they hit in that order, and the last hit is the one the fighter shows
// (match ramlethal-ex-moves-4, tick 1283).
func TestTick_TheProjectilesOfATickAreInTheOrderTheyAreThrown(t *testing.T) {
	prog := spawnerProgram(nil, ctrlWith("Projectile", "Time = 5", map[string]string{"projanim": "100", "projid": "1"}))
	helper := prog.States[1000]
	helper.Controllers = []cns.Controller{ctrlWith("Projectile", "Time = 5", map[string]string{"projanim": "100", "projid": "2"})}
	prog.States[1000] = helper
	state, progs, rts := projMatch(t, prog, 900)
	res, _ := runProj(t, state, progs, rts, 6)
	thrown := res.Projectiles[match.SideP1]
	if len(thrown) != 2 || thrown[0].ID != 1 || thrown[1].ID != 2 {
		t.Errorf("projectiles %+v, want the player's then the helper's", thrown)
	}
}

// The defence a SuperPause raises is that of the enemies being hit before the hits of the tick:
// one its asker, or its projectile, hits in the same tick keeps its own (v1.0.0,
// char.go:12414-12422; match ramlethal-ex-moves-2, tick 2777).
func TestTick_ASuperPauseLeavesTheDefenceOfTheOneItsTickHits(t *testing.T) {
	attack := timedHitProgram("Time = 2", nil, ctrlWith("SuperPause", "Time = 2", map[string]string{"time": "5"}))
	state, progs, rts := projMatch(t, attack, 20)
	res, _ := runProj(t, state, progs, rts, 3)
	hit := res.Fighters[match.SideP2].Context
	if hit.GetHit.HitShakeTime < 0 || hit.MoveType != 'H' {
		t.Fatalf("P2 was not hit in the tick: move type %c", hit.MoveType)
	}
	if hit.SuperDefenceMul > 1 {
		t.Errorf("super defence multiplier %v, want 1", hit.SuperDefenceMul)
	}
}

// Without any enemy left standing a fighter has no P2: what it reads of it is undefined, and an
// explod or a helper of postype p2 stands in the middle of the stage (v1.0.0, char.go:5178-5188,
// 6962-6973, 14286-14289; match eko-moves-ko, tick 5050).
func TestTick_AnEnemyOverKOIsNobodysP2(t *testing.T) {
	prog := spawnerProgram(map[string]string{"postype": "p2", "pos": "30, 0"}, ctrlWith("VarSet", "1", map[string]string{"var(3)": "(p2dist x) = [-9999, 9999]"}))
	for _, over := range []bool{false, true} {
		state, progs, rts := projMatch(t, prog, 200)
		rts[1].Context.OverKO, rts[1].Context.RoundEnded = over, over
		res, _ := runProj(t, state, progs, rts, 1)
		sees := res.Fighters[match.SideP1].Context.Vars[3] == 1
		if sees == over {
			t.Errorf("over KO %v: P1 sees a P2 %v, want %v", over, sees, !over)
		}
		x := res.Helpers[match.SideP1][0].Context.Position.X
		if atTheMiddle := x == 2; atTheMiddle != over {
			t.Errorf("over KO %v: the helper is at %v", over, x)
		}
	}
}

// In the slow motion of a KO the camera moves on every frame of a tick, each showing a part of
// its movement (v1.0.0, system.go:2894, char.go:12431-12446; match goku-moves-ko, tick 481), and
// the fighters are held on the screen by the last edges.
func TestTick_TheCameraMovesOnEveryFrameOfASlowTick(t *testing.T) {
	prog := hurtProgram(ctrlWith("PosAdd", "1", map[string]string{"x": "0"}), ctrlWith("VelSet", "1", map[string]string{"x": "8"}))
	state, progs, rts := projMatch(t, prog, 900)
	var seen []float64
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-160, 160}, Tick: 1, ComboWindow: 60, Frames: 4, Shown: []float32{0.25, 0.5, 0.75, 1},
		FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
			seen = append(seen, targets[0].InterPos.X)
			return [2]float64{-160, 160}
		}}
	if _, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	want := []float64{2, 4, 6, 8}
	if len(seen) != len(want) {
		t.Fatalf("the camera moved %d times, want %d", len(seen), len(want))
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("frame %d: the camera follows %v, want %v", i+1, seen[i], want[i])
		}
	}
}

// An explod that the last frame of a slow tick finds held keeps the part of its step the frames
// before showed (v1.0.0, char.go:1976-2007, 2164-2168; match popeye-moves-ko, tick 2893).
func TestUpdateExplods_OneHeldInASlowTickKeepsThePartShown(t *testing.T) {
	rt := &FighterRuntime{}
	rt.Context.HitPauseTime = 3
	rt.Explods = []Explod{{HoldsInHitPause: true, Time: 5, RemoveTime: -1, Vel: [2]float64{4, 0}, BaseFacing: match.FacingRight}}
	for range 2 {
		updateExplods(rt, nil, FighterProgram{}, noPause, evaluator.Camera{}.OrDefault(-160, 160), 0.75)
	}
	if got := rt.Explods[0].Moved.X; got != 3 {
		t.Errorf("moved by %v, want 3: three quarters of the first step, none of a second", got)
	}
}

// A MUGEN character's postype turns an explod that faces right the way of the fighter it is put
// on again before its facing is read: one that so faces left stays so (v1.0.0,
// bytecode.go:6652-6690; match majin-vegeta-z2-moves-ko, tick 1075).
func TestModifyExplod_APosTypeForgetsTheFacingBeforeTheNewOne(t *testing.T) {
	e := &Explod{Facing: match.FacingRight, BaseFacing: match.FacingLeft, RelFacing: match.FacingLeft}
	m := &evaluator.ExplodModification{Index: -1, SetPosType: true, ResetPlacement: true, SetFacing: true}
	m.PosType, m.Facing = "none", -1
	modifyExplod(e, m, nil, &evaluator.Context{}, evaluator.Camera{}.OrDefault(-160, 160))
	if e.RelFacing != match.FacingRight {
		t.Error("the facing written turned it, want it left alone")
	}
}

// An ExplodBindTime leaves an explod the step it was about to take, which the bindtime of a
// ModifyExplod takes from it (v1.0.0, char.go:7165-7172, bytecode.go:6826-6837; match
// majin-vegeta-z2-moves-1, tick 2120).
func TestModifyExplod_ABindTimeAloneKeepsTheStep(t *testing.T) {
	for _, keeps := range []bool{true, false} {
		e := &Explod{BindTime: 1, next: match.Position{X: 3}, BaseFacing: match.FacingRight, RelFacing: match.FacingRight}
		modifyExplod(e, &evaluator.ExplodModification{Index: -1, SetBindTime: true, KeepsStep: keeps}, nil, &evaluator.Context{}, evaluator.Camera{}.OrDefault(-160, 160))
		if kept := e.next.X == 3; kept != keeps || e.BindTime != 0 {
			t.Errorf("KeepsStep %v: step kept %v, bind time %d", keeps, kept, e.BindTime)
		}
	}
}

// What each frame of a slow tick shows of it grows to the whole on the last one
// (tickInterpolation, v1.0.0, system.go:2609-2622).
func TestPacer_ShowsEveryTickWholeOnItsLastFrame(t *testing.T) {
	slow := round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}
	var p round.Pacer
	for tick := range 90 {
		shown := p.Shown(slow)
		if shown == nil {
			shown = []float32{1} // a single frame
		}
		if next := p.Next(slow); next != len(shown) || shown[len(shown)-1] != 1 {
			t.Fatalf("tick %d: %v for %d frames, want as many, the last 1", tick, shown, next)
		}
		for i := 1; i < len(shown); i++ {
			if shown[i] <= shown[i-1] {
				t.Errorf("tick %d: %v does not grow", tick, shown)
			}
		}
		if tick == 15 && (len(shown) != 4 || shown[0] != 0.25) {
			t.Errorf("tick %d, at a quarter of the speed: %v, want 0.25 0.5 0.75 1", tick, shown)
		}
		p.Frames(slow, tick == 10, false)
	}
}

// A helper of the player type runs its character's states -3 and -2 without a keyctrl, not -1,
// is held on the screen and pushes as a player (v1.0.0, char.go:11790-11797, 11934-11955; match
// doctor-strange-giang-moves-1, tick 2712).
func TestTick_AHelperOfThePlayerTypeCountsAsAPlayer(t *testing.T) {
	for _, helperType := range []string{"player", "normal", ""} {
		params := map[string]string{"pos": "10, 0"}
		if helperType != "" {
			params["helpertype"] = helperType
		}
		prog := spawnerProgram(params)
		for number, variable := range map[int]string{-3: "var(13)", -2: "var(12)", -1: "var(11)"} {
			prog.States[number] = cns.StateDef{Number: number, Controllers: []cns.Controller{ctrlWith("VarSet", "1", map[string]string{variable: "1"})}}
		}
		state, progs, rts := projMatch(t, prog, 900)
		res, _ := runProj(t, state, progs, rts, 2)
		h := res.Helpers[match.SideP1][0].Context
		want := 0
		if helperType == "player" {
			want = 1
		}
		if h.Vars[13] != want || h.Vars[12] != want || h.Vars[11] != 0 {
			t.Errorf("helpertype %q: ran -3 %d, -2 %d, -1 %d, want %d, %d, 0", helperType, h.Vars[13], h.Vars[12], h.Vars[11], want, want)
		}
		if h.ScreenBound != (want == 1) || h.MoveCamera[0] != (want == 1) {
			t.Errorf("helpertype %q: held on the screen %v, followed %v", helperType, h.ScreenBound, h.MoveCamera)
		}
	}
}

// A StopSnd stops a sound an earlier state of the same tick asked for (v1.0.0,
// bytecode.go:11302-11325).
func TestTick_AStopSndStopsTheSoundsOfTheStatesBeforeIt(t *testing.T) {
	play := func(when string) cns.Controller {
		return ctrlWith("PlaySnd", when, map[string]string{"value": "1, 1", "channel": "0"})
	}
	stop := ctrlWith("StopSnd", "1", map[string]string{"channel": "0"})
	change := ctrlWith("ChangeState", "1", map[string]string{"value": "50"})
	for name, states := range map[string]map[int][]cns.Controller{
		"played in -2":              {-2: {play("1")}, 0: {stop}},
		"played before the change":  {0: {play("1"), change}, 50: {stop}},
		"played again after it":     {-2: {play("1")}, 0: {stop, play("1")}},
		"played in -3, stopped -2 ": {-3: {play("1")}, -2: {stop}},
	} {
		prog := hurtProgram()
		for number, controllers := range states {
			def := prog.States[number]
			def.Number, def.Controllers = number, controllers
			prog.States[number] = def
		}
		state, progs, rts := projMatch(t, prog, 900)
		res, _ := runProj(t, state, progs, rts, 1)
		want := 0
		if name == "played again after it" {
			want = 1
		}
		if got := len(res.Sounds[match.SideP1]); got != want {
			t.Errorf("%s: %d sounds, want %d", name, got, want)
		}
	}
}

// A caller may ask for several frames without saying what each shows, all of it then.
func TestTick_SeveralFramesWithoutWhatTheyShow(t *testing.T) {
	state, progs, rts := projMatch(t, hurtProgram(), 900)
	moves := 0
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-160, 160}, Tick: 1, ComboWindow: 60, Frames: 3,
		FollowCamera: func([match.MaxPlayers]CameraTarget) [2]float64 {
			moves++
			return [2]float64{-160, 160}
		}}
	if _, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg); err != nil {
		t.Fatal(err)
	}
	if moves != 3 {
		t.Errorf("the camera moved %d times, want 3", moves)
	}
}

// The power given to a helper of the player type goes to its player, that given to another helper
// to nobody (targetPowerAdd, v1.0.0, char.go:8461-8469).
func TestTurnHooks_TheTargetPowerOfAPlayerTypeHelperIsItsPlayers(t *testing.T) {
	for _, playerType := range []bool{true, false} {
		state, _, rts := projMatch(t, hurtProgram(), 900)
		target := Helper{Serial: 1}
		target.Context.IsHelper, target.Context.PlayerType = true, playerType
		rts[1].Helpers = []Helper{target}
		rts[0].Context.Targets = []evaluator.TargetRef{{Slot: 1, Serial: 1}}
		var all [match.MaxPlayers]FighterRuntime
		all[0], all[1] = rts[0], rts[1]
		all[1].Helpers[0].Context.Root = &all[1].Context
		team := match.TeamState{}
		team.Fighters[0], team.Fighters[1] = state.Fighters[0], state.Fighters[1]
		team.Present = 0b11
		var programs [match.MaxPlayers]FighterProgram
		m := &turnHooks{}
		attacker := all[0].Context
		m.forTurn(&team, &all, &programs, 0, 0, &attacker)
		actOnTarget(&attacker, &attacker, evaluator.TargetOp{Kind: "targetpoweradd", ID: -1, Index: -1, Value: 100})
		want := 0
		if playerType {
			want = 100
		}
		if got := all[1].Context.Power; got != want {
			t.Errorf("player type %v: P2's power %d, want %d", playerType, got, want)
		}
	}
}
