package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// char.go:10322-10336 xScreenBound: with the screen edges the game gives,
// a fighter walking toward one stops on it (widthEdge 0, the default).
func TestTick_AFighterWalkingIntoTheScreenEdgeStopsOnIt(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	edge := m.state.Fighters[match.SideP1].Position.X + 10
	screen := [2]float64{edge - 300, edge}
	for range 60 {
		m.tick++
		result, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
			TickConfig{Bounds: testBounds(), Screen: screen, Tick: m.tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		m.state, m.runtimes = result.State, result.Fighters
	}
	if x := m.state.Fighters[match.SideP1].Position.X; x != edge {
		t.Errorf("x after walking 60 ticks = %v, want stopped on the screen edge %v", x, edge)
	}
	if x := m.runtimes[match.SideP1].Context.Position.X; x != edge {
		t.Errorf("runtime x = %v, want %v", x, edge)
	}
}

func TestTick_WithoutScreenTheStageBoundsStillHold(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	start := m.state.Fighters[match.SideP1].Position.X
	for range 30 {
		if err := m.step(input.TickInput{Right: true}); err != nil {
			t.Fatal(err)
		}
	}
	if x := m.state.Fighters[match.SideP1].Position.X; x <= start+10 {
		t.Errorf("x = %v: without a screen the fighter walks past %v", x, start+10)
	}
}

// char.go:10336: the screen's edges are in the common space; a fighter of 640
// (localscl 0.5) is kept between -160 / 0.5 = -320 and 160 / 0.5 = 320.
func TestScreenBound_FighterOf640_IsKeptBetweenTheEdgesOverItsLocalScl(t *testing.T) {
	consts, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	for x, want := range map[float64]float64{400: 320, -400: -320, 100: 100} {
		ctx := evaluator.Context{Consts: consts, ScreenBound: true}
		ctx.Position.X = x
		rt := FighterRuntime{Context: ctx}
		holdInside(&rt, limitsOf(testBounds()), [2]float64{-160, 160})
		if got := rt.Context.Position.X; got != want {
			t.Errorf("x %v -> %v, want %v", x, got, want)
		}
	}
}

// system.go:2958-2972: the camera moves once the fighters have moved, and the
// clamp uses its new edges. FollowCamera gives them: a fighter walking while
// the camera eases outward, the previous tick's edges (Screen) one step behind,
// stops on the edge the camera has reached (-70 + 10).
func TestTick_FollowCameraGivesTheEdgesTheFightersAreClampedWith(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	start := m.state.Fighters[match.SideP1].Position.X
	edge, newEdge := start+3, start+10
	calls := 0
	for range 60 {
		m.tick++
		result, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
			TickConfig{Bounds: testBounds(), Screen: [2]float64{edge - 300, edge}, Tick: m.tick, ComboWindow: 60,
				FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
					calls++
					if !targets[0].Present || !targets[1].Present || targets[2].Present {
						t.Errorf("targets = %+v, want slots 0 and 1 present", targets)
					}
					edge = min(edge+1, newEdge)
					return [2]float64{edge - 300, edge}
				}})
		if err != nil {
			t.Fatal(err)
		}
		m.state, m.runtimes = result.State, result.Fighters
	}
	if x := m.state.Fighters[match.SideP1].Position.X; x != newEdge {
		t.Errorf("x = %v, want stopped on the returned edge %v", x, newEdge)
	}
	if calls != 60 {
		t.Errorf("FollowCamera called %d times, want once a tick (60)", calls)
	}
}

// char.go:12728 and system.go:2974: a fighter is clamped twice a tick, when it
// has moved with the edges of the tick before and again with the camera's new
// ones. A fighter thrown past the old edge stops there although the camera,
// which follows it, moves its edge out in the same tick (Kira's throw at the
// screen's right edge: x 155.75, not the unclamped 156.7).
func TestTick_AFighterIsClampedByTheEdgesOfThePreviousTickBeforeTheCameraMoves(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	edge := m.state.Fighters[match.SideP1].Position.X + 1
	m.tick++
	result, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
		TickConfig{Bounds: testBounds(), Screen: [2]float64{edge - 300, edge}, Tick: m.tick, ComboWindow: 60,
			FollowCamera: func([match.MaxPlayers]CameraTarget) [2]float64 {
				return [2]float64{edge + 5 - 300, edge + 5}
			}})
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		m.state, m.runtimes = result.State, result.Fighters
		m.tick++
		result, err = Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
			TickConfig{Bounds: testBounds(), Screen: [2]float64{edge - 300, edge}, Tick: m.tick, ComboWindow: 60,
				FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
					if got := targets[0].InterPos.X; got > edge {
						t.Errorf("the camera follows x = %v, want no further than the clamped %v", got, edge)
					}
					return [2]float64{edge + 5 - 300, edge + 5}
				}})
		if err != nil {
			t.Fatal(err)
		}
		if x := result.State.Fighters[match.SideP1].Position.X; x > edge {
			t.Fatalf("x = %v, want no further than the previous tick's edge %v", x, edge)
		}
	}
}

// char.go:12832-12873: the camera reads a fighter's position and speed times
// its localscl: a fighter written in 640 by 480 at x -140 with speed 4 is at
// -70 and moves 2 in the common space the screen edges are in.
func TestTick_CameraTargetOf640Fighter_IsInTheCommonSpace(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef).WithLocalcoord(640, 480)
	m := newE2EMatch(t, prog)
	fighter := &m.state.Fighters[match.SideP1]
	fighter.Position.X = -140
	m.runtimes[match.SideP1].Context.Position.X = -140
	m.runtimes[match.SideP1].Context.Velocity.X = 4
	var got CameraTarget
	m.tick++
	_, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Tick: m.tick, ComboWindow: 60,
			FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
				got = targets[match.SideP1]
				return [2]float64{}
			}})
	if err != nil {
		t.Fatal(err)
	}
	if got.InterPos.X < -71 || got.InterPos.X > -69 {
		t.Errorf("InterPos.X = %v, want about -70 (-140 times 0.5)", got.InterPos.X)
	}
}

// char.go:12728, 12892: the player is clamped to the screen when its own
// actions end, before a helper bound to it reads its position: the helper
// stands on the edge the parent was stopped on, not on the place the parent
// would have walked to.
func TestTick_AHelperBoundToItsParentAtTheScreenEdgeFollowsTheClampedParent(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	edge := m.state.Fighters[match.SideP1].Position.X + 1
	parent := &m.runtimes[match.SideP1]
	spawner := &evaluator.Context{NewHelpers: []evaluator.HelperSpawn{{ID: 1, StateNo: 0, PosType: "p1", Facing: 1}}}
	spawnHelpers(parent, spawner, 0, prog, nil, new(int32))
	if len(parent.Helpers) != 1 {
		t.Fatalf("%d helpers, want 1", len(parent.Helpers))
	}
	parent.Helpers[0].Context.Bind = evaluator.HelperBind{Time: 100}
	m.tick++
	result, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
		TickConfig{Bounds: testBounds(), Screen: [2]float64{edge - 300, edge}, Tick: m.tick, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	p := result.Fighters[match.SideP1]
	if p.Context.Position.X != edge {
		t.Fatalf("parent at %v, want stopped on the edge %v", p.Context.Position.X, edge)
	}
	if got := p.Helpers[0].Context.Position.X; got != edge {
		t.Errorf("bound helper at %v, want the parent's clamped %v", got, edge)
	}
}

// char.go:12728, 14080-14084: a fighter is clamped to the screen at the end of
// its own actionRun, so a fighter that acts after it reads it on the edge,
// not where its velocity took it (Kira's homing read the distance to P2 that
// way, seed 15 tick 437). An attacking P2 runs first: at 99 facing left with
// VelSet x = -5 (toward the edge 100), it is on 100 when the idle P1 at -50 reads P2Dist X.
func TestTick_AFighterActingAfterAnotherReadsItClampedToTheScreenEdge(t *testing.T) {
	p1States := map[int]cns.StateDef{0: standing(0, recordVar("0", "P2Dist X"))}
	p2States := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: []cns.Controller{
		{Type: "VelSet", Triggers: []string{"1"}, Parameters: map[string]string{"x": "-5"}},
	}}}
	fighters := [2]match.FighterState{
		{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: -50}, Health: 1000},
		{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 99}, Health: 1000},
	}
	progs := [2]FighterProgram{{States: p1States}, {States: p2States}}
	var runtimes [2]FighterRuntime
	for side := range runtimes {
		rt, err := NewFighterRuntime(fighters[side], progs[side].States)
		if err != nil {
			t.Fatal(err)
		}
		runtimes[side] = rt
	}
	state, err := match.NewMatchState(1, 1000, fighters[match.SideP1], fighters[match.SideP2])
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-200, 100}, Tick: 1, ComboWindow: 60}
	// A first tick puts P2 in its attack; the second is the one read.
	first, err := Tick(*state, progs, runtimes, [2]input.TickInput{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Tick = 2
	second, err := Tick(first.State, progs, first.Fighters, [2]input.TickInput{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := second.Fighters[match.SideP1].Context.Vars[0]; got != 150 {
		t.Errorf("P1 read P2Dist X = %d, want 150 (P2 clamped on the edge 100)", got)
	}
}

// A Width controller's edge widths keep the body inside the screen: the front one
// on the side the fighter faces, the back one behind it (xScreenBound,
// char.go:10323-10337). Recorded in Ranko (seed 16), whose dash state 1050 writes
// `Width value = 25, 0`: facing left she stopped 25 short of the left edge.
func TestScreenBound_TheEdgeWidthsKeepTheBodyInsideTheScreen(t *testing.T) {
	for _, tc := range []struct {
		facing   match.Facing
		x        float64
		want     float64
		describe string
	}{
		{match.FacingLeft, -300, -270 + 25, "left, the front 25 against the left edge"},
		{match.FacingLeft, 300, 270, "left, the back 0 against the right edge"},
		{match.FacingRight, -300, -270, "right, the back 0 against the left edge"},
		{match.FacingRight, 300, 270 - 25, "right, the front 25 against the right edge"},
	} {
		ctx := evaluator.Context{ScreenBound: true}
		ctx.Facing, ctx.Position.X, ctx.Body.Edge = tc.facing, tc.x, [2]float64{25, 0}
		rt := FighterRuntime{Context: ctx}
		holdInside(&rt, limitsOf(testBounds()), [2]float64{-270, 270})
		if got := rt.Context.Position.X; got != tc.want {
			t.Errorf("%s: x %v, want %v", tc.describe, got, tc.want)
		}
	}
}

// The camera follows the body, not the point (char.go:12826-12835): the target it is
// given has the fighter's edges, its position less or plus the width edges of the Width
// controller, the front one on the side it faces.
func TestTick_TheCameraTargetHasTheFightersWidthEdges(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("Width", "1", map[string]string{"edge": "25, 5"}))
	state, progs, rts := projMatch(t, prog, 900)
	var got [match.MaxPlayers]CameraTarget
	_, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Screen: [2]float64{-1000, 1000}, Tick: 1, ComboWindow: 60,
		FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
			got = targets
			return [2]float64{-1000, 1000}
		}})
	if err != nil {
		t.Fatal(err)
	}
	// P1 at 0 facing right: 5 behind it on the left, 25 in front on the right.
	if got[0].Left != -5 || got[0].Right != 25 {
		t.Errorf("P1 edges %v to %v, want -5 to 25", got[0].Left, got[0].Right)
	}
	if got[1].Left != got[1].InterPos.X || got[1].Right != got[1].InterPos.X {
		t.Errorf("P2 without a Width: edges %v to %v, want its position %v", got[1].Left, got[1].Right, got[1].InterPos.X)
	}
}

// The stage's limits hold a fighter whatever ScreenBound says, unless ScreenBound's own stagebound lets it out for the
// tick (v1.0.0, char.go:10043-10045, 11789; bytecode.go:10252-10257): the clamp of the screen and the one of the
// stage are two.
func TestTick_TheStageHoldsAFighter_UnlessItsStageBoundIsZero(t *testing.T) {
	walk := ctrlWith("VelSet", "1", map[string]string{"x": "-20"}) // it faces P2, on its left
	for _, tc := range []struct {
		name   string
		params map[string]string
		want   float64
	}{
		{"held by both", nil, 160},
		{"value 0", map[string]string{"value": "0"}, 160},
		{"value 0, stagebound 1", map[string]string{"value": "0", "stagebound": "1"}, 160},
		{"value 0, stagebound 0", map[string]string{"value": "0", "stagebound": "0"}, 170},
	} {
		ctrls := []cns.Controller{walk}
		if tc.params != nil {
			ctrls = append(ctrls, ctrlWith("ScreenBound", "1", tc.params))
		}
		state, progs, rts := projMatch(t, pushProgram(ctrls...), 0)
		state.Fighters[0].Position.X = 150
		cfg := TickConfig{Bounds: &stage.StageBoundaries{Left: -160, Right: 160}, Screen: [2]float64{-100, 220}, Tick: 1, ComboWindow: 60}
		res, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.State.Fighters[0].Position.X; got != tc.want {
			t.Errorf("%s: at %v, want %v", tc.name, got, tc.want)
		}
	}
}

// stagebound 0 lasts the tick it is asked in: the next one starts held again (v1.0.0, char.go:11789).
func TestTick_AFighterThatLeftTheStage_IsBroughtBackOnceItNoLongerAsksForIt(t *testing.T) {
	prog := pushProgram(ctrlWith("VelSet", "1", map[string]string{"x": "-5"}), // it faces P2, on its left

		ctrlWith("ScreenBound", "Time < 2", map[string]string{"value": "0", "stagebound": "0"}))
	state, progs, rts := projMatch(t, prog, 0)
	state.Fighters[0].Position.X = 200
	for tick, want := range []float64{205, 210, 200} {
		res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: &stage.StageBoundaries{Left: -200, Right: 200}, Tick: tick + 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		state, rts = &res.State, res.Fighters
		if got := state.Fighters[0].Position.X; got != want {
			t.Errorf("tick %d: at %v, want %v", tick+1, got, want)
		}
	}
}

// A fighter bound past the stage is brought back when the tick ends (v1.0.0, system.go:2918), not held by the
// screen or not.
func TestTick_AFighterBoundPastTheStage_EndsTheTickInsideIt(t *testing.T) {
	bound := pushProgram(ctrlWith("ScreenBound", "1", map[string]string{"value": "0"}), ctrlWith("PlayerPush", "1", map[string]string{"value": "0"}))
	state, progs, rts := projMatch(t, bound, 140)
	progs[1] = pushProgram()
	state.Fighters[0].Position.X, state.Fighters[1].Facing = 150, match.FacingRight
	rt, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	rts[0].Context.GetHit.Bind = evaluator.TargetBind{Held: true, Slot: 1, Time: -1, X: 60}
	rts[0].Context.MoveType = 'H'
	rts[1].Context.Targets = []evaluator.TargetRef{{Slot: 0}}
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: &stage.StageBoundaries{Left: -160, Right: 160}, Screen: [2]float64{-100, 220}, Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.State.Fighters[0].Position.X; got != 160 {
		t.Errorf("the bound fighter at %v, want 160", got)
	}
}

// The two clamps as xScreenBound makes them (v1.0.0, char.go:10031-10051): a fighter on standby is not held by the
// screen, and the stage's clamp comes second.
func TestHeldX_TheScreenThenTheStage(t *testing.T) {
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}
	for _, tc := range []struct {
		name string
		ctx  evaluator.Context
		want float64
	}{
		{"both", evaluator.Context{ScreenBound: true, StageBound: true}, 50},
		{"on standby", evaluator.Context{ScreenBound: true, StageBound: true, Standby: true}, 100},
		{"the screen alone", evaluator.Context{ScreenBound: true}, 50},
		{"the stage alone", evaluator.Context{StageBound: true}, 100},
		{"neither", evaluator.Context{}, 130},
	} {
		tc.ctx.Position.X = 130
		if got := heldX(&tc.ctx, limitsOf(bounds), [2]float64{-50, 50}); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	far := evaluator.Context{ScreenBound: true, StageBound: true}
	if got := heldX(&far, limitsOf(bounds), [2]float64{120, 200}); got != 100 {
		t.Errorf("a screen past the stage: %v, want the stage's 100", got)
	}
}
