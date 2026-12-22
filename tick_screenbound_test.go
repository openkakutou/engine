package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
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
		screenBound(&ctx, [2]float64{-160, 160})
		if ctx.Position.X != want {
			t.Errorf("x %v -> %v, want %v", x, ctx.Position.X, want)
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
	spawnHelpers(parent, spawner, 0, prog, evaluator.Opponent{}, nil)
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
