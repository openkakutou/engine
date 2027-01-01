package engine

import (
	"github.com/openkakutou/character/air"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// hitAt plays one tick of P1's HitDef, its hit box reaching 60 in front and behind, against P2 at x, with the controllers
// given in the state of P1 and of P2, and tells whether P2 was hit.
func hitAt(t *testing.T, x float64, own, theirs []string, ownParams, theirParams []map[string]string) bool {
	t.Helper()
	p1 := timedHitProgram("Time = 0", nil, controllersOf(own, ownParams)...)
	p2 := hurtProgramWith(controllersOf(theirs, theirParams)...)
	state, progs, rts := projMatch(t, p1, x)
	progs[1] = p2
	rt2, err := p2.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	res, _ := runProj(t, state, progs, rts, 1)
	return res.Fighters[match.SideP2].Context.GetHit.Active
}

func controllersOf(types []string, params []map[string]string) []cns.Controller {
	var out []cns.Controller
	for i, typ := range types {
		out = append(out, ctrlWith(typ, "1", params[i]))
	}
	return out
}

// A TransformClsn scale multiplies the boxes of the fighter for the tick: a hit box reaching 60 reaches 120, and the hurt box
// 100 away is touched (the scale of the boxes, v1.0.0, char.go:7827-7848).
func TestTick_TransformClsnScale_ScalesTheBoxesThatHit(t *testing.T) {
	if hitAt(t, 100, nil, nil, nil, nil) {
		t.Fatal("P2 is hit at 100 with no scale: the test proves nothing")
	}
	scale := []map[string]string{{"scale": "2, 1"}}
	if !hitAt(t, 100, []string{"TransformClsn"}, nil, scale, nil) {
		t.Error("P2 not hit with a hit box scaled by 2")
	}
	scale = []map[string]string{{"scale": "0.5"}}
	if hitAt(t, 40, []string{"TransformClsn"}, nil, scale, nil) {
		t.Error("P2 hit at 40 with a hit box scaled by 0.5, which then reaches 30 less the 5 of its hurt box")
	}
}

// An angle turns the boxes around their fighter: a hit box that reaches 60 in front and 50 up, turned by 90, reaches 50
// behind and 60 up and down, and no longer touches a hurt box 30 in front.
func TestTick_TransformClsnAngle_TurnsTheBoxesThatHit(t *testing.T) {
	if !hitAt(t, 30, nil, nil, nil, nil) {
		t.Fatal("P2 is not hit at 30 with no angle: the test proves nothing")
	}
	if hitAt(t, 30, []string{"TransformClsn"}, nil, []map[string]string{{"angle": "90"}}, nil) {
		t.Error("P2 hit at 30 with a hit box turned by 90")
	}
}

// An OverrideClsn of a fighter's own Clsn2 takes it away: nothing hits it (rect of zeros, index -1).
func TestTick_OverrideClsn_TakesTheHurtBoxAway(t *testing.T) {
	if !hitAt(t, 30, nil, nil, nil, nil) {
		t.Fatal("P2 is not hit at 30 with no override: the test proves nothing")
	}
	away := []map[string]string{{"group": "Clsn2", "index": "-1", "rect": "0, 0, 0, 0"}}
	if hitAt(t, 30, nil, []string{"OverrideClsn"}, nil, away) {
		t.Error("P2 hit with no hurt box")
	}
	moved := []map[string]string{{"group": "Clsn2", "index": "0", "rect": "200, -50, 210, 0"}}
	if hitAt(t, 30, nil, []string{"OverrideClsn"}, nil, moved) {
		t.Error("P2 hit with its hurt box moved 200 away")
	}
	added := []map[string]string{{"group": "Clsn2", "index": "1", "rect": "-5, -50, 5, 0"}}
	if !hitAt(t, 30, nil, []string{"OverrideClsn"}, nil, added) {
		t.Error("P2 not hit with a hurt box added to its own")
	}
}

// The angle and the boxes last the tick of the fighter that made them: the next tick starts over (char.go:11864-11867). The
// scale of the boxes does not: only a TransformClsn that writes a scale and a change of animation refresh it (char.go:4685,
// bytecode.go:14947), so the one given stays while the animation stays.
func TestTick_ClsnChanges_TheScaleOutlivesTheTickAndTheRestDoesNot(t *testing.T) {
	once := ctrlWith("TransformClsn", "Time = 0", map[string]string{"scale": "2", "angle": "10"})
	once2 := ctrlWith("OverrideClsn", "Time = 0", map[string]string{"group": "Clsn1", "index": "-1"})
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", nil, once, once2), 300)
	res, all := runProj(t, state, progs, rts, 3)
	first := all[0].Fighters[match.SideP1].Context
	if !first.ClsnChanges.Scaled || first.ClsnChanges.Angle != 10 || len(first.ClsnChanges.Overrides) != 1 || first.ClsnScaleKept.Mul != [2]float64{2, 1} {
		t.Fatalf("changes after the tick that made them: %+v, scale kept %+v", first.ClsnChanges, first.ClsnScaleKept)
	}
	after := res.Fighters[match.SideP1].Context
	if after.ClsnChanges.Scaled || after.ClsnChanges.Angle != 0 || len(after.ClsnChanges.Overrides) != 0 {
		t.Errorf("changes two ticks later: %+v, want none", after.ClsnChanges)
	}
	if after.ClsnScaleKept != first.ClsnScaleKept {
		t.Errorf("scale of the boxes two ticks later %+v, want the %+v it was given", after.ClsnScaleKept, first.ClsnScaleKept)
	}
}

// A scale given in one tick still makes the hit box reach further in the next ones.
func TestTick_TransformClsnScale_StillScalesTheBoxesOfTheNextTick(t *testing.T) {
	once := ctrlWith("TransformClsn", "GameTime = 0", map[string]string{"scale": "2, 1"})
	p1 := timedHitProgram("Time = 1", nil, once)
	p2 := hurtProgramWith()
	state, progs, rts := projMatch(t, p1, 100)
	progs[1] = p2
	rt2, err := p2.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	res, _ := runProj(t, state, progs, rts, 2)
	if !res.Fighters[match.SideP2].Context.GetHit.Active {
		t.Error("P2 at 100 not hit by a hit box whose scale of 2 was given a tick before")
	}
}

// A fighter whose size box an OverrideClsn took away pushes nobody, and is pushed by nobody (getAnySizeBox, v1.0.0,
// char.go:13875-13880).
func TestPushFighters_AFighterWithoutASizeBox_PushesNobody(t *testing.T) {
	p1, p2 := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	p1.ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 3, Index: -1}}
	a, b := runPush(p1, p2, testBounds())
	wantXs(t, a, b, 0, 20)
}

// A size box that an OverrideClsn narrows is the one that pushes.
func TestPushFighters_ANarrowedSizeBox_PushesLess(t *testing.T) {
	p1, p2 := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
	p1.ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 3, Index: 0, Rect: [4]float64{-16, -60, 2, 0}}}
	a, b := runPush(p1, p2, testBounds())
	if !(a == 0 && b == 20) {
		// the boxes [-16, 2] and [4, 36] no longer overlap: nobody moves
		t.Errorf("positions %v and %v, want 0 and 20", a, b)
	}
}

// The push takes the Clsn2 an OverrideClsn changed and the angle a TransformClsn gave (clsnCheck, v1.0.0, char.go:10417-10520):
// two fighters whose size boxes overlap and whose thin Clsn2 are apart push nobody, and are pushed when the boxes reach.
func TestPushFighters_TheClsn2ThatTouchIsTheChangedOne(t *testing.T) {
	thin := air.Frame{Clsn2: []air.ClsnBox{{Left: -5, Top: -60, Right: 5, Bottom: 0}}}
	push := func(change func(p1 *evaluator.Context)) (float64, float64) {
		p1, p2 := pushCtx(0, 0, match.FacingRight, 'S'), pushCtx(20, 0, match.FacingLeft, 'S')
		change(&p1)
		pushFighters(&p1, &p2, [2]air.Frame{thin, thin}, limitsOf(testBounds()), [2]float64{})
		return p1.Position.X, p2.Position.X
	}
	for _, c := range []struct {
		name   string
		change func(p1 *evaluator.Context)
		moves  bool
	}{
		{"as they are", func(*evaluator.Context) {}, false},
		{"a Clsn2 that reaches", func(p1 *evaluator.Context) {
			p1.ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 2, Index: 0, Rect: [4]float64{-5, -60, 25, 0}}}
		}, true},
		{"a Clsn2 that reaches, taken away", func(p1 *evaluator.Context) {
			p1.ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 2, Index: -1}}
		}, false},
		{"a Clsn2 turned by -90 degrees", func(p1 *evaluator.Context) { p1.ClsnChanges.Angle = -90 }, true},
	} {
		a, b := push(c.change)
		if moved := a != 0 || b != 20; moved != c.moves {
			t.Errorf("%s: positions %v and %v, moved %v, want %v", c.name, a, b, moved, c.moves)
		}
	}
}

// The angle and the boxes start over in a hit pause as in any tick (char.go:11864-11867, below the reset that a hit pause
// skips); the scale that was kept stays.
func TestTick_ClsnChanges_StartOverInAHitPause(t *testing.T) {
	state, progs, rts := projMatch(t, timedHitProgram("Time = 99", nil), 300)
	rts[0].HitPause = 3
	rts[0].Context.ClsnChanges = evaluator.ClsnChanges{Scaled: true, ScaleMul: [2]float64{2, 2}, Angle: 10, Overrides: []evaluator.ClsnOverride{{Group: 1, Index: -1}}}
	rts[0].Context.ClsnScaleKept = evaluator.ClsnScaleKept{Mul: [2]float64{2, 2}, Set: true}
	res, _ := runProj(t, state, progs, rts, 1)
	got := res.Fighters[match.SideP1].Context
	if got.ClsnChanges.Scaled || got.ClsnChanges.Angle != 0 || len(got.ClsnChanges.Overrides) != 0 {
		t.Errorf("changes after a tick in a hit pause: %+v, want none", got.ClsnChanges)
	}
	if !got.ClsnScaleKept.Set {
		t.Error("the scale kept was forgotten in the hit pause")
	}
}

// swapP2 puts prog in the place of P2's program and gives it a new runtime.
func swapP2(t *testing.T, state *match.MatchState, progs *[2]FighterProgram, rts *[2]FighterRuntime, prog FighterProgram) {
	t.Helper()
	progs[1] = prog
	rt, err := prog.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
}

// A projectile meets the changed boxes of the fighter it hits: one whose Clsn2 an OverrideClsn took away, or moved off the
// projectile's way, is not hit (char.go:14453-14464, getClsn 10211-10290).
func TestTick_OverrideClsn_TakesTheHurtBoxAwayFromAProjectile(t *testing.T) {
	for _, c := range []struct {
		name    string
		params  map[string]string
		wantHit bool
	}{
		{"no override", nil, true},
		{"its hurt box taken away", map[string]string{"group": "Clsn2", "index": "-1", "rect": "0, 0, 0, 0"}, false},
		{"its hurt box moved off", map[string]string{"group": "Clsn2", "index": "0", "rect": "200, -50, 210, 0"}, false},
		{"a hurt box added to its own", map[string]string{"group": "Clsn2", "index": "1", "rect": "-5, -50, 5, 0"}, true},
	} {
		victim := hurtProgram()
		if c.params != nil {
			victim = hurtProgramWith(ctrlWith("OverrideClsn", "1", c.params))
		}
		state, progs, rts := projMatch(t, casterProgram(nil), 60)
		swapP2(t, state, &progs, &rts, victim)
		res, _ := runProj(t, state, progs, rts, 20)
		if hit := res.State.Fighters[1].Health < 1000; hit != c.wantHit {
			t.Errorf("%s: P2 hit %v, want %v", c.name, hit, c.wantHit)
		}
	}
}

// A HitDef with the hitflag P cancels the projectile its hit box touches, and the hit box is the changed one: with the Clsn1
// of the fighter taken away, the projectile flies on (char.go:14481-14495).
func TestTick_OverrideClsn_TakesTheHitBoxAwayFromAHitDefThatCancelsProjectiles(t *testing.T) {
	for _, c := range []struct {
		name          string
		override      []cns.Controller
		wantCancelled bool
	}{
		{"no override", nil, true},
		{"its hit box taken away", []cns.Controller{ctrlWith("OverrideClsn", "1", map[string]string{"group": "Clsn1", "index": "-1", "rect": "0, 0, 0, 0"})}, false},
	} {
		thrower := casterProgram(nil)
		thrower.Animations[1] = air.Animation{Number: 100, Frames: []air.Frame{{Time: -1, Clsn1: projBox, Clsn2: projBox}}}
		state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"hitflag": "MAFP"}, c.override...), 100)
		swapP2(t, state, &progs, &rts, thrower)
		_, all := runProj(t, state, progs, rts, 20)
		cancelled := false
		for _, res := range all {
			for _, p := range res.Fighters[match.SideP2].Projectiles {
				cancelled = cancelled || p.Status == ProjectileCancelled
			}
		}
		if cancelled != c.wantCancelled {
			t.Errorf("%s: projectile cancelled %v, want %v", c.name, cancelled, c.wantCancelled)
		}
	}
}
