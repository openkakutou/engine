package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// hitInOneTick plays one tick in which P1's HitDef, with params, meets P2 as prepare
// left it, and returns P2.
func hitInOneTick(t *testing.T, params map[string]string, prepare func(attacker, defender *FighterRuntime)) evaluator.Context {
	t.Helper()
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", params), 20)
	prepare(&rts[0], &rts[1])
	state.Fighters[1] = rts[1].Context.FighterState
	res, _ := runProj(t, state, progs, rts, 1)
	return res.Fighters[match.SideP2].Context
}

// The times the fighter hit the ground in the combo survive the next hit of it, guarded or not
// (selectiveReset, char.go:1244-1274): the second bounce then halves the lie-down time (12955-12967).
func TestTick_AHitKeepsTheFallCountOfTheCombo(t *testing.T) {
	p2 := hitInOneTick(t, nil, func(_, defender *FighterRuntime) {
		defender.Context.MoveType, defender.Context.GetHit.Fall, defender.Context.GetHit.FallCount = 'H', true, 1
	})
	if !p2.GetHit.Active || p2.GetHit.FallCount != 1 {
		t.Errorf("hit %v, fall count %d after it, want 1", p2.GetHit.Active, p2.GetHit.FallCount)
	}
}

// GetHitVar(hitcount) counts the hits of the combo, not a guard, which leaves it (char.go:11464, 11715-11817):
// Donkey Kong scales his damage by the count his enemy reads.
func TestTick_AGuardedHitLeavesTheHitCountOfTheCombo(t *testing.T) {
	for _, c := range []struct {
		name             string
		guarding, inHit  bool
		guardedBefore    bool
		before, wantHits int
	}{
		{"a guard", true, false, false, 3, 3},
		{"the first hit", false, false, false, 3, 1},
		{"a hit of the combo", false, true, false, 3, 4},
		{"a hit after a guard", false, true, true, 3, 1},
	} {
		p2 := hitInOneTick(t, map[string]string{"guardflag": "MA"}, func(_, defender *FighterRuntime) {
			ctx := &defender.Context
			ctx.GetHit.HitCount, ctx.GetHit.Guarded = c.before, c.guardedBefore
			if c.guarding {
				ctx.StateNo, ctx.Guarding = 130, true
			}
			if c.inHit {
				ctx.MoveType = 'H'
			}
		})
		if p2.GetHit.HitCount != c.wantHits || p2.GetHit.Guarded != c.guarding {
			t.Errorf("%s: hit count %d (guarded %v), want %d", c.name, p2.GetHit.HitCount, p2.GetHit.Guarded, c.wantHits)
		}
	}
}

// The boxes stand where the fighter is drawn: size.draw.offset and the Offset controller move them (offsetX,
// offsetY, char.go:10440-10446, 10943-10948). Dabura's draw.offset of 0, -1 lifts his by 1.
func TestTick_TheBoxesFollowTheDrawingOffset(t *testing.T) {
	for _, c := range []struct {
		name   string
		offset string
		wants  bool
	}{{"in reach by 1", "", true}, {"drawn 2 further", "-2, 0", false}} {
		// The hit box reaches 60 before P1, the hurt box starts 5 before P2.
		state, progs, rts := projMatch(t, timedHitProgram("Time = 0", nil), 64)
		if c.offset != "" {
			consts, err := evaluator.ParseConstantFilesAt(320, 240, strings.NewReader("[Size]\ndraw.offset = "+c.offset+"\n"))
			if err != nil {
				t.Fatal(err)
			}
			rts[1].Context.Consts, progs[1].Constants = consts, consts
		}
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP2].Context.GetHit.Active; got != c.wants {
			t.Errorf("%s: hit %v, want %v", c.name, got, c.wants)
		}
	}
}

// char.go:11179-11190, 12215-12228: a MUGEN fighter hits a falling target again only with the juggle points its
// state costs (the StateDef's juggle) left on it, out of data.airjuggle, 15; one that is no target of its is
// hit whatever it costs. The cost is taken when the target falls before or after the hit.
func TestTick_AJuggleCostsPointsThatRunOut(t *testing.T) {
	for _, c := range []struct {
		name     string
		juggle   int
		left     int // of a target; none when it is below 0
		falling  bool
		hits     bool
		wantLeft int
	}{
		{"a cost it can pay", 4, 10, true, true, 6},
		{"a cost it cannot", 11, 10, true, false, 10},
		{"no target yet", 20, -1, true, true, -5},
		{"a target on its feet pays nothing", 4, 10, false, true, 10},
		{"but must be paid for", 11, 10, false, false, 10},
	} {
		prog := timedHitProgram("Time = 0", nil)
		def := prog.States[0]
		def.MoveType, def.Juggle = cns.MoveTypeAttack, c.juggle
		prog.States[0] = def
		state, progs, rts := projMatch(t, prog, 20)
		ctx := &rts[1].Context
		ctx.MoveType, ctx.GetHit.Fall = 'H', c.falling
		if c.left >= 0 {
			rts[0].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
			ctx.TargetedBy = []evaluator.TargetedBy{{Juggle: c.left}}
		}
		res, _ := runProj(t, state, progs, rts, 1)
		p2 := res.Fighters[match.SideP2].Context
		if hit := p2.GetHit.Active; hit != c.hits {
			t.Errorf("%s: hit %v, want %v", c.name, hit, c.hits)
			continue
		}
		if got := p2.TargetedBy[0].Juggle; got != c.wantLeft {
			t.Errorf("%s: %d points left, want %d", c.name, got, c.wantLeft)
		}
	}
}

// attrCheck, char.go:11037-11065: no attack reaches a fighter in its unhittable time, a chainid needs the id of the
// last hit, a nochainid refuses it when this attacker gave it. The time counts down each tick.
func TestTick_UnhittableTimeAndChainIDsRefuseAHit(t *testing.T) {
	for _, c := range []struct {
		name       string
		params     map[string]string
		unhittable int
		hits       bool
	}{
		{"unhittable for this tick", nil, 2, false},
		{"its last tick is over", nil, 1, true},
		{"chained from the last hit", map[string]string{"chainid": "7"}, 0, true},
		{"chained from another", map[string]string{"chainid": "8"}, 0, false},
		{"not after the last hit", map[string]string{"nochainid": "8, 7"}, 0, false},
		{"not after another", map[string]string{"nochainid": "8"}, 0, true},
	} {
		p2 := hitInOneTick(t, c.params, func(attacker, defender *FighterRuntime) {
			attacker.Context.Targets = []evaluator.TargetRef{{Slot: 1}}
			ctx := &defender.Context
			ctx.MoveType, ctx.TargetedBy = 'H', []evaluator.TargetedBy{{Juggle: 15}}
			ctx.GetHit.HitID, ctx.UnhittableTime = 7, c.unhittable
		})
		if got := p2.GetHit.Active; got != c.hits {
			t.Errorf("%s: hit %v, want %v", c.name, got, c.hits)
		}
	}
}

// char.go:1062-1078, 11746-11748, 14370-14372: a throw makes both fighters unhittable for its pausetime and a tick.
func TestTick_AThrowMakesBothFightersUnhittable(t *testing.T) {
	state, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"attr": "S, NT", "pausetime": "3, 5"}), 20)
	res, _ := runProj(t, state, progs, rts, 1)
	a, d := res.Fighters[0].Context.UnhittableTime, res.Fighters[1].Context.UnhittableTime
	if a != 4 || d != 4 {
		t.Errorf("unhittable for %d and %d ticks, want 4 and 4", a, d)
	}
}

// clsnTradeCheck, char.go:11294-11300: an attack of a higher priority beats another only when it could land itself:
// P2's, whose hitflag does not take a standing fighter, leaves P1's to hit.
func TestTick_AHigherPriorityThatCannotLandBeatsNothing(t *testing.T) {
	for _, c := range []struct {
		hitflag string
		hit     [2]bool
	}{{"MA", [2]bool{true, false}}, {"A", [2]bool{false, true}}} {
		progs := [2]FighterProgram{timedHitProgram("Time = 0", map[string]string{"priority": "3"}), timedHitProgram("Time = 0", map[string]string{"priority": "5", "hitflag": c.hitflag})}
		for i := range progs {
			progs[i].Animations[0].Frames[0].Clsn2 = progs[i].Animations[0].Frames[0].Clsn1
		}
		res := tickPairFor(t, progs, [2]match.FighterState{{Health: 1000}, {Side: match.SideP2, Position: match.Position{X: 40}, Facing: match.FacingLeft, Health: 1000}}, 0, 1)
		got := [2]bool{res.Fighters[0].Context.GetHit.Active, res.Fighters[1].Context.GetHit.Active}
		if got != c.hit {
			t.Errorf("P2's hitflag %s: hit %v, want %v", c.hitflag, got, c.hit)
		}
	}
}

// Helpers are hit like players (hitDetectionPlayer takes every char for a getter, char.go:14143): they take their
// damage and go to their get-hit state, no power given; Jill's zombie and Temari's fan are.
func TestTick_AHelperIsHitLikeAPlayer(t *testing.T) {
	prog := spawnerProgram(map[string]string{"pos": "40, 0"})
	st := prog.States[1000]
	st.Controllers = nil
	prog.States[1000] = st
	prog.States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
	prog.Animations[1].Frames[0].Clsn1, prog.Animations[1].Frames[0].Clsn2 = nil, projBox
	attacker := timedHitProgram("Time = 1", map[string]string{"pausetime": "0, 4", "damage": "30"})
	state, progs, rts := projMatch(t, prog, 80)
	progs[1] = attacker
	rt, err := attacker.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt
	res, all := runProj(t, state, progs, rts, 3)
	if h := all[1].Helpers[match.SideP1][0].Context; h.StateNo != 5000 || h.MoveType != 'H' {
		t.Fatalf("helper in state %d, move type %c after the hit, want 5000 and H", h.StateNo, h.MoveType)
	}
	h := res.Helpers[match.SideP1][0].Context
	if h.Health != 970 || h.Power != 0 {
		t.Errorf("helper with a life of %d and a power of %d, want 970 and 0", h.Health, h.Power)
	}
	if want := []evaluator.TargetRef{{Slot: 0, Serial: h.HelperSerial}}; !slices.Equal(res.Fighters[1].Context.Targets, want) {
		t.Errorf("P2's targets %v, want %v", res.Fighters[1].Context.Targets, want)
	}
}

// char.go:1046-1054, 11827-11912: a hit leaves the fighter between mindist and maxdist of its attacker, or at snap,
// the tick after, once it has acted. Kirby's stone snaps the fighter under the ground up to 2 above it.
func TestTick_AHitSnapsTheFighterToItsDistanceFromTheAttacker(t *testing.T) {
	for _, c := range []struct {
		params map[string]string
		x, y   float64 // y up
	}{
		{map[string]string{"snap": "30, -2"}, 30, 2},
		{map[string]string{"mindist": "10, 0"}, 20, 0},
		{map[string]string{"mindist": "35"}, 35, 0},
		{map[string]string{"maxdist": "12, -5"}, 12, 5},
	} {
		c.params["pausetime"], c.params["ground.velocity"] = "0, 5", "0"
		state, progs, rts := projMatch(t, timedHitProgram("Time = 0", c.params), 20)
		progs[1].States[5000] = cns.StateDef{Number: 5000, Type: cns.StateTypeStanding, MoveType: "H"}
		_, all := runProj(t, state, progs, rts, 2)
		if x := all[0].Fighters[1].Context.Position.X; x != 20 {
			t.Errorf("%v: at %v in the tick of the hit, want 20", c.params, x)
		}
		if got := all[1].Fighters[1].Context.Position; got.X != c.x || got.Y != c.y {
			t.Errorf("%v: at %v, want %v, %v", c.params, got, c.x, c.y)
		}
	}
}

// char.go:12607-12610, 13055-13061: a fighter a pause or a hit pause holds keeps the boxes of the frame it last
// acted in, though its animation stepped to the next at the end of that tick.
func TestTick_AHeldFighterKeepsTheBoxesOfTheFrameItActedIn(t *testing.T) {
	for _, hitPause := range []bool{false, true} {
		victim := hurtProgram()
		far, near := []air.ClsnBox{{Left: 500, Top: -50, Right: 510, Bottom: 0}}, []air.ClsnBox{{Left: -5, Top: -50, Right: 5, Bottom: 0}}
		victim.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 2, Clsn2: far}, {Time: -1, Clsn2: near}}}}
		state, progs, rts := projMatch(t, timedHitProgram("Time = 2", nil), 20)
		progs[1] = victim
		rt, err := victim.NewRuntime(state.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		rts[1] = rt
		first, _ := runProj(t, state, progs, rts, 2)
		s, held := first.State, first.Fighters
		held[1].HitPause = 0
		if hitPause {
			held[1].HitPause = 2
		} else {
			s.PauseTime, held[0].PauseMoveTime = 2, 9
		}
		res, all := runProj(t, &s, progs, held, 4)
		if all[0].Fighters[1].Context.GetHit.Active || all[1].Fighters[1].Context.GetHit.Active {
			t.Errorf("hit pause %v: hit while held, by a frame it has not shown", hitPause)
		}
		if !res.Fighters[1].Context.GetHit.Active {
			t.Errorf("hit pause %v: never hit once free", hitPause)
		}
	}
}

// char.go:6893-6908, 13213-13227; bytecode.go:5107-5115: a change of state in the hit pause of a MUGEN character
// leaves the persistent counters as they are and is made once, its controller skipped until the pause is over.
// B. Jenet's projectile comes back into its state at each hit and counts that hit once. As long as the change waits to be entered the state runs twice a tick (v1.0.0,
// char.go:11990-11994; the match drill-persistent).
func TestTick_AStateEnteredInAHitPauseKeepsItsPersistentCounters(t *testing.T) {
	always := []string{"1"}
	prog := hurtProgram()
	state := prog.States[0]
	state.Controllers = []cns.Controller{
		{Type: "VarAdd", Triggers: always, Parameters: map[string]string{"var(0)": "1", "persistent": "0", "ignorehitpause": "1"}},
		{Type: "ChangeState", Triggers: append(always, "HitPauseTime > 0"), Parameters: map[string]string{"value": "0", "ignorehitpause": "1"}},
		{Type: "VarAdd", Triggers: always, Parameters: map[string]string{"var(1)": "1", "ignorehitpause": "1"}},
	}
	prog.States[0] = state
	s, progs, rts := projMatch(t, prog, 20)
	rts[0].HitPause, rts[0].Context.HitPauseTime = 3, 3
	_, all := runProj(t, s, progs, rts, 4)
	for tick, want := range [][2]int32{{1, 2}, {1, 4}, {1, 6}, {2, 7}} {
		vars := all[tick].Fighters[0].Context.Vars
		if got := [2]int32{int32(vars[0]), int32(vars[1])}; got != want {
			t.Errorf("tick %d: var(0) and var(1) %v, want %v", tick+1, got, want)
		}
	}
}

// The state an opponent gives (TargetState) in the fighter's own hit pause finds the counters of the one before
// it, by place, corrected for its own controllers (v1.0.0, char.go:6632-6672, 6680-6702): where a persistent = 0
// one ran, one of another persistent runs as if it had not, and where one still waited for its persistent, one of
// persistent = 0 never runs.
func TestTick_AStateGivenInAHitPauseHasTheCountersOfTheOneBeforeCorrected(t *testing.T) {
	always := []string{"1"}
	add := func(v, persistent string) cns.Controller {
		return cns.Controller{Type: "VarAdd", Triggers: always, Parameters: map[string]string{v: "1", "persistent": persistent}}
	}
	for _, c := range []struct {
		name          string
		pause         int
		before, given string
		want          [2]int32
	}{
		{"persistent 0 then 1, no hit pause", 0, "0", "1", [2]int32{6, 6}},
		{"persistent 0 then 1", 1, "0", "1", [2]int32{6, 6}},
		{"persistent 0 then 2", 1, "0", "2", [2]int32{3, 6}},
		{"persistent 4 then 0, no hit pause", 0, "4", "0", [2]int32{1, 6}},
		{"persistent 4 then 0", 1, "4", "0", [2]int32{0, 6}},
		{"persistent 0 then 0", 1, "0", "0", [2]int32{0, 6}},
	} {
		t.Run(c.name, func(t *testing.T) {
			prog := hurtProgram()
			state := prog.States[0]
			state.Controllers = []cns.Controller{add("var(5)", c.before), add("var(6)", "1")}
			prog.States[0] = state
			prog.States[40] = standing(40, add("var(0)", c.given), add("var(1)", "1"))
			s, progs, rts := projMatch(t, prog, 20)
			first, _ := runProj(t, s, progs, rts, 1)
			held := first.Fighters
			held[0].HitPause, held[0].Context.HitPauseTime = c.pause, c.pause
			pendGivenState(&held[0].Context, 40)
			first.State.Fighters[0] = held[0].Context.FighterState
			res, _ := runProj(t, &first.State, progs, held, 6+c.pause)
			vars := res.Fighters[0].Context.Vars
			if got := [2]int32{int32(vars[0]), int32(vars[1])}; got != c.want {
				t.Errorf("var(0) and var(1) %v, want %v", got, c.want)
			}
		})
	}
}

// The counters past the last controller of the state given are gone, for the states after it too (the copy into
// a table of the state's own length, v1.0.0, char.go:6654-6655).
func TestTick_AShorterStateGivenInAHitPauseDropsTheCountersPastItsEnd(t *testing.T) {
	once := map[string]string{"var(0)": "1", "persistent": "0", "ignorehitpause": "1"}
	null := cns.Controller{Type: "Null", Triggers: []string{"1"}, Parameters: map[string]string{"ignorehitpause": "1"}}
	prog := hurtProgram()
	state := prog.States[0]
	state.Controllers = []cns.Controller{null, {Type: "VarAdd", Triggers: []string{"1"}, Parameters: once}}
	prog.States[0] = state
	prog.States[40] = standing(40, null)
	s, progs, rts := projMatch(t, prog, 20)
	rts[0].HitPause, rts[0].Context.HitPauseTime = 9, 9
	res, _ := runProj(t, s, progs, rts, 1)
	for _, number := range []int{40, 0} {
		held := res.Fighters
		pendGivenState(&held[0].Context, number)
		res.State.Fighters[0] = held[0].Context.FighterState
		res, _ = runProj(t, &res.State, progs, held, 1)
	}
	if got := res.Fighters[0].Context.Vars[0]; got != 2 {
		t.Errorf("the persistent = 0 controller ran %d times, want 2: state 40, of one controller, dropped its counter", got)
	}
}

// Played again from the state kept before the change, the tick corrects the counters again: the correction is
// not left in the runtime it was given.
func TestTick_CountersCorrectedInAHitPause_PlayedAgainFromAKeptState(t *testing.T) {
	prog := hurtProgram()
	state := prog.States[0]
	state.Controllers = []cns.Controller{{Type: "VarAdd", Triggers: []string{"1"}, Parameters: map[string]string{"var(5)": "1", "persistent": "0"}}}
	prog.States[0] = state
	prog.States[40] = standing(40, cns.Controller{Type: "VarAdd", Triggers: []string{"1"}, Parameters: map[string]string{"var(0)": "1"}})
	s, progs, rts := projMatch(t, prog, 20)
	first, _ := runProj(t, s, progs, rts, 1)
	kept := first.Fighters
	kept[0].HitPause, kept[0].Context.HitPauseTime = 2, 2
	pendGivenState(&kept[0].Context, 40)
	first.State.Fighters[0] = kept[0].Context.FighterState
	for range 2 {
		start := first.State
		res, _ := runProj(t, &start, progs, kept, 4)
		if got := res.Fighters[0].Context.Vars[0]; got != 2 {
			t.Errorf("var(0) %d, want 2", got)
		}
	}
}

// char.go:9384-9400, 12393-12400: a helper's Pause holds everyone but itself for its move time, as a player's
// does. Batman's slow motion is a helper that pauses one tick in three.
func TestTick_AHelpersPauseHoldsTheOthers(t *testing.T) {
	maker := pushProgram(cns.Controller{Type: "Helper", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"id": "5", "stateno": "50"}},
		cns.Controller{Type: "VarAdd", Triggers: []string{"1"}, Parameters: map[string]string{"var(0)": "1"}})
	maker.States[50] = standing(50, cns.Controller{Type: "Pause", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"time": "3", "movetime": "1"}},
		cns.Controller{Type: "VarAdd", Triggers: []string{"1"}, Parameters: map[string]string{"var(0)": "1"}})
	s, progs, rts := projMatch(t, maker, 200)
	_, all := runProj(t, s, progs, rts, 5)
	for tick, want := range [][2]int32{{1, 1}, {1, 2}, {1, 2}, {1, 2}, {2, 3}} {
		root := &all[tick].Fighters[0]
		if got := [2]int32{int32(root.Context.Vars[0]), int32(root.Helpers[0].Context.Vars[0])}; got != want {
			t.Errorf("tick %d: the player and its helper acted %v times, want %v", tick+1, got, want)
		}
	}
}

// char.go:9421-9424: a SuperPause makes its fighter unhittable from the tick it is asked in, one that does not
// ask for it leaves it as it was.
func TestTick_ASuperPauseMakesItsFighterUnhittableInItsOwnTick(t *testing.T) {
	for unhittable, hit := range map[string]bool{"0": true, "1": false} {
		s, progs, rts := projMatch(t, timedHitProgram("Time = 0", nil), 20)
		progs[1] = hurtProgram(cns.Controller{Type: "SuperPause", Triggers: []string{"Time = 0"}, Parameters: map[string]string{"time": "10", "unhittable": unhittable}})
		rt, err := progs[1].NewRuntime(s.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		rts[1] = rt
		res, _ := runProj(t, s, progs, rts, 1)
		if got := res.Fighters[1].Context.GetHit.Active; got != hit {
			t.Errorf("unhittable %s: hit %v, want %v", unhittable, got, hit)
		}
	}
}

// char.go:13231-13242: a key shortens the lie-down once the hits of the tick are resolved: the time the hit gives, not
// the one it replaces.
func TestTick_AKeyShortensTheLieDownOfTheHitOfItsTick(t *testing.T) {
	victim := hurtProgram()
	lying := victim.States[0]
	lying.Type, lying.MoveType = "L", "H"
	victim.States[0] = lying
	s, progs, rts := projMatch(t, timedHitProgram("Time = 0", map[string]string{"hitflag": "MAFD", "down.recovertime": "100"}), 20)
	progs[1] = victim
	rt, err := victim.NewRuntime(s.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.GetHit.DownRecoverTime = 200 // one already lying down keeps the shorter of the two (char.go:11823-11830)
	rts[1] = rt
	res, err := Tick(*s, progs, rts, [2]input.TickInput{1: {Buttons: map[string]bool{"a": true}}}, TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if g := res.Fighters[1].Context.GetHit; !g.Active || g.DownRecoverTime >= 100 || g.DownRecoverTime < 50 {
		t.Errorf("hit %v, lies down %d ticks, want 50 to 99", g.Active, g.DownRecoverTime)
	}
}

// char.go:9384-9440: a pause is buffered as its controller runs: one a helper asks for as it destroys itself holds.
func TestTick_ThePauseOfAHelperThatDestroysItselfHolds(t *testing.T) {
	for _, c := range []struct {
		pause          cns.Controller
		pauseT, superT int
		wantPower      int
	}{
		{ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "20", "poweradd": "300", "anim": "-1"}), 0, 20, 300},
		{ctrlWith("Pause", "Time = 0", map[string]string{"time": "15"}), 15, 0, 0},
	} {
		maker := pushProgram(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "50"}))
		maker.States[50] = standing(50, c.pause, ctrlWith("DestroySelf", "Time = 0", nil))
		s, progs, rts := projMatch(t, maker, 200)
		res, _ := runProj(t, s, progs, rts, 1)
		if len(res.Helpers[0]) != 0 {
			t.Fatalf("%s: the helper is still there", c.pause.Type)
		}
		if res.State.PauseTime != c.pauseT || res.State.SuperTime != c.superT || res.State.Fighters[0].Power != c.wantPower {
			t.Errorf("%s: pause %d, super pause %d, power %d, want %d, %d and %d", c.pause.Type, res.State.PauseTime, res.State.SuperTime, res.State.Fighters[0].Power, c.pauseT, c.superT, c.wantPower)
		}
	}
}

// char.go:12423-12441: what a fighter asserted, and where its Offset puts it, are taken back as each action begins, a hit
// pause's too, but those of a WinMUGEN character, which its hit pause keeps, the flags of the whole match excepted.
func TestTick_AHitPauseKeepsTheFlagsOfAWinMugenCharacter(t *testing.T) {
	for _, c := range []struct {
		version [2]int
		ikemen  bool
		keeps   bool
	}{{[2]int{0, 5}, false, true}, {[2]int{1, 0}, false, false}, {[2]int{0, 5}, true, false}} {
		prog := hurtProgramWith(
			ctrlWith("AssertSpecial", "Time = 0", map[string]string{"flag": "noautoturn", "flag2": "nobg", "flag3": "runfirst"}),
			ctrlWith("Offset", "Time = 0", map[string]string{"x": "5"}))
		s, progs, rts := projMatch(t, prog, 200)
		rts[0].Context.MugenVersion, rts[0].Context.IkemenChar = c.version, c.ikemen
		first, _ := runProj(t, s, progs, rts, 1)
		held := first.Fighters
		held[0].HitPause = 2
		_, all := runProj(t, &first.State, progs, held, 3)
		for tick, want := range []bool{c.keeps, c.keeps, false} {
			ctx := &all[tick].Fighters[0].Context
			if got := ctx.Asserted.Has("noautoturn"); got != want || (ctx.DrawOffset[0] != 0) != want {
				t.Errorf("version %v, Ikemen GO %v, tick %d: asserted %v, offset %v, want kept %v", c.version, c.ikemen, tick+1, got, ctx.DrawOffset[0], want)
			}
			if ctx.Asserted.Has("nobg") || ctx.Asserted.Has("runfirst") {
				t.Errorf("version %v, tick %d: a flag of the match or of the run order is kept", c.version, tick+1)
			}
		}
	}
}

// bytecode.go:5136-5143: so does the count of a persistent = 4: the controller at its place in the state given waits for
// what is left of it, whatever its own persistent.
func TestTick_AStateGivenInAHitPauseWaitsForTheCountsOfTheOneBefore(t *testing.T) {
	always := []string{"1"}
	add := func(v, persistent string) cns.Controller {
		return cns.Controller{Type: "VarAdd", Triggers: always, Parameters: map[string]string{v: "1", "persistent": persistent}}
	}
	for _, c := range []struct {
		pause int
		want  [2]int32
	}{{0, [2]int32{6, 6}}, {1, [2]int32{3, 6}}} {
		prog := hurtProgram()
		state := prog.States[0]
		state.Controllers = []cns.Controller{add("var(5)", "4"), add("var(6)", "1")}
		prog.States[0] = state
		prog.States[40] = standing(40, add("var(0)", "1"), add("var(1)", "1"))
		s, progs, rts := projMatch(t, prog, 20)
		first, _ := runProj(t, s, progs, rts, 1)
		held := first.Fighters
		held[0].HitPause, held[0].Context.HitPauseTime = c.pause, c.pause
		pendGivenState(&held[0].Context, 40)
		first.State.Fighters[0] = held[0].Context.FighterState
		res, _ := runProj(t, &first.State, progs, held, 6+c.pause)
		vars := res.Fighters[0].Context.Vars
		if got := [2]int32{int32(vars[0]), int32(vars[1])}; got != c.want {
			t.Errorf("hit pause %d: var(0) and var(1) %v, want %v", c.pause, got, c.want)
		}
	}
}
