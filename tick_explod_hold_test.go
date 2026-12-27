package engine

import (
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
			updateExplods(rt, FighterProgram{}, false, evaluator.Camera{}.OrDefault(-160, 160))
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
