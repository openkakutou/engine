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
// clamp uses its new edges. FollowCamera gives them: the fighter stops on the
// edge it returns (-70 + 10), not on Screen's, which is the tick before's.
func TestTick_FollowCameraGivesTheEdgesTheFightersAreClampedWith(t *testing.T) {
	prog := loadReferenceProgram(t, kfmCnsDef)
	m := newE2EMatch(t, prog)
	start := m.state.Fighters[match.SideP1].Position.X
	oldEdge, newEdge := start+3, start+10
	calls := 0
	for range 60 {
		m.tick++
		result, err := Tick(m.state, m.programs, m.runtimes, [2]input.TickInput{match.SideP1: {Right: true}},
			TickConfig{Bounds: testBounds(), Screen: [2]float64{oldEdge - 300, oldEdge}, Tick: m.tick, ComboWindow: 60,
				FollowCamera: func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
					calls++
					if !targets[0].Present || !targets[1].Present || targets[2].Present {
						t.Errorf("targets = %+v, want slots 0 and 1 present", targets)
					}
					return [2]float64{newEdge - 300, newEdge}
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
