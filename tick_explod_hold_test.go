package engine

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cmd"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Explod.pauseStatus (v1.0.0, char.go:1925-1931): with ignorehitpause = 0 an explod stands still while
// its owner is in a hit pause; without it, it goes on. One whose owner is gone goes on too.
func TestUpdateExplods_IgnoreHitPause0HoldsItInItsOwnersHitPause(t *testing.T) {
	for _, c := range []struct {
		name     string
		holds    bool
		pause    int
		owner    int
		wantTime int
	}{
		{"held in the hit pause", true, 3, 0, 5},
		{"goes on outside it", true, 0, 0, 6},
		{"ignorehitpause 1 goes on in it", false, 3, 0, 6},
		{"goes on when its owner is gone", true, 3, 9, 6},
	} {
		t.Run(c.name, func(t *testing.T) {
			rt := &FighterRuntime{}
			rt.Context.HitPauseTime = c.pause
			rt.Explods = []Explod{{HoldsInHitPause: c.holds, Owner: c.owner, Time: 5, AnimTime: 4, RemoveTime: -1, Vel: [2]float64{2, 0}, BaseFacing: match.FacingRight}}
			updateExplods(rt, nil, FighterProgram{}, noPause, evaluator.Camera{}.OrDefault(-160, 160))
			e := rt.Explods[0]
			moved := e.Moved.X != 0
			if e.Time != c.wantTime || e.AnimTime != c.wantTime-1 || moved != (c.wantTime == 6) {
				t.Errorf("time %d, animation %d, moved %v, want time %d", e.Time, e.AnimTime, moved, c.wantTime)
			}
		})
	}
}

// The parameter is ignorehitpause, 1 when not written (char.go:1721, compiler_functions.go:1067).
func TestTick_AnExplodsIgnoreHitPauseIsReadAndModified(t *testing.T) {
	for _, c := range []struct {
		params map[string]string
		modify map[string]string
		want   bool
	}{
		{map[string]string{}, nil, false},
		{map[string]string{"ignorehitpause": "0"}, nil, true},
		{map[string]string{"ignorehitpause": "1"}, nil, false},
		{map[string]string{"ignorehitpause": "0"}, map[string]string{"id": "3", "ignorehitpause": "1"}, false},
		{map[string]string{"ignorehitpause": "0"}, map[string]string{"id": "3", "scale": "2, 2"}, true},
	} {
		c.params["id"], c.params["anim"], c.params["removetime"] = "3", "101", "-1"
		prog := explodProgram(c.params)
		if c.modify != nil {
			prog = explodProgram(c.params, ctrlWith("ModifyExplod", "Time = 1", c.modify))
		}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 2)
		if got := all[1].Explods[match.SideP1][0].HoldsInHitPause; got != c.want {
			t.Errorf("Explod %v, ModifyExplod %v: held in the hit pause %v, want %v", c.params, c.modify, got, c.want)
		}
	}
}

// The update of the tick an explod is made in binds it and counts a tick of its bindtime (v1.0.0,
// char.go:1987-1992, 2099-2107): with bindtime 1 it follows its owner in that tick alone.
func TestTick_AnExplodOfBindTimeOneFollowsItsOwnerForOneTick(t *testing.T) {
	bound := ctrlWith("Explod", "Time = 0", map[string]string{"pos": "20, 0", "anim": "101", "bindtime": "1", "removetime": "-1"})
	res := pushedPair(t, -4, 3, bound)
	x1 := res[0].Explods[match.SideP1][0].Position.X
	x2 := res[1].Explods[match.SideP1][0].Position.X
	if x1 != x2 {
		t.Errorf("explod x %v then %v, want it left where the first tick put it", x1, x2)
	}
}

// A ModifyExplod runs before the update of its tick (modifyExplod.Run, then explodUpdate): the bind time it
// gives binds the explod in that tick, which it counts.
func TestTick_AModifyExplodsBindTimeOneBindsInThatTickAlone(t *testing.T) {
	free := ctrlWith("Explod", "Time = 0", map[string]string{"pos": "20, 0", "anim": "101", "bindtime": "0", "removetime": "-1", "id": "3"})
	bind := ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "bindtime": "1"})
	res := pushedPair(t, -4, 3, free, bind)
	at := func(tick int) (explod, owner float64) {
		return res[tick].Explods[match.SideP1][0].Position.X, res[tick].Fighters[match.SideP1].Context.InterPos.X
	}
	x2, owner2 := at(1)
	x3, _ := at(2)
	if x2 != owner2+20 && x2 != owner2-20 {
		t.Errorf("tick 2: explod at %v, want 20 from its owner's %v", x2, owner2)
	}
	if x3 != x2 {
		t.Errorf("explod x %v then %v, want it left where the modification bound it", x2, x3)
	}
}

// An explod made while a pause holds it has its first update after the pause: it is bound then, to where its
// owner is by then, and nothing of its time or its bindtime has gone (v1.0.0, char.go:1912-1920, 1981-1992,
// 2099-2107).
func TestUpdateExplods_OneMadeInAPauseStartsAfterIt(t *testing.T) {
	camera := evaluator.Camera{}.OrDefault(-160, 160)
	rt := &FighterRuntime{}
	spawn := evaluator.ExplodSpawn{PosType: "p1", BindTime: 1, RemoveTime: -1, Facing: 1, VFacing: 1, Vel: [2]float64{4, 0}, Accel: [2]float64{1, 0}}
	makeExplod(rt, nil, 0, 0, spawn, &rt.Context, camera, inPause)
	updateExplods(rt, nil, FighterProgram{}, inPause, camera)
	if e := rt.Explods[0]; e.Time != 0 || e.BindTime != 1 || e.Moved.X != 0 {
		t.Fatalf("held: time %d, bindtime %d, x %v, want 0, 1, 0", e.Time, e.BindTime, e.Moved.X)
	}
	rt.Context.InterPos.X = 30
	for tick, want := range []struct{ x, time, anim float64 }{{30, 1, 0}, {34, 2, 1}, {39, 3, 2}} {
		updateExplods(rt, nil, FighterProgram{}, noPause, camera)
		e := rt.Explods[0]
		if e.Moved.X != want.x || float64(e.Time) != want.time || float64(e.AnimTime) != want.anim {
			t.Errorf("free tick %d: x %v, time %d, animation %d, want %+v", tick, e.Moved.X, e.Time, e.AnimTime, want)
		}
	}
}

// A hold makes an explod lose the step it had prepared: it stays one tick more where it was, its velocity
// having grown (v1.0.0, char.go:2109-2123, 2149-2154).
func TestUpdateExplods_AHoldCostsOneStep(t *testing.T) {
	camera := evaluator.Camera{}.OrDefault(-160, 160)
	rt := &FighterRuntime{}
	rt.Explods = []Explod{{Time: 1, RemoveTime: -1, Vel: [2]float64{4, 0}, Accel: [2]float64{1, 0}, BaseFacing: match.FacingRight}}
	for tick, step := range []struct {
		pause pauseKind
		want  float64
	}{{noPause, 4}, {inPause, 4}, {inPause, 4}, {noPause, 4}, {noPause, 10}} {
		updateExplods(rt, nil, FighterProgram{}, step.pause, camera)
		if got := rt.Explods[0].Moved.X; got != step.want {
			t.Errorf("tick %d: x %v, want %v", tick, got, step.want)
		}
	}
}

// supermovetime lets an explod go on in a SuperPause and pausemovetime in a Pause, neither in the other, until it
// is that old (Explod.pauseStatus, v1.0.0, char.go:1911-1923; the match homer-moves-1, tick 2862).
func TestUpdateExplods_EachPauseHasItsMoveTime(t *testing.T) {
	for _, tc := range []struct {
		name          string
		pause         pauseKind
		super, inTime int
		age, want     int
	}{
		{"supermovetime in a SuperPause", inSuperPause, -1, 0, 5, 6},
		{"supermovetime in a Pause", inPause, -1, 0, 5, 5},
		{"pausemovetime in a Pause", inPause, 0, -1, 5, 6},
		{"pausemovetime in a SuperPause", inSuperPause, 0, -1, 5, 5},
		{"younger than its move time", inPause, 0, 6, 5, 6},
		{"as old as its move time", inPause, 0, 5, 5, 5},
		{"a move time below -2", inPause, 0, -3, 5, 5},
		{"no pause", noPause, 0, 0, 5, 6},
	} {
		rt := &FighterRuntime{}
		rt.Explods = []Explod{{Time: tc.age, RemoveTime: -1, SuperMoveTime: tc.super, PauseMoveTime: tc.inTime}}
		updateExplods(rt, nil, FighterProgram{}, tc.pause, evaluator.Camera{}.OrDefault(-160, 160))
		if got := rt.Explods[0].Time; got != tc.want {
			t.Errorf("%s: time %d, want %d", tc.name, got, tc.want)
		}
	}
}

// Ikemen GO updates the explods last: a bound one is where its fighter is once the bodies have been pushed
// apart (v1.0.0, system.go:2888-2919; the match ash-xiii-moves-1, tick 783).
func TestTick_ABoundExplodIsWhereThePushLeavesItsFighter(t *testing.T) {
	prog := explodProgram(map[string]string{"postype": "p1", "pos": "0, 0", "bindtime": "-1"})
	prog.Animations[0].Frames[0].Clsn2 = pushBody.Clsn2
	state, progs, rts := projMatch(t, prog, 20)
	progs[match.SideP2] = NewFighterProgram(progs[match.SideP2].States, prog.Animations, prog.Commands)
	for i := range rts {
		rts[i].Context.PlayerPush, rts[i].Context.PushAffectTeam = true, 1
	}
	final, _ := runProj(t, state, progs, rts, 1)
	x := final.State.Fighters[match.SideP1].Position.X
	if x == 0 {
		t.Fatal("P1 was not pushed")
	}
	if es := final.Explods[match.SideP1]; len(es) != 1 || es[0].Position.X != x {
		t.Errorf("explods = %+v, want one at P1's x %v", es, x)
	}
}

// A bindid binds an explod to whom it names, wherever its postype placed it; while it has bind time it is there, or
// where it was made when it names nobody, whatever its velocity (setBind and Explod.update, v1.0.0, char.go:1759-2002;
// the match homer-vs-computer-riesz, tick 462).
func TestTick_AnExplodsBindID(t *testing.T) {
	for _, tc := range []struct {
		bindID string
		want   float64
	}{{"-1", 5}, {"57", 905}, {"90", 5}} {
		prog := explodProgram(map[string]string{"postype": "none", "pos": "5, 0", "vel": "3, 0", "bindtime": "-1", "bindid": tc.bindID})
		state, progs, rts := projMatch(t, prog, 900)
		final, _ := runProj(t, state, progs, rts, 4)
		if es := final.Explods[match.SideP1]; len(es) != 1 || es[0].Position.X != tc.want {
			t.Errorf("bindid %s: explods = %+v, want one at x %v", tc.bindID, es, tc.want)
		}
	}
}

// An explod held since it was made has not played its animation: it does not end with it (removetime -2), however
// short it is (Explod.update, v1.0.0, char.go:1955-1962; the match kenshiro-moves-1, tick 3296).
func TestUpdateExplods_OneHeldSinceItWasMadeDoesNotEndWithItsAnimation(t *testing.T) {
	prog := NewFighterProgram(nil, []air.Animation{{Number: 1, Frames: []air.Frame{{Time: 1}}}}, cmd.CommandFile{})
	rt := &FighterRuntime{}
	rt.Explods = []Explod{{Anim: 1, RemoveTime: -2, unstarted: true}}
	for range 3 {
		updateExplods(rt, nil, prog, inPause, evaluator.Camera{}.OrDefault(-160, 160))
	}
	if len(rt.Explods) != 1 {
		t.Error("the explod is gone")
	}
}

// An explod placed on a fighter is where it is drawn, its size.draw.offset counted, when it is made and when it follows
// it (v1.0.0, char.go:1773, 1990; the match lee-rekka-moves-1, tick 454).
func TestTick_AnExplodIsPlacedWhereItsFighterIsDrawn(t *testing.T) {
	consts, err := evaluator.ParseConstantFiles(strings.NewReader("[Size]\ndraw.offset = 3, -2\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bindTime := range []string{"0", "-1"} {
		prog := explodProgram(map[string]string{"postype": "p1", "pos": "10, -64", "bindtime": bindTime})
		prog.Constants = consts
		state, progs, rts := projMatch(t, prog, 900)
		final, _ := runProj(t, state, progs, rts, 1)
		es := final.Explods[match.SideP1]
		if len(es) != 1 || es[0].Position != (match.Position{X: 13, Y: 66}) {
			t.Errorf("bindtime %s: explods = %+v, want one at 13, 66", bindTime, es)
		}
	}
}
