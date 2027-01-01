package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func fvarSet(n, expr string) cns.Controller {
	return cns.Controller{Type: "VarSet", Triggers: []string{"1"}, Parameters: map[string]string{"fv": n, "value": expr}}
}

// The camera the caller gives is what the camera and view triggers read, for
// the fighter and, through a redirection, for its opponent (bytecode.go:2536-
// 2541, char.go:6355-6365): a camera at (10, -30), zoom 1.25, ground level 210
// puts a fighter at x 0 on the ground 118 from the left and 240/1.25 = 192
// below the top; the same numbers as the evaluator's, worked out by hand.
func TestTick_Camera_IsReadByTheCameraTriggersOfBothFighters(t *testing.T) {
	read := map[int]cns.StateDef{0: standing(0,
		fvarSet("0", "CameraZoom"), fvarSet("1", "ScreenPos X"), fvarSet("2", "ScreenPos Y"),
		fvarSet("3", "CameraPos Y"), fvarSet("4", "p2,CameraZoom"), fvarSet("5", "TopEdge"), fvarSet("6", "p2,BackEdgeDist"))}
	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 60}, Health: 1000}
	rt1, err := newRuntimeFromStates(p1, read)
	if err != nil {
		t.Fatal(err)
	}
	rt2, err := newRuntimeFromStates(p2, read)
	if err != nil {
		t.Fatal(err)
	}
	st, err := match.NewMatchState(1, 1000, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	camera := evaluator.Camera{Pos: [2]float64{10, -30}, Zoom: 1.25, GroundLevel: 210, YCorrection: -8}
	res, err := Tick(*st, [2]FighterProgram{{States: read}, {States: read}}, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{},
		TickConfig{Bounds: testBounds(), Screen: [2]float64{-100, 100}, Camera: camera, Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]float64{0: 1.25, 1: 118, 2: 192, 3: -38, 4: 1.25, 5: -198} {
		if got := res.Fighters[match.SideP1].Context.FVars[n]; float64(got) != want {
			t.Errorf("P1 fvar(%d) = %v, want %v", n, got, want)
		}
	}
	if got := res.Fighters[match.SideP2].Context.FVars[1]; float64(got) != 178 {
		t.Errorf("P2 ScreenPos X = %v, want 178 (60 from the left edge at -118)", got)
	}
	// P2 at 60 faces left: its back is the right screen edge, 100 - 60 away,
	// as P1 reads it before P2 has acted.
	if got := res.Fighters[match.SideP1].Context.FVars[6]; got != 40 {
		t.Errorf("P1 p2,BackEdgeDist = %v, want 40", got)
	}
}

// pushedPair plays ticks of two standing fighters, 0 and 20 apart before the
// first tick, P1 given the velocity vel1 before tick 2, and returns what each
// tick left (index 0 is tick 1).
func pushedPair(t *testing.T, vel1 float64, ticks int, p1Controllers ...cns.Controller) []TickResult {
	t.Helper()
	progs := [2]FighterProgram{pushProgram(p1Controllers...), pushProgram()}
	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: 0}, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 20}, Health: 1000}
	rt1, err := progs[0].NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	rt2, err := progs[1].NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	st, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	state, runtimes := *st, [2]FighterRuntime{rt1, rt2}
	var results []TickResult
	for tick := 1; tick <= ticks; tick++ {
		if tick == 2 {
			state.Fighters[match.SideP1].Velocity.X = vel1
		}
		res, err := Tick(state, progs, runtimes, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, res)
		state, runtimes = res.State, res.Fighters
	}
	return results
}

// char.go:13004-13016, 12832-12865 and 14673: the camera follows interPos,
// which is the position after the fighter's own movement and before the push
// of the same tick (the push comes after, in collision detection); a fighter
// pushed in the tick before has its interPos held at where its movement
// started, one tick; the tick after that it follows its position again.
func TestTick_InterPos_IsHeldAtTheStartOfTheMovementTheTickAfterAPush(t *testing.T) {
	res := pushedPair(t, -4, 3)
	p1 := func(tick int) *evaluator.Context { return &res[tick-1].Fighters[match.SideP1].Context }
	p2 := func(tick int) *evaluator.Context { return &res[tick-1].Fighters[match.SideP2].Context }

	// Tick 1: the fighters overlap by 12 and are pushed 6 each way after they
	// moved, so the camera still sees them at 0 and 20.
	if p1(1).Position.X != -6 || p2(1).Position.X != 26 {
		t.Fatalf("tick 1 positions = %v, %v, want -6, 26", p1(1).Position.X, p2(1).Position.X)
	}
	if p1(1).InterPos.X != 0 || p2(1).InterPos.X != 20 {
		t.Errorf("tick 1 InterPos x = %v, %v, want 0, 20 (before the push)", p1(1).InterPos.X, p2(1).InterPos.X)
	}
	// Tick 2: pushed in tick 1. P1 walks from -6 to -10, apart from P2, so
	// no push happens in tick 2; the camera still follows where each started.
	if p1(2).Position.X != -10 {
		t.Fatalf("tick 2 P1 x = %v, want -10", p1(2).Position.X)
	}
	if p1(2).InterPos.X != -6 || p2(2).InterPos.X != 26 {
		t.Errorf("tick 2 InterPos x = %v, %v, want -6, 26 (where the movement started)", p1(2).InterPos.X, p2(2).InterPos.X)
	}
	// Tick 3: not pushed in tick 2, the camera follows P1's position again.
	if p1(3).InterPos.X != p1(3).Position.X || p1(3).InterPos.X >= -10 {
		t.Errorf("tick 3 P1 InterPos x = %v with position %v, want it equal and moved on from -10", p1(3).InterPos.X, p1(3).Position.X)
	}
}

// A fresh fighter is followed where it stands (Ikemen GO sets interPos with
// the position, char.go:4053), and one in hit pause does not act: its
// interPos stays where it was (char.go:13005) while a push moves it.
func TestTick_InterPos_StartsAtTheFightersPositionAndStaysWhileItIsInHitPause(t *testing.T) {
	prog := pushProgram()
	start := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: 12, Y: 5}, Health: 1000}
	rt, err := prog.NewRuntime(start)
	if err != nil {
		t.Fatal(err)
	}
	if got := rt.Context.InterPos; got != start.Position {
		t.Errorf("a new runtime's InterPos = %v, want %v", got, start.Position)
	}
	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: 0}, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 20}, Health: 1000}
	rt1, _ := prog.NewRuntime(p1)
	rt2, _ := prog.NewRuntime(p2)
	rt1.HitPause = 3
	// Ikemen GO turns playerpush on before an unfrozen tick only: it is as the
	// fighter's last unfrozen tick left it.
	rt1.Context.PlayerPush, rt1.Context.PushAffectTeam = true, 1
	st, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Tick(*st, [2]FighterProgram{prog, prog}, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	frozen := res.Fighters[match.SideP1].Context
	if frozen.Position.X != -6 || frozen.InterPos.X != 0 {
		t.Errorf("P1 in hit pause: position %v, InterPos %v, want pushed to -6 and followed at 0", frozen.Position.X, frozen.InterPos.X)
	}
	if !frozen.Pushed {
		t.Error("P1 was pushed: Pushed should be set for the next tick")
	}
}

func landingProgram() FighterProgram {
	states := map[int]cns.StateDef{
		0:   standing(0),
		100: {Number: 100, Type: cns.StateTypeAir, Physics: "A", Ctrl: false},
		52:  {Number: 52, Type: cns.StateTypeStanding, Physics: "S", Controllers: []cns.Controller{ctrlWith("PosSet", "Time = 0", map[string]string{"y": "0"})}},
	}
	return FighterProgram{States: states, Animations: pushProgram().Animations}
}

// char.go:7778-7783, 6382-6384, 12583-12590: a PosSet moves the old position
// and interPos along with the position, so a fighter pushed in the tick before
// that lands (state 52 sets y to 0) is followed at the ground, not at the
// height it fell from.
func TestTick_InterPos_FollowsAPosSetOfTheLanding(t *testing.T) {
	prog := landingProgram()
	p1 := match.FighterState{Side: match.SideP1, StateNo: 100, Facing: match.FacingRight, Position: match.Position{X: -300, Y: 1.5}, Velocity: match.Velocity{Y: -2}, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 300}, Health: 1000}
	rt1, err := prog.NewRuntime(p1)
	if err != nil {
		t.Fatal(err)
	}
	rt2, err := prog.NewRuntime(p2)
	if err != nil {
		t.Fatal(err)
	}
	rt1.Context.Pushed = true
	st, err := match.NewMatchState(1, 0, p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Tick(*st, [2]FighterProgram{prog, prog}, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	c := res.Fighters[match.SideP1].Context
	if c.StateNo != 52 || c.Position.Y != 0 {
		t.Fatalf("P1 did not land: state %d, y %v", c.StateNo, c.Position.Y)
	}
	if c.InterPos.Y != 0 || c.InterPos.X != -300 {
		t.Errorf("InterPos = %v, want (-300, 0): x where the move started, y the PosSet's", c.InterPos)
	}
}

// char.go:14825-14826, 13005: a fighter held still (hit pause) that is pushed has
// its interPos set to where the push put it, and the camera follows it there
// in the next tick, not in the tick of the push.
func TestTick_InterPos_OfAHeldFighterIsWhereAPushPutItInTheNextTick(t *testing.T) {
	prog := pushProgram()
	p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: 0}, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 20}, Health: 1000}
	rt1, _ := prog.NewRuntime(p1)
	rt2, _ := prog.NewRuntime(p2)
	rt1.HitPause = 5
	rt1.Context.PlayerPush, rt1.Context.PushAffectTeam = true, 1
	st, _ := match.NewMatchState(1, 0, p1, p2)
	state, rts := *st, [2]FighterRuntime{rt1, rt2}
	var last evaluator.Context
	for tick := 1; tick <= 2; tick++ {
		res, err := Tick(state, [2]FighterProgram{prog, prog}, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		state, rts = res.State, res.Fighters
		last = res.Fighters[match.SideP1].Context
		if tick == 1 && last.InterPos.X != 0 {
			t.Errorf("tick 1 InterPos x = %v, want 0 (the camera read it before the push)", last.InterPos.X)
		}
	}
	if last.InterPos.X != -6 {
		t.Errorf("tick 2 InterPos x = %v, want -6 (where the push of tick 1 put it)", last.InterPos.X)
	}
}

// IsHomeTeam is teamside == sys.home (bytecode.go:3428-3429). sys.home is 1 in most modes of the
// menus and in a command line match with -loadmotif (setHomeTeam(2) of main.f_default, main.lua:2145, 1025), 0 in
// versus, training and watch, which call setHomeTeam(1) after it. Haohmaru (CVS)'s `[State -2, 3]` sets its AI flag var(59)
// on `IsHomeTeam && RoundState = 0 && Pos X > 0` (scan 1 p09, scan 2 p06).
func TestTick_IsHomeTeam_FollowsTheConfiguredHomeSide(t *testing.T) {
	read := map[int]cns.StateDef{0: standing(0, fvarSet("0", "IsHomeTeam"))}
	for _, c := range []struct {
		home           int
		wantP1, wantP2 float64
	}{{0, 1, 0}, {1, 0, 1}} {
		p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000}
		p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 60}, Health: 1000}
		rt1, err := newRuntimeFromStates(p1, read)
		if err != nil {
			t.Fatal(err)
		}
		rt2, err := newRuntimeFromStates(p2, read)
		if err != nil {
			t.Fatal(err)
		}
		st, err := match.NewMatchState(1, 1000, p1, p2)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Tick(*st, [2]FighterProgram{{States: read}, {States: read}}, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{},
			TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, HomeSide: c.home})
		if err != nil {
			t.Fatal(err)
		}
		got1 := float64(res.Fighters[match.SideP1].Context.FVars[0])
		got2 := float64(res.Fighters[match.SideP2].Context.FVars[0])
		if got1 != c.wantP1 || got2 != c.wantP2 {
			t.Errorf("home side %d: IsHomeTeam P1 %v P2 %v, want %v and %v", c.home, got1, got2, c.wantP1, c.wantP2)
		}
	}
}

// Every fighter reads the number of the match, its own and through a redirection.
func TestTick_MatchNo_IsTheOneOfTheConfiguration(t *testing.T) {
	read := map[int]cns.StateDef{0: standing(0, fvarSet("0", "MatchNo * 10 + (P2, MatchNo)"))}
	for _, c := range []struct {
		matchNo int
		want    float64
	}{{0, 11}, {1, 11}, {3, 33}} {
		p1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Health: 1000}
		p2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 60}, Health: 1000}
		rt1, err := newRuntimeFromStates(p1, read)
		if err != nil {
			t.Fatal(err)
		}
		rt2, err := newRuntimeFromStates(p2, read)
		if err != nil {
			t.Fatal(err)
		}
		st, err := match.NewMatchState(1, 1000, p1, p2)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Tick(*st, [2]FighterProgram{{States: read}, {States: read}}, [2]FighterRuntime{rt1, rt2}, [2]input.TickInput{},
			TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, MatchNo: c.matchNo})
		if err != nil {
			t.Fatal(err)
		}
		got1 := float64(res.Fighters[match.SideP1].Context.FVars[0])
		got2 := float64(res.Fighters[match.SideP2].Context.FVars[0])
		if got1 != c.want || got2 != c.want {
			t.Errorf("match %d: P1 reads %v, P2 %v, want %v", c.matchNo, got1, got2, c.want)
		}
	}
}

// system.go:2933-2974: the camera moves, and holds the fighters between its new edges, once the hits are resolved:
// a P2 out of reach that the camera brings within reach is not hit in that tick.
func TestTick_TheCameraMovesAfterTheHits(t *testing.T) {
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", nil), 70)
	follow := func([match.MaxPlayers]CameraTarget) [2]float64 { return [2]float64{-62, 62} }
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Screen: [2]float64{-160, 160}, FollowCamera: follow, Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	p2 := res.Fighters[match.SideP2].Context
	if p2.Position.X != 62 || p2.GetHit.Active {
		t.Errorf("P2 at %v, hit %v, want it held at 62 and not hit (P1's box ends at 60, P2's starts at 65)", p2.Position.X, p2.GetHit.Active)
	}
}

// The camera follows a helper whose ScreenBound puts it on it (track, v1.0.0, char.go:12256-12310):
// bardock-vs-natsu of the collection moves its view through one.
func TestTick_TheCameraIsGivenTheHelpersItFollows(t *testing.T) {
	prog := spawnerProgram(map[string]string{"pos": "-50, 0"})
	helper := prog.States[1000]
	helper.Controllers = append(helper.Controllers, ctrlWith("ScreenBound", "1", map[string]string{"value": "0", "movecamera": "1, 0"}))
	prog.States[1000] = helper
	state, progs, rts := projMatch(t, prog, 70)
	var seen [match.MaxPlayers]CameraTarget
	follow := func(targets [match.MaxPlayers]CameraTarget) [2]float64 {
		seen = targets
		return [2]float64{-160, 160}
	}
	_, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Screen: [2]float64{-160, 160}, FollowCamera: follow, Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if len(seen[0].Helpers) != 1 || len(seen[1].Helpers) != 0 {
		t.Fatalf("helpers followed = %+v and %+v, want P1's only", seen[0].Helpers, seen[1].Helpers)
	}
	got := seen[0].Helpers[0]
	if got.InterPos.X > seen[0].InterPos.X-40 || got.MoveCamera != [2]bool{true, false} {
		t.Errorf("helper at %v, camera %v, want it well behind its player at %v, followed on x", got.InterPos.X, got.MoveCamera, seen[0].InterPos.X)
	}
}
