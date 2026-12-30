package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// explodProgram's state 0 makes an explod on its first tick with the given
// parameters (anim 100, a 4 + 4 tick animation, unless given).
func explodProgram(params map[string]string, extra ...cns.Controller) FighterProgram {
	p := map[string]string{"anim": "100"}
	for k, v := range params {
		p[k] = v
	}
	controllers := append([]cns.Controller{ctrlWith("Explod", "Time = 0", p)}, extra...)
	states := map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: controllers}}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 100, Frames: []air.Frame{{Time: 4}, {Time: 4}}},
		{Number: 101, Frames: []air.Frame{{Time: -1}}},
	}}
}

// char.go:1961-2000 setPos (postype p1): at the fighter plus pos, x toward
// its facing, y up for a negative pos y; facing the fighter's way.
func TestTick_AnExplodAppearsAtTheFighterPlusPos(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(map[string]string{"pos": "20, -30", "id": "7"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	es := all[0].Explods[match.SideP1]
	if len(es) != 1 {
		t.Fatalf("explods = %d, want 1", len(es))
	}
	e := es[0]
	if e.ID != 7 || e.Anim != 100 || e.Common || e.Position.X != 20 || e.Position.Y != 30 || e.Facing != match.FacingRight {
		t.Errorf("explod = %+v, want id 7, anim 100 own, at 20,30 facing right", e)
	}
}

// char.go:2146-2154: removetime -2 (the default) removes it once its
// animation has played; a set removetime once its time reaches it.
func TestTick_AnExplodGoesWithItsAnimationOrItsRemoveTime(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 10)
	if n := len(all[6].Explods[match.SideP1]); n != 1 {
		t.Errorf("tick 7: %d explods, want 1 (8-tick animation)", n)
	}
	if n := len(all[9].Explods[match.SideP1]); n != 0 {
		t.Errorf("tick 10: %d explods, want 0 after its animation", n)
	}
	state, progs, rts = projMatch(t, explodProgram(map[string]string{"anim": "101", "removetime": "3"}), 900)
	_, all = runProj(t, state, progs, rts, 6)
	if n := len(all[2].Explods[match.SideP1]); n != 1 {
		t.Errorf("removetime 3, tick 3: %d explods, want 1", n)
	}
	if n := len(all[4].Explods[match.SideP1]); n != 0 {
		t.Errorf("removetime 3, tick 5: %d explods, want 0", n)
	}
	state, progs, rts = projMatch(t, explodProgram(map[string]string{"anim": "101", "removetime": "-1"}), 900)
	_, all = runProj(t, state, progs, rts, 40)
	if n := len(all[39].Explods[match.SideP1]); n != 1 {
		t.Errorf("removetime -1: %d explods after 40 ticks, want 1", n)
	}
}

// char.go:2287-2300: once unbound it moves by its velocity toward its
// facing, its velocity growing by its acceleration.
func TestTick_AnExplodMovesByItsVelocity(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(map[string]string{"anim": "101", "removetime": "-1", "vel": "2, -1", "accel": "1, 0", "bindtime": "0"}), 900)
	_, all := runProj(t, state, progs, rts, 3)
	e := all[2].Explods[match.SideP1][0]
	if e.Position.X != 2+3 || e.Position.Y != 2 {
		t.Errorf("explod at %v,%v, want 5,2 (x: 2 then 3; y up 1 a tick)", e.Position.X, e.Position.Y)
	}
}

// RemoveExplod (char.go:7468) removes the fighter's explods with that id.
func TestTick_RemoveExplodRemovesThatID(t *testing.T) {
	prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3"},
		ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "4"}),
		ctrlWith("RemoveExplod", "Time = 2", map[string]string{"id": "3"}),
		ctrlWith("VarSet", "1", map[string]string{"var(0)": "NumExplod(4) * 10 + NumExplod"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	es := all[3].Explods[match.SideP1]
	if len(es) != 1 || es[0].ID != 4 {
		t.Errorf("explods = %+v, want only id 4", es)
	}
	if v := all[3].Fighters[match.SideP1].Context.Vars[0]; v != 11 {
		t.Errorf("NumExplod(4)*10 + NumExplod = %d, want 11", v)
	}
}

// An F anim is the common fightfx's (bytecode.go explod_anim): the engine
// keeps it as such for the game to draw.
func TestTick_AnFExplodIsCommon(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(map[string]string{"anim": "F60", "removetime": "5"}), 900)
	_, all := runProj(t, state, progs, rts, 1)
	es := all[0].Explods[match.SideP1]
	if len(es) != 1 || !es[0].Common || es[0].Anim != 60 {
		t.Errorf("explods = %+v, want common anim 60", es)
	}
}

// char.go:7309-7315: past ExplodMax (512, defaultConfig.ini) none is made.
func TestTick_ExplodsAreCappedAtExplodMax(t *testing.T) {
	prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1"})
	zero := prog.States[0]
	zero.Controllers[0].Triggers = []string{"1"}
	for i := 0; i < 9; i++ {
		zero.Controllers = append(zero.Controllers, zero.Controllers[0])
	}
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 60)
	if n := len(all[59].Explods[match.SideP1]); n != 512 {
		t.Errorf("explods = %d, want 512", n)
	}
}

// ModifyExplod (bytecode.go:7158-7560) changes the live explods of that id:
// here a new velocity and a remove time.
func TestTick_ModifyExplodChangesThatIDsExplods(t *testing.T) {
	prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0"},
		ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "4", "bindtime": "0"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "postype": "p1", "vel": "5, 0", "removetime": "6"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 8)
	es := all[3].Explods[match.SideP1]
	if len(es) != 2 {
		t.Fatalf("explods = %+v, want both", es)
	}
	moved, still := es[0], es[1]
	if moved.ID != 3 {
		moved, still = still, moved
	}
	if moved.Vel[0] != 5 || still.Vel[0] != 0 {
		t.Errorf("velocities: id 3 %v, id 4 %v, want 5 and 0", moved.Vel, still.Vel)
	}
	if es := all[7].Explods[match.SideP1]; len(es) != 1 || es[0].ID != 4 {
		t.Errorf("after its new remove time: %+v, want only id 4", es)
	}
}

// ModifyExplod with an index reaches that one of the explods of the id, counted from 0 in the order they were made, and none past
// the last (getMultipleExplods, v1.0.0, char.go:7029-7059): the four birds of a dizziness turn each on its own.
func TestTick_ModifyExplodsIndexChoosesOneOfThem(t *testing.T) {
	made := map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0"}
	prog := explodProgram(made,
		ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "4", "bindtime": "0"}),
		ctrlWith("Explod", "Time = 0", made),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "index": "1", "postype": "p1", "vel": "5, 0"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "-1", "index": "1", "postype": "p1", "vel": "7, 0"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "index": "2", "postype": "p1", "vel": "9, 0"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	var got []float64
	for _, e := range all[3].Explods[match.SideP1] {
		got = append(got, e.Vel[0])
	}
	if want := []float64{0, 7, 5}; !slices.Equal(got, want) {
		t.Errorf("velocities = %v, want %v", got, want)
	}
}

// RemoveExplod with an index removes that one of the explods of the id, and NumExplod no longer counts it
// (Char.removeExplod, v1.0.0, char.go:7175-7199).
func TestTick_RemoveExplodsIndexRemovesOneOfThem(t *testing.T) {
	made := func(id string) map[string]string {
		return map[string]string{"anim": "101", "removetime": "-1", "id": id, "bindtime": "0"}
	}
	prog := explodProgram(made("3"),
		ctrlWith("Explod", "Time = 0", made("4")),
		ctrlWith("Explod", "Time = 0", made("3")),
		ctrlWith("RemoveExplod", "Time = 1", map[string]string{"id": "3", "index": "1"}),
		ctrlWith("RemoveExplod", "Time = 1", map[string]string{"id": "4", "index": "1"}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(0)": "NumExplod(3) * 10 + NumExplod(4)"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	var got []int
	for _, e := range all[3].Explods[match.SideP1] {
		got = append(got, e.ID)
	}
	if want := []int{3, 4}; !slices.Equal(got, want) {
		t.Errorf("explods left = %v, want %v", got, want)
	}
	if v := all[3].Fighters[match.SideP1].Context.Vars[0]; v != 11 {
		t.Errorf("NumExplod(3), NumExplod(4) = %d, want 1 and 1", v)
	}
}

// An explod is placed when its controller runs (explod.Run, char.go:7309-7324), so a postype p2
// explod made by P2 appears where P1 stands then: P2's TargetBind of the same tick has not moved P1 yet. Its
// first update, at the end of the tick, binds it to P1 for its bindtime, 1 when not written (Explod.update,
// v1.0.0, char.go:1987-1994; the match homer-moves-1, tick 1048).
func TestTick_APostypeP2ExplodFollowsTheOpponentForItsBindTime(t *testing.T) {
	for _, tc := range []struct {
		bindTime string
		want     float64
	}{{"0", 0}, {"1", 870}, {"-1", 870}} {
		binder := explodProgram(map[string]string{"postype": "p2", "pos": "0, 0", "bindtime": tc.bindTime},
			ctrlWith("TargetBind", "1", map[string]string{"pos": "30, 0", "time": "1"}))
		state, progs, rts := projMatch(t, hurtProgram(), 900)
		progs[match.SideP2] = binder
		p2, err := binder.NewRuntime(state.Fighters[match.SideP2])
		if err != nil {
			t.Fatal(err)
		}
		p2.Context.Targets = []evaluator.TargetRef{{Slot: 0}}
		rts[match.SideP2] = p2
		rts[match.SideP1].Context.MoveType = 'H'
		final, _ := runProj(t, state, progs, rts, 1)
		if x := final.State.Fighters[match.SideP1].Position.X; x != 870 {
			t.Fatalf("P1 at x %v, want 870 (bound 30 in front of P2)", x)
		}
		es := final.Explods[match.SideP2]
		if len(es) != 1 || es[0].Position.X != tc.want {
			t.Errorf("bindtime %s: P2's explods = %+v, want one at x %v", tc.bindTime, es, tc.want)
		}
	}
}

// runProjCamera is runProj with the camera of each tick given.
func runProjCamera(t *testing.T, state *match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, cameras []evaluator.Camera) []TickResult {
	t.Helper()
	var all []TickResult
	s := *state
	for i, camera := range cameras {
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Camera: camera, Tick: i + 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		all = append(all, res)
	}
	return all
}

// char.go:1996-2003: an explod placed from a screen edge is in screen space and
// every other in stage space, unless its space parameter says otherwise.
func TestTick_AnExplodsSpaceIsItsParameterOrFollowsItsPostype(t *testing.T) {
	cases := []struct {
		params map[string]string
		want   string
	}{
		{map[string]string{"postype": "p1"}, "stage"},
		{map[string]string{"postype": "p2"}, "stage"},
		{map[string]string{"postype": "none"}, "stage"},
		{map[string]string{}, "stage"},
		{map[string]string{"postype": "left"}, "screen"},
		{map[string]string{"postype": "right"}, "screen"},
		{map[string]string{"postype": "front"}, "screen"},
		{map[string]string{"postype": "back"}, "screen"},
		{map[string]string{"postype": "left", "space": "stage"}, "stage"},
		{map[string]string{"postype": "p1", "space": "screen"}, "screen"},
		{map[string]string{"postype": "p1", "space": "Screen"}, "screen"},
		{map[string]string{"postype": "left", "space": "none"}, "screen"},
	}
	for _, c := range cases {
		state, progs, rts := projMatch(t, explodProgram(c.params), 900)
		_, all := runProj(t, state, progs, rts, 1)
		es := all[0].Explods[match.SideP1]
		if len(es) != 1 || es[0].Space != c.want {
			t.Errorf("explod %v: %+v, want space %q", c.params, es, c.want)
		}
	}
}

// ModifyExplod (bytecode.go:7218-7225, 7757-7786): an Ikemen GO character's
// space parameter sets the space; a MUGEN character's is read only along with
// a postype, which then also takes the space back to its default: the new
// postype's.
func TestTick_ModifyExplodSetsTheSpaceAsIkemenGoDoes(t *testing.T) {
	cases := []struct {
		name   string
		ikemen bool
		modify map[string]string
		want   string
	}{
		{"Ikemen GO, space alone", true, map[string]string{"space": "screen"}, "screen"},
		{"Ikemen GO, a postype alone keeps the space", true, map[string]string{"postype": "left"}, "stage"},
		{"MUGEN, space alone is locked", false, map[string]string{"space": "screen"}, "stage"},
		{"MUGEN, space with a postype", false, map[string]string{"space": "screen", "postype": "p1"}, "screen"},
		{"MUGEN, a postype takes the space back to its default", false, map[string]string{"postype": "left"}, "screen"},
	}
	for _, c := range cases {
		c.modify["id"] = "3"
		prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0"},
			ctrlWith("ModifyExplod", "Time = 1", c.modify))
		if c.ikemen {
			prog.IkemenVersion = [3]uint16{1, 0, 0}
		}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 3)
		es := all[2].Explods[match.SideP1]
		if len(es) != 1 || es[0].Space != c.want {
			t.Errorf("%s: %+v, want space %q", c.name, es, c.want)
		}
	}
}

// char.go:1986-2003, 2252-2258 and 2423-2468: with the camera at (10, -30),
// scale 1.25 and ground level 210 (the camera's left is 10 - 160 / 1.25 =
// -118), an explod in stage space from the left edge stands at that left plus
// its pos over the scale, from the right edge at the left plus its pos plus the
// screen's 320 over the scale; one in screen space stands at the centre less
// or plus 160 plus its pos, y counted from the screen's top: 210 less it above
// the ground line.
func TestTick_ExplodsFromAScreenEdgeTakeTheCamerasScaleOrTheScreenCentre(t *testing.T) {
	zoomed := evaluator.Camera{Pos: [2]float64{10, -30}, Zoom: 1.25, GroundLevel: 210}
	cases := []struct {
		name         string
		params       map[string]string
		wantX, wantY float64
	}{
		{"stage left", map[string]string{"postype": "left", "space": "stage", "pos": "8, 20"}, -118 + 8/1.25, -20},
		{"stage right", map[string]string{"postype": "right", "space": "stage", "pos": "-16, 20"}, -118 + (-16+320)/1.25, -20},
		{"screen left", map[string]string{"postype": "left", "pos": "8, 20"}, -160 + 8, 210 - 20},
		{"screen right", map[string]string{"postype": "right", "pos": "-16, 20"}, 160 - 16, 210 - 20},
		{"screen none", map[string]string{"postype": "none", "space": "screen", "pos": "8, 20"}, -160 + 8, 210 - 20},
		{"front of a fighter facing right is the right edge", map[string]string{"postype": "front", "space": "stage", "pos": "-16, 20"}, -118 + (-16+320)/1.25, -20},
		{"back of a fighter facing right is the left edge", map[string]string{"postype": "back", "space": "stage", "pos": "8, 20"}, -118 + 8/1.25, -20},
	}
	for _, c := range cases {
		state, progs, rts := projMatch(t, explodProgram(c.params), 900)
		all := runProjCamera(t, state, progs, rts, []evaluator.Camera{zoomed})
		es := all[0].Explods[match.SideP1]
		if len(es) != 1 {
			t.Fatalf("%s: explods %+v, want one", c.name, es)
		}
		if got := es[0].Position; !approx(got.X, c.wantX) || !approx(got.Y, c.wantY) {
			t.Errorf("%s: at %v, want %v, %v", c.name, got, c.wantX, c.wantY)
		}
	}
}

// char.go:2252-2258 recomputes the offset from the camera's scale on every
// update, while the edge it started from is the camera's left when it was made:
// the explod above, the camera then zoomed to 2, is at -118 + 8 / 2.
func TestTick_AStageExplodFromTheLeftEdgeFollowsTheCamerasScale(t *testing.T) {
	params := map[string]string{"postype": "left", "space": "stage", "pos": "8, 0", "anim": "101", "removetime": "-1", "bindtime": "0"}
	state, progs, rts := projMatch(t, explodProgram(params), 900)
	zoomed := evaluator.Camera{Pos: [2]float64{10, -30}, Zoom: 1.25, GroundLevel: 210}
	closer := evaluator.Camera{Pos: [2]float64{50, -30}, Zoom: 2, GroundLevel: 210}
	all := runProjCamera(t, state, progs, rts, []evaluator.Camera{zoomed, closer})
	if x := all[0].Explods[match.SideP1][0].Position.X; !approx(x, -118+8/1.25) {
		t.Fatalf("tick 1: x = %v, want %v", x, -118+8/1.25)
	}
	if x := all[1].Explods[match.SideP1][0].Position.X; !approx(x, -118+8/2.0) {
		t.Errorf("tick 2: x = %v, want %v (the camera's left of tick 1, the pos over the new scale)", x, -118+8/2.0)
	}
}

// runProjWith is runProjCamera that lets the test change the match state
// before each tick (a tick numbered from 1).
func runProjWith(t *testing.T, state *match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, cameras []evaluator.Camera, before func(tick int, s *match.MatchState, rts *[2]FighterRuntime)) []TickResult {
	t.Helper()
	var all []TickResult
	s := *state
	for i, camera := range cameras {
		if before != nil {
			before(i+1, &s, &rts)
		}
		res, err := Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Camera: camera, Tick: i + 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		all = append(all, res)
	}
	return all
}

var oneTick = []evaluator.Camera{{}}

// char.go:1963-1965, 2181-2186: a bound explod is put where its owner is
// followed (interPos) plus its pos, whose x took the owner's facing once, when
// the explod was made: the owner turning does not send it to the other side.
func TestTick_ABoundExplodFollowsItsOwnerWithoutTurningItsPosWhenTheOwnerTurns(t *testing.T) {
	prog := explodProgram(map[string]string{"pos": "20, 0", "anim": "101", "bindtime": "-1", "removetime": "-1"})
	state, progs, rts := projMatch(t, prog, 900)
	// P2 steps to the other side of P1 before tick 2: P1 turns around.
	jump := func(tick int, s *match.MatchState, rts *[2]FighterRuntime) {
		if tick == 2 {
			s.Fighters[match.SideP2].Position.X = -900
			rts[match.SideP2].Context.Position.X = -900
		}
	}
	all := runProjWith(t, state, progs, rts, []evaluator.Camera{{}, {}}, jump)
	if all[0].State.Fighters[match.SideP1].Facing != match.FacingRight || all[1].State.Fighters[match.SideP1].Facing != match.FacingLeft {
		t.Fatalf("the owner should face right in tick 1 and turn left in tick 2, got %v then %v",
			all[0].State.Fighters[match.SideP1].Facing, all[1].State.Fighters[match.SideP1].Facing)
	}
	if x := all[0].Explods[match.SideP1][0].Position.X; x != 20 {
		t.Fatalf("tick 1: x = %v, want 20", x)
	}
	if x := all[1].Explods[match.SideP1][0].Position.X; x != 20 {
		t.Errorf("tick 2, the owner turned left at 0: x = %v, want 20 (the pos x took the facing at spawn)", x)
	}
}

// char.go:2181-2186 with 13004-13016: a bound explod follows the owner's
// interPos, which the push of the tick before holds at the start of its move.
func TestTick_ABoundExplodFollowsItsOwnersInterPos(t *testing.T) {
	bound := ctrlWith("Explod", "Time = 0", map[string]string{"pos": "20, 0", "anim": "101", "bindtime": "-1", "removetime": "-1"})
	res := pushedPair(t, -4, 2, bound)
	if got := res[1].Fighters[match.SideP1].Context.Position.X; got != -10 {
		t.Fatalf("P1 x = %v, want -10", got)
	}
	if x := res[1].Explods[match.SideP1][0].Position.X; x != -6+20 {
		t.Errorf("explod x = %v, want %v (InterPos -6 plus 20)", x, -6+20)
	}
}

// char.go:1901, 1963, 2013, 2313, 2613: the base facing is the owner's for p1
// and back, P2's for p2 (v1.0.0, char.go:1768-1816; it turned before the owner
// acted) and right for the others; the explod is drawn with the product of
// it and its facing parameter, and moves by the base alone.
func TestTick_AnExplodsBaseFacingMovesItAndItsFacingParameterOnlyTurnsIt(t *testing.T) {
	prog := explodProgram(map[string]string{"facing": "-1", "vel": "5, 0", "anim": "101", "bindtime": "0", "removetime": "-1"})
	state, progs, rts := projMatch(t, prog, -900) // P2 on the left: P1 faces left
	all := runProjWith(t, state, progs, rts, []evaluator.Camera{{}, {}}, nil)
	e := all[1].Explods[match.SideP1][0]
	if e.Facing != match.FacingRight || e.Position.X != -5 {
		t.Errorf("owner left, facing -1: drawn %v at %v, want right at -5 (moved the owner's way)", e.Facing, e.Position.X)
	}
	for postype, want := range map[string]match.Facing{"front": match.FacingRight, "left": match.FacingRight, "none": match.FacingRight, "back": match.FacingLeft, "p1": match.FacingLeft, "p2": match.FacingRight} {
		state, progs, rts := projMatch(t, explodProgram(map[string]string{"postype": postype}), -900)
		all := runProjWith(t, state, progs, rts, oneTick, nil)
		if got := all[0].Explods[match.SideP1][0].Facing; got != want {
			t.Errorf("postype %s, owner facing left: facing %v, want %v", postype, got, want)
		}
	}
}

// bytecode.go:7226-7241: ModifyExplod assigns the facing parameter's sign,
// where a toggle would flip it back; a MUGEN character cannot turn an explod
// that already faces left.
func TestTick_ModifyExplodAssignsTheFacingAsIkemenGoDoes(t *testing.T) {
	cases := []struct {
		name   string
		ikemen bool
		create string
		modify map[string]string
		want   match.Facing
	}{
		{"Ikemen GO, left again stays left", true, "-1", map[string]string{"facing": "-1"}, match.FacingLeft},
		{"Ikemen GO, right turns a left one", true, "-1", map[string]string{"facing": "1"}, match.FacingRight},
		{"MUGEN, a left one cannot be turned", false, "-1", map[string]string{"facing": "1", "postype": "p1"}, match.FacingLeft},
		{"MUGEN, a right one can be turned", false, "1", map[string]string{"facing": "-1", "postype": "p1"}, match.FacingLeft},
	}
	for _, c := range cases {
		c.modify["id"] = "3"
		prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0", "facing": c.create},
			ctrlWith("ModifyExplod", "Time = 1", c.modify))
		if c.ikemen {
			prog.IkemenVersion = [3]uint16{1, 0, 0}
		}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 3)
		if es := all[2].Explods[match.SideP1]; len(es) != 1 || es[0].Facing != c.want {
			t.Errorf("%s: %+v, want facing %v", c.name, es, c.want)
		}
	}
}

// bytecode.go:7741-7782: a MUGEN character's ModifyExplod with a postype clears
// the explod's position, velocity and acceleration and gives it a bind time,
// then places it again from the new postype (setPos, char.go:1960): here on
// P2, at 900 facing left, plus 5 times its facing.
func TestTick_ModifyExplodWithAPostypePlacesTheExplodAgain(t *testing.T) {
	prog := explodProgram(map[string]string{"pos": "10, 0", "vel": "3, 0", "anim": "101", "removetime": "-1", "id": "3", "bindtime": "0"},
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "postype": "p2", "pos": "5, 0"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	e := all[1].Explods[match.SideP1][0]
	if e.Position.X != 895 || e.Vel != [2]float64{} || e.BindTime != 0 || e.Facing != match.FacingLeft {
		t.Errorf("explod = x %v vel %v bindtime %d facing %v, want 895, no velocity, 0 (its one tick is counted), left", e.Position.X, e.Vel, e.BindTime, e.Facing)
	}
}

// char.go:2012-2019: back becomes the right edge when its fighter faces left,
// and then its pos x is negated.
func TestTick_ABackExplodOfAFighterFacingLeftIsPlacedFromTheRightWithItsPosNegated(t *testing.T) {
	zoomed := []evaluator.Camera{{Pos: [2]float64{10, -30}, Zoom: 1.25, GroundLevel: 210}}
	cases := []struct {
		params map[string]string
		wantX  float64
	}{
		{map[string]string{"postype": "back", "space": "stage", "pos": "8, 0"}, -118 + (-8+320)/1.25},
		{map[string]string{"postype": "back", "pos": "8, 0"}, 160 - 8},
	}
	for _, c := range cases {
		state, progs, rts := projMatch(t, explodProgram(c.params), -900)
		all := runProjWith(t, state, progs, rts, zoomed, nil)
		if e := all[0].Explods[match.SideP1][0]; !approx(e.Position.X, c.wantX) || e.PosType != "right" {
			t.Errorf("%v: %v at %v, want right edge at %v", c.params, e.PosType, e.Position.X, c.wantX)
		}
	}
}

// Ikemen GO places an explod after the camera's step of the tick
// (system.go:2961-2977); Position uses the camera the tick began with and
// PlacedAt the camera the caller has after its step.
func TestTick_AnEdgeExplodCanBePlacedWithTheCameraAfterTheTicksStep(t *testing.T) {
	params := map[string]string{"postype": "left", "space": "stage", "pos": "8, 20"}
	state, progs, rts := projMatch(t, explodProgram(params), 900)
	zoomed := evaluator.Camera{Pos: [2]float64{10, -30}, Zoom: 1.25, GroundLevel: 210}
	all := runProjCamera(t, state, progs, rts, []evaluator.Camera{zoomed})
	e := all[0].Explods[match.SideP1][0]
	later := evaluator.Camera{Pos: [2]float64{50, -30}, Zoom: 2, GroundLevel: 210}
	if got := e.PlacedAt(later); !approx(got.X, -118+8/2.0) || !approx(got.Y, -20) {
		t.Errorf("PlacedAt = %v, want %v, -20", got, -118+8/2.0)
	}
	if !approx(e.Position.X, -118+8/1.25) {
		t.Errorf("Position = %v, want it kept at the tick's own camera, %v", e.Position.X, -118+8/1.25)
	}
}

// A helper held by a pause does not run, and one made this tick is read before
// it runs: both have the tick's camera and screen edges, as the players.
func TestTick_EveryHelperHasTheTicksCameraAndScreen(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	first := evaluator.Camera{Pos: [2]float64{1, 0}, Zoom: 1.5, GroundLevel: 200}
	second := evaluator.Camera{Pos: [2]float64{2, 0}, Zoom: 2, GroundLevel: 200}
	s := *state
	var res TickResult
	for i, camera := range []evaluator.Camera{first, second} {
		if i == 1 {
			s.PauseTime = 3
		}
		var err error
		res, err = Tick(s, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Screen: [2]float64{-100 - float64(i), 100}, Camera: camera, Tick: i + 1, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		h := res.Helpers[match.SideP1][0].Context
		if h.Camera != camera || h.ScreenLeft != -100-float64(i) || h.ScreenRight != 100 {
			t.Errorf("tick %d: helper camera %+v, screen %v, %v; want %+v, %v, 100", i+1, h.Camera, h.ScreenLeft, h.ScreenRight, camera, -100-float64(i))
		}
	}
}

// A p1 explod in screen space with a bind time counts its owner's position
// twice (char.go:1971-1974, 2181-2186, 2268-2271): the owner's x when it was
// made is its offset and the owner's interPos is its pos. The nightly shows it
// (ExplodVar pos x of such an explod = 130 with its owner at 58, which stood at
// 72 when it made it; screen_p1_bound probe, kfm_v1).
func TestTick_ABoundScreenExplodOnP1CountsItsOwnersPositionTwice(t *testing.T) {
	prog := explodProgram(map[string]string{"space": "screen", "pos": "5, 0", "anim": "101", "bindtime": "-1", "removetime": "-1"})
	state, progs, rts := projMatch(t, prog, 900)
	place := func(tick int, s *match.MatchState, rts *[2]FighterRuntime) {
		x := map[int]float64{1: 30, 2: 50}[tick]
		s.Fighters[match.SideP1].Position.X = x
		rts[match.SideP1].Context.Position.X = x
	}
	all := runProjWith(t, state, progs, rts, []evaluator.Camera{{}, {}}, place)
	if x := all[0].Explods[match.SideP1][0].Position.X; x != 30+30+5 {
		t.Errorf("tick 1: x = %v, want 65 (the owner at 30, its offset, and 30 again, its pos)", x)
	}
	if x := all[1].Explods[match.SideP1][0].Position.X; x != 50+30+5 {
		t.Errorf("tick 2: x = %v, want 85 (the owner now at 50, its x at the start 30, pos 5)", x)
	}
}

// A helper is followed (and its explods bound to it) from where its own
// movement ended, as the players are.
func TestTick_AHelpersInterPosIsWhereItsMovementEnded(t *testing.T) {
	state, progs, rts := projMatch(t, spawnerProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[1].Helpers[match.SideP1][0].Context.InterPos.X; got != 34 {
		t.Errorf("helper InterPos x = %v, want 34 (it moves 2 a tick from 30)", got)
	}
}

// char.go:1967-1992: an explod is written in its owner's space; a postype p2 one
// stands at the opponent's place converted to it. The opponent is 640 wide at x
// 100 facing right (50 in the common space): an owner of 320 puts the explod at
// 50 + pos 10 = 60, an owner of 640 (localscl 0.5) at 100 + 10 = 110.
func TestSetPos_PostypeP2OfAnotherSpace_IsConvertedToTheExplodsSpace(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	opponent := evaluator.Opponent{Valid: true, Consts: wide, FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingRight}}
	seen := evaluator.Placement{Valid: true, FighterState: opponent.FighterState, Scl: opponent.Scl()}
	camera := evaluator.Camera{Zoom: 1, GroundLevel: 220}
	for _, tc := range []struct {
		owner *evaluator.Constants
		scl   float64
		want  float64
	}{{nil, 1, 60}, {wide, 0.5, 110}} {
		e := Explod{PosType: "p2", Rel: [2]float64{10, 0}, Scl: tc.scl, RelFacing: match.FacingRight}
		owner := &evaluator.Context{Consts: tc.owner}
		setPos(&e, owner.FighterState, 0, owner.Scl(), seen, camera)
		if e.Position.X != tc.want {
			t.Errorf("owner of localscl %v: explod x = %v, want %v", tc.scl, e.Position.X, tc.want)
		}
	}
}

// A bound explod takes its owner's interPos converted to its own space,
// owner's localscl over its own (char.go:2184-2186): the owner changed space
// after the explod was made (a throw into an opponent's state), 100 in the
// owner's 0.5 is 50 in the explod's 1.
func TestUpdateExplods_BoundExplodOfAnotherSpaceThanItsOwner_FollowsTheOwnerConverted(t *testing.T) {
	rt := &FighterRuntime{}
	rt.Context.LocalScl = 0.5
	rt.Context.InterPos = match.Position{X: 100, Y: -40}
	rt.Explods = []Explod{{PosType: "p1", isBoundTo: true, BindTime: 2, RemoveTime: -1, Scl: 1}}
	updateExplods(rt, nil, FighterProgram{}, noPause, evaluator.Camera{}.OrDefault(-160, 160), 0)
	if got := rt.Explods[0].Moved; got.X != 50 || got.Y != -20 {
		t.Errorf("bound explod at %v, want 50, -20", got)
	}
}

// An explod of the stage placed from the right edge adds the game width as it
// is, 320, to its offset, whatever its owner's localcoord (char.go:2253-2257);
// only setPos's offsets divide by the localscl (char.go:1983-1990).
func TestExplodPlace_StageExplodFromTheRightEdge_AddsTheGameWidthNotDividedByItsScl(t *testing.T) {
	e := Explod{Space: "stage", PosType: "right", Rel: [2]float64{10, 0}, Scl: 0.5}
	e.place(evaluator.Camera{}.OrDefault(-160, 160))
	if e.Position.X != 330 {
		t.Errorf("explod at x %v, want 330 (10 plus the 320 of the game width)", e.Position.X)
	}
}

// Explod.setPos (char.go:1981-2039) leaves offset y at 0 for an explod from the
// screen's edge: it is counted from the top of the screen of the moment, not of
// the one it was made in. A host's first camera can have another ground: Kira
// makes the bars of her gauge on the first tick.
func TestTick_AScreenExplodStaysAtItsRowWhenTheGroundOfTheCameraChanges(t *testing.T) {
	first := evaluator.Camera{Zoom: 1, GroundLevel: 0}
	later := evaluator.Camera{Zoom: 1, GroundLevel: 190}
	for _, postype := range []string{"left", "right", "none"} {
		params := map[string]string{"postype": postype, "space": "screen", "pos": "8, 20", "removetime": "-1"}
		state, progs, rts := projMatch(t, explodProgram(params), 900)
		all := runProjCamera(t, state, progs, rts, []evaluator.Camera{first, later, later})
		es := all[2].Explods[match.SideP1]
		if len(es) != 1 {
			t.Fatalf("%s: explods %+v, want one", postype, es)
		}
		if got := es[0].Position.Y; !approx(got, 190-20) {
			t.Errorf("%s: y = %v, want %v: row 20 of a screen whose ground is at row 190", postype, got, 190-20)
		}
	}
}

// Explod.update (char.go:2151) removes an explod of remove time -2 when its
// animation loops, one of the common fightfx too; the host, which has that file,
// gives the lengths.
func TestTick_ACommonExplodGoesWhenItsAnimationEnds(t *testing.T) {
	alive := func(lengths map[int]int, tick int) int {
		prog := explodProgram(map[string]string{"anim": "F60", "removetime": "-2"})
		prog.CommonAnimLengths = lengths
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 12)
		return len(all[tick-1].Explods[match.SideP1])
	}
	if got := alive(map[int]int{60: 6}, 4); got != 1 {
		t.Errorf("an animation of 6 ticks: %d explods on tick 4, want 1", got)
	}
	if got := alive(map[int]int{60: 6}, 12); got != 0 {
		t.Errorf("an animation of 6 ticks: %d explods on tick 12, want none", got)
	}
	if got := alive(map[int]int{60: 0}, 12); got != 1 {
		t.Errorf("an animation that holds its last frame: %d explods on tick 12, want 1", got)
	}
	if got := alive(nil, 12); got != 1 {
		t.Errorf("lengths not given: %d explods on tick 12, want 1", got)
	}
}

// An animation with GO before its number is one of data/gofx/gofx.def, that the host gives with its length; the
// tag's own code makes one (tag.zss; the match tag-riesz-kirby-kfm-chaka, tick 411).
func TestTick_AnExplodOfTheGoFx(t *testing.T) {
	for _, tt := range []struct {
		name    string
		lengths map[int]int
		made    bool
	}{
		{"of a host that has none", nil, false},
		{"that the file lacks", map[int]int{5600: 76}, false},
		{"of six ticks", map[int]int{5601: 6}, true},
	} {
		prog := explodProgram(map[string]string{"anim": "GO 5600 + 1", "removetime": "-2"})
		prog.GoFxAnimLengths, prog.CommonAnims = tt.lengths, map[int]bool{1: true}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 12)
		alive := 0
		for _, tick := range all {
			for _, e := range tick.Explods[match.SideP1] {
				if !e.Common || !e.GoFx || e.Anim != 5601 {
					t.Errorf("%s: explod %+v, want animation 5601 of the gofx", tt.name, e)
				}
				alive++
			}
		}
		if (alive > 0) != tt.made || alive > 6 {
			t.Errorf("%s: alive on %d ticks", tt.name, alive)
		}
	}
}

// An explod is placed where its owner stands when the Explod controller runs
// (explod.Run, char.go:7309-7324, setPos 1960-2043), not where it stands at the
// end of the tick: the owner of this one is thrown 10 to the right by the VelSet
// before the controller's tick ends (bindtime 0, so the first update does not
// bind it to the owner either).
func TestTick_AnExplodIsPlacedFromTheOwnerWhereTheControllerRan(t *testing.T) {
	prog := explodProgram(map[string]string{"pos": "5, 0", "id": "7", "bindtime": "0"},
		ctrlWith("VelSet", "1", map[string]string{"x": "10"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	owner := all[0].State.Fighters[match.SideP1].Position.X
	e := all[0].Explods[match.SideP1][0]
	if owner != 10 || e.Position.X != 5 {
		t.Errorf("owner at %v explod at %v, want 10 and 5 (the owner stood at 0 when the controller ran)", owner, e.Position.X)
	}
}

// A bound explod whose owner is gone (a helper that was destroyed) stays where it
// was: Ikemen GO neither binds it nor moves it (char.go:2178-2201, where the
// bind finds no char and the else is not taken).
func TestUpdateExplods_ABoundExplodWhoseHelperIsGoneHoldsStill(t *testing.T) {
	e := newExplod(3)
	e.PosType, e.BindTime, e.RemoveTime, e.Vel, e.Moved = "p1", -1, -1, [2]float64{2, 0}, match.Position{X: 10, Y: 0}
	rt := &FighterRuntime{Explods: []Explod{e}}
	updateExplods(rt, nil, FighterProgram{}, noPause, evaluator.Camera{}, 0)
	if got := rt.Explods[0].Moved.X; got != 10 {
		t.Errorf("explod x = %v, want 10 (held)", got)
	}
}

// An explod of removetime -2 is listed for as many ticks as its animation lasts and gone the
// next one: its animation has had one tick of Action in the tick it is made, so loopend is set
// after the last (Explod.update, char.go:2146-2154). Dark Phoenix's 28-tick anim 7003 is
// `time 28, animtime 0` at tick 260 in the real program and gone at 261.
func TestTick_AnExplodOfRemoveTimeMinus2IsGoneTheTickAfterItsAnimationsLastOne(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(nil), 900)
	_, all := runProj(t, state, progs, rts, 10)
	if n := len(all[7].Explods[match.SideP1]); n != 1 {
		t.Errorf("tick 8: %d explods, want 1 (the 8th tick of an 8-tick animation)", n)
	}
	if n := len(all[8].Explods[match.SideP1]); n != 0 {
		t.Errorf("tick 9: %d explods, want 0", n)
	}
}

// removeongethit follows a hit that lands in the tick, through Tick: the explod its owner made
// (here in the tick it is hit) goes with it, one made in a get-hit state of an earlier tick
// stays, and a guarded hit keeps it (CSF_gethit, set by the hit and read by Explod.update after it:
// char.go:2160-2166, 11958, 14966; system.go:2976).
func TestTick_RemoveOnGetHitGoesWithTheHitOfTheTick(t *testing.T) {
	makeExplod := func(a, d map[int]cns.StateDef) {
		def := d[0]
		def.Controllers = append(slices.Clone(def.Controllers), ctrlWith("Explod", "Time = 0", map[string]string{"anim": "0", "removetime": "-1", "removeongethit": "1"}))
		d[0] = def
	}
	// The hit lands in tick 1: the explod made in the same tick goes.
	s := newHitScenario(t, makeExplod)
	s.step()
	if n := len(s.runtimes[match.SideP2].Explods); n != 0 {
		t.Errorf("hit in the tick: %d explods, want 0", n)
	}
	// Out of reach: nobody is hit, the explod stays.
	s = newHitScenario(t, makeExplod)
	s.state.Fighters[match.SideP2].Position.X = 500
	s.step()
	s.step()
	if n := len(s.runtimes[match.SideP2].Explods); n != 1 {
		t.Errorf("no hit: %d explods, want 1", n)
	}
}

// An explod whose animation is missing is removed at its next update (Explod.update,
// char.go:2136-2139).
func TestUpdateExplods_AnExplodWithAMissingAnimationGoesAtOnce(t *testing.T) {
	rt := FighterRuntime{}
	rt.Explods = []Explod{{Anim: 999, RemoveTime: -1}, {Anim: 101, RemoveTime: -1}}
	prog := FighterProgram{Animations: []air.Animation{{Number: 101, Frames: []air.Frame{{Time: -1}}}}}
	updateExplods(&rt, nil, prog, noPause, evaluator.Camera{}, 0)
	if len(rt.Explods) != 1 || rt.Explods[0].Anim != 101 {
		t.Errorf("explods %+v, want only the one with anim 101", rt.Explods)
	}
}

// An animation of total time 0 has played through at its first tick (anim.go:964-967), so an
// explod of removetime -2 on it goes at once.
func TestUpdateExplods_AnExplodOnAnAnimationOfNoTimeGoesAtOnce(t *testing.T) {
	rt := FighterRuntime{}
	rt.Explods = []Explod{{Anim: 102, RemoveTime: -2}}
	prog := FighterProgram{Animations: []air.Animation{{Number: 102, Frames: []air.Frame{{Time: 0}}}, {Number: 101, Frames: []air.Frame{{Time: -1}}}}}
	updateExplods(&rt, nil, prog, noPause, evaluator.Camera{}, 0)
	if len(rt.Explods) != 0 {
		t.Errorf("explods %d, want 0", len(rt.Explods))
	}
}

// An explod whose animation is missing, given by a ModifyExplod in the tick it is made, goes in that same
// tick: its update finds no animation (char.go:2136-2139).
func TestTick_AnExplodModifiedToAMissingAnimationGoesInTheSameTick(t *testing.T) {
	prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "5"},
		ctrlWith("ModifyExplod", "Time = 0", map[string]string{"id": "5", "anim": "999"}))
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.IkemenChar = true // ModifyExplod anim is an Ikemen GO feature
	_, all := runProj(t, state, progs, rts, 1)
	if n := len(all[0].Explods[match.SideP1]); n != 0 {
		t.Errorf("%d explods, want 0", n)
	}
}

// A hit a HitOverride keepstate catches still sets CSF_gethit (char.go:11958, after the keepstate
// branches), so the removeongethit explod of the fighter goes with it.
func TestTick_RemoveOnGetHitGoesWithAHitAKeepStateOverrideCaught(t *testing.T) {
	s := scenarioWithOverride(t, "SCA, AA", evaluator.HitOverride{StateNo: -1, KeepState: true}, func(a, d map[int]cns.StateDef) {
		def := d[0]
		def.Controllers = append(slices.Clone(def.Controllers), ctrlWith("Explod", "Time = 0", map[string]string{"anim": "0", "removetime": "-1", "removeongethit": "1"}))
		d[0] = def
	})
	s.step()
	if n := len(s.runtimes[match.SideP2].Explods); n != 0 {
		t.Errorf("%d explods, want 0", n)
	}
}

// Every fighter turns before any acts (v1.0.0, char.go:13242-13267): the first to act sees the other turned already.
func TestTick_TheFirstToActSeesTheOtherTurned(t *testing.T) {
	state, progs, rts := projMatch(t, explodProgram(map[string]string{"postype": "p2"}), -100)
	all := runProjWith(t, state, progs, rts, oneTick, nil)
	if got := all[0].State.Fighters[match.SideP2].Facing; got != match.FacingRight {
		t.Fatalf("P2, on the left, faces %v at the end of the tick, want right", got)
	}
	if got := all[0].Explods[match.SideP1][0].Facing; got != match.FacingRight {
		t.Errorf("the effect P1 puts on P2 faces %v, want P2's way, right", got)
	}
}
