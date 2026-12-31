package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Item 117: the corner push of the attacker, Ikemen GO's checkCornerPush
// (v1.0.0, char.go:9718-9789). The screen's right edge is 100 in
// these tests.
var cornerScreen = [2]float64{-100, 100}

func cornerAttacker(off, mul float64) *evaluator.Context {
	return &evaluator.Context{CornerVelOff: off, CornerVelMul: mul}
}

func cornerGetter(x, vx float64) *evaluator.Context {
	g := &evaluator.Context{
		FighterState: match.FighterState{Position: match.Position{X: x}, Velocity: match.Velocity{X: vx}},
		StateType:    'S', MoveType: 'H', ScreenBound: true,
	}
	return g
}

func wantCornerPush(t *testing.T, gotDist, gotMul, wantDist, wantMul float64) {
	t.Helper()
	if !approx(gotDist, wantDist) || !approx(gotMul, wantMul) {
		t.Errorf("corner push = distance %v, multiplier %v, want %v and %v", gotDist, gotMul, wantDist, wantMul)
	}
}

// The fighter hit stands on the edge: the attacker is pushed by the whole
// distance, and keeps the HitDef's multiplier (char.go:9764-9780).
func TestCheckCornerPush_GetterAtTheScreenEdge_PushesTheAttackerTheWholeDistance(t *testing.T) {
	dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{cornerGetter(100, 0)}, cornerScreen, false)
	wantCornerPush(t, dist, mul, -6, 0.7)
}

// A getter that is not cornered gives no push, the multiplier still being the
// HitDef's so that the distance fades.
func TestCheckCornerPush_GetterAwayFromTheEdge_PushesNothing(t *testing.T) {
	dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{cornerGetter(60, 0)}, cornerScreen, false)
	wantCornerPush(t, dist, mul, 0, 0.7)
}

// A getter whose next step reaches the edge counts as cornered: the attacker takes the
// whole distance, whatever the getter still moves (v1.0.0, char.go:9764-9777).
func TestCheckCornerPush_GetterReachingTheEdge_PushesTheAttackerTheWholeDistance(t *testing.T) {
	for _, step := range []float64{2, 5, 20} {
		dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{cornerGetter(98, step)}, cornerScreen, false)
		wantCornerPush(t, dist, mul, -6, 0.7)
	}
}

// A negative multiplier is the default of the version of the states the attacker runs as it pushes: the friction of the
// fighter hit for an Ikemen GO character's, stand.friction standing, crouch.friction crouching (defaults 0.85 and
// 0.82), 0.7 for a MUGEN one's (char.go:9750-9761).
func TestCheckCornerPush_NegativeMultiplier_IsTheDefaultOfTheVersionOfThePusher(t *testing.T) {
	ikemen := func() *evaluator.Context {
		attacker := cornerAttacker(-6, -1)
		attacker.IkemenChar = true
		return attacker
	}
	standing := cornerGetter(100, 0)
	_, mul := checkCornerPush(ikemen(), []*evaluator.Context{standing}, cornerScreen, false)
	wantCornerPush(t, 0, mul, 0, 0.85)

	crouching := cornerGetter(100, 0)
	crouching.StateType = 'C'
	_, mul = checkCornerPush(ikemen(), []*evaluator.Context{crouching}, cornerScreen, false)
	wantCornerPush(t, 0, mul, 0, 0.82)

	_, mul = checkCornerPush(cornerAttacker(-6, -1), []*evaluator.Context{standing}, cornerScreen, false)
	wantCornerPush(t, 0, mul, 0, 0.7)
}

// An Ikemen GO attacker waits for the getter's shake to end; a MUGEN one does
// not (char.go:9743-9748).
func TestCheckCornerPush_IkemenAttackerWaitsForTheGettersShake(t *testing.T) {
	getter := cornerGetter(100, 0)
	getter.GetHit.HitShakeTime = 3
	ikemen := cornerAttacker(-6, 0.7)
	ikemen.IkemenChar = true
	dist, mul := checkCornerPush(ikemen, []*evaluator.Context{getter}, cornerScreen, false)
	wantCornerPush(t, dist, mul, 0, 1)

	dist, mul = checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{getter}, cornerScreen, false)
	wantCornerPush(t, dist, mul, -6, 0.7)
}

// Nobody hit by the attacker ends the push: a multiplier of 0 clears it
// (char.go:9783-9787).
func TestCheckCornerPush_NoGetter_ResetsTheMultiplier(t *testing.T) {
	dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), nil, cornerScreen, false)
	wantCornerPush(t, dist, mul, 0, 0)
}

// A SuperPause stops the corner push, a Pause does not (char.go:9723-9726).
func TestCheckCornerPush_DuringASuperPause_DoesNothing(t *testing.T) {
	dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{cornerGetter(100, 0)}, cornerScreen, true)
	wantCornerPush(t, dist, mul, 0, 1)
}

// A getter whose ScreenBound was lifted is not held by the edge.
func TestCheckCornerPush_GetterNotBoundToTheScreen_PushesNothing(t *testing.T) {
	getter := cornerGetter(100, 0)
	getter.ScreenBound = false
	dist, mul := checkCornerPush(cornerAttacker(-6, 0.7), []*evaluator.Context{getter}, cornerScreen, false)
	wantCornerPush(t, dist, mul, 0, 0.7)
}

// No distance, no work: the multiplier stays 1.
func TestCheckCornerPush_WithoutDistance_ChangesNothing(t *testing.T) {
	dist, mul := checkCornerPush(cornerAttacker(0, 0.7), []*evaluator.Context{cornerGetter(100, 0)}, cornerScreen, false)
	wantCornerPush(t, dist, mul, 0, 1)
}

// The kfm of the hit scenario, standing still, hits the defender standing on
// the right edge of the screen: after its hit pause the attacker is pushed back
// by the HitDef's ground.cornerpush.veloff, then by that distance times the
// multiplier of a MUGEN character, 0.7, each tick it moves (v1.0.0, char.go:9793-9866).
func TestTick_AttackerHittingAFighterAtTheScreenEdge_IsPushedBack(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "pausetime", "2, 2")
		setHitDefParam(a, "ground.cornerpush.veloff", "-10")
	})
	s.state.Fighters[match.SideP1].Velocity = match.Velocity{}
	s.runtimes[match.SideP1].Context.Velocity = match.Velocity{}
	var xs []float64
	for range 6 {
		s.tick++
		res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Screen: [2]float64{-300, 5}, Tick: s.tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s.state, s.runtimes = res.State, res.Fighters
		xs = append(xs, s.state.Fighter(match.SideP1).Position.X)
	}
	// Tick 1 hits, ticks 2 and 3 are the attacker's pause: the first moving
	// tick is 4, pushed by 10, then 7, then 4.9.
	want := []float64{0, 0, 0, -10, -17, -21.9}
	for i := range want {
		if !approx(xs[i], want[i]) {
			t.Errorf("tick %d: attacker x = %v, want %v (all: %v)", i+1, xs[i], want[i], xs)
		}
	}
}

// cornerScenario plays the hit scenario with the defender at the screen's right
// edge (distance -10) and returns the attacker's x for 6 ticks.
func cornerScenario(t *testing.T, tweak func(a, d map[int]cns.StateDef), prepare func(s *hitScenario)) ([]float64, *hitScenario) {
	t.Helper()
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "pausetime", "2, 2")
		setHitDefParam(a, "ground.cornerpush.veloff", "-10")
		if tweak != nil {
			tweak(a, d)
		}
	})
	s.state.Fighters[match.SideP1].Velocity = match.Velocity{}
	s.runtimes[match.SideP1].Context.Velocity = match.Velocity{}
	if prepare != nil {
		prepare(s)
	}
	var xs []float64
	for range 6 {
		s.tick++
		res, err := Tick(s.state, s.programs, s.runtimes, s.in, TickConfig{Bounds: testBounds(), Screen: [2]float64{-300, 5}, Tick: s.tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s.state, s.runtimes = res.State, res.Fighters
		xs = append(xs, s.state.Fighter(match.SideP1).Position.X)
	}
	return xs, s
}

// The push goes along the facing the attacker had when it hit: p1facing = -1
// turns it only afterwards (v1.0.0, char.go:11639-11649, 11696, 12037).
func TestTick_CornerPushOfAHitWithP1Facing_UsesTheFacingBeforeTheTurn(t *testing.T) {
	xs, _ := cornerScenario(t, func(a, d map[int]cns.StateDef) { setHitDefParam(a, "p1facing", "-1") }, nil)
	if !approx(xs[3], -10) {
		t.Errorf("attacker x at the first moving tick = %v, want -10 (all: %v)", xs[3], xs)
	}
}

// Every player is held by the screen again before anyone acts (v1.0.0, char.go:11788-11793, 13385-13387): the
// attacker, which acts first, is pushed even when the fighter hit asks for ScreenBound 0 at each of its turns.
func TestTick_CornerPushOfAVictimWithoutScreenBound_WhenTheAttackerActsFirst(t *testing.T) {
	held, _ := cornerScenario(t, nil, nil)
	free, _ := cornerScenario(t, func(_, d map[int]cns.StateDef) {
		for number, def := range d {
			def.Controllers = append([]cns.Controller{{Type: "ScreenBound", Triggers: []string{"1"}, Parameters: map[string]string{"value": "0", "ignorehitpause": "1"}}}, def.Controllers...)
			d[number] = def
		}
	}, nil)
	if held[5] == held[0] {
		t.Fatalf("no push at all: %v", held)
	}
	if !slices.Equal(free, held) {
		t.Errorf("attacker x %v, want %v", free, held)
	}
}

// A hit caught by any HitOverride gives no push (v1.0.0, char.go:11632-11634).
func TestTick_CornerPushOfAHitCaughtByAHitOverride_IsNotSet(t *testing.T) {
	attr, err := evaluator.ParseAttr("SCA, NA, SA, HA, NP, SP, HP, NT, ST, HT", false)
	if err != nil {
		t.Fatal(err)
	}
	xs, s := cornerScenario(t, nil, func(s *hitScenario) {
		s.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: attr, StateNo: 5000, Time: 20}
	})
	if s.ctx(match.SideP1).HitCount == 0 {
		t.Fatal("the hit did not land: the test proves nothing")
	}
	for i, x := range xs {
		if !approx(x, 0) {
			t.Errorf("tick %d: attacker x = %v, want 0 (all: %v)", i+1, x, xs)
		}
	}
}

// NoCornerPush is read from the tick the push is applied in, after the states
// ran (v1.0.0, char.go:9774-9777).
func TestTick_NoCornerPushAssertedInTheTickOfThePush_RemovesIt(t *testing.T) {
	xs, _ := cornerScenario(t, func(a, d map[int]cns.StateDef) {
		def := a[200]
		def.Controllers = append([]cns.Controller{{Type: "AssertSpecial", Parameters: map[string]string{"flag": "nocornerpush"}, Triggers: []string{"MoveContact"}}}, def.Controllers...)
		a[200] = def
	}, nil)
	for i, x := range xs {
		if !approx(x, 0) {
			t.Errorf("tick %d: attacker x = %v, want 0 (all: %v)", i+1, x, xs)
		}
	}
}

// Width and Height last through the hit pause, which settles nothing
// (v1.0.0, char.go:11997-11999).
func TestTick_WidthOfThePlayerSurvivesTheHitPause(t *testing.T) {
	// ticks 1 (the hit) and 2 (frozen): look at the width after the second one
	s2 := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "pausetime", "4, 4")
		def := a[200]
		def.Controllers = append([]cns.Controller{{Type: "Width", Parameters: map[string]string{"player": "7, 0"}, Triggers: []string{"Time = 0"}}}, def.Controllers...)
		a[200] = def
	})
	s2.step()
	s2.step()
	if got := s2.ctx(match.SideP1).Body.Width; got != [2]float64{7, 0} {
		t.Errorf("width after a tick of hit pause = %v, want [7 0]", got)
	}
}
