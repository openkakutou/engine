package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/match"
)

// orderProgram has the given controllers in its state 0 (and special, in
// -2), over one animation that holds for ever.
func orderProgram(special []cns.Controller, current ...cns.Controller) FighterProgram {
	states := map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: current},
	}
	if special != nil {
		states[-2] = cns.StateDef{Number: -2, Controllers: special}
	}
	return FighterProgram{States: states, Animations: []air.Animation{
		{Number: 0, Frames: []air.Frame{{Time: -1}}},
		{Number: 101, Frames: []air.Frame{{Time: -1}}},
	}}
}

func lastingExplod(trigger, id string) cns.Controller {
	return ctrlWith("Explod", trigger, map[string]string{"anim": "101", "removetime": "-1", "id": id, "bindtime": "0"})
}

// Ikemen GO runs each Explod, ModifyExplod and RemoveExplod the moment it is
// reached (explod.Run, bytecode.go:6773-7074, spawns at once; removeExplod,
// char.go:7468-7490, prunes at once; modifyExplod.Run, bytecode.go:7158-7560).
// Saiki's gauge (explod 20061, helpers.cns:2923-3052) is removed, made again
// and scaled in one tick: the new one keeps the scale.
func TestTick_RemoveThenExplodThenModifyInOneTickKeepsTheModifysScale(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "20061"),
		ctrlWith("RemoveExplod", "Time = 1", map[string]string{"id": "20061"}),
		lastingExplod("Time = 1", "20061"),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "20061", "scale": "0.5, 0.25"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	es := all[1].Explods[match.SideP1]
	if len(es) != 1 {
		t.Fatalf("explods = %+v, want the one made again", es)
	}
	if es[0].Time != 1 {
		t.Errorf("Time = %d, want 1: it is the explod made in tick 2, not the first", es[0].Time)
	}
	if es[0].Scale != [2]float64{0.5, 0.25} {
		t.Errorf("Scale = %v, want 0.5, 0.25 from the ModifyExplod that ran after the Explod", es[0].Scale)
	}
}

// A ModifyExplod before the Explod that makes its target finds nothing, as in
// Ikemen GO (getMultipleExplods, char.go:7327-7358).
func TestTick_ModifyBeforeTheExplodInTheSameTickChangesNothing(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("ModifyExplod", "Time = 0", map[string]string{"id": "7", "scale": "0.5, 0.5"}),
		lastingExplod("Time = 0", "7"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	es := all[0].Explods[match.SideP1]
	if len(es) != 1 || es[0].Scale != [2]float64{1, 1} {
		t.Errorf("explods = %+v, want one at scale 1, 1", es)
	}
}

// The states of a tick run -2 first, then the current state: an Explod of
// state -2 is removed by the current state's RemoveExplod of the same tick.
func TestTick_ARemoveExplodInTheCurrentStateRemovesAnExplodOfState2(t *testing.T) {
	prog := orderProgram([]cns.Controller{lastingExplod("1", "5")},
		ctrlWith("RemoveExplod", "Time = 0", map[string]string{"id": "5"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	if es := all[0].Explods[match.SideP1]; len(es) != 0 {
		t.Errorf("tick 1: explods = %+v, want none (removed after it was made)", es)
	}
	_, all = runProj(t, state, progs, rts, 2)
	es := all[1].Explods[match.SideP1]
	if len(es) != 1 {
		t.Errorf("tick 2: explods = %+v, want the one state -2 made again", es)
	}
}

// NumExplod counts what the fighter has at that point of the tick
// (numExplod, char.go:6015-6024, over sys.explods as it is then).
func TestTick_NumExplodSeesTheExplodsMadeAndRemovedEarlierInTheTick(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "9"),
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(0)": "NumExplod"}),
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(1)": "NumExplod(9)"}),
		ctrlWith("RemoveExplod", "Time = 0", map[string]string{"id": "9"}),
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(2)": "NumExplod + 10"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	vars := all[0].Fighters[match.SideP1].Context.Vars
	if vars[0] != 1 || vars[1] != 1 || vars[2] != 10 {
		t.Errorf("NumExplod after the Explod, by id, and after the RemoveExplod = %d, %d, %d; want 1, 1, 10", vars[0], vars[1], vars[2])
	}
}

// A helper's explods are its own: its NumExplod sees the one it made this
// tick and not the player's (matchId, char.go:2043-2045 compares ownerId).
func TestTick_AHelpersNumExplodCountsItsOwnExplodsOfTheTick(t *testing.T) {
	prog := spawnerProgram(nil,
		lastingExplod("Time = 0", "1"))
	h := prog.States[1000]
	h.Controllers = append(h.Controllers,
		lastingExplod("Time = 0", "2"),
		ctrlWith("VarSet", "Time = 0", map[string]string{"var(0)": "NumExplod"}))
	prog.States[1000] = h
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	helper := all[0].Helpers[match.SideP1][0]
	if v := helper.Context.Vars[0]; v != 1 {
		t.Errorf("the helper's NumExplod = %d, want 1 (its own, made this tick)", v)
	}
	if n := len(all[0].Explods[match.SideP1]); n != 2 {
		t.Errorf("explods = %d, want 2 (the player's and the helper's)", n)
	}
}

// Ikemen GO runs a ModifyExplod at its controller and updates the explods at the
// end of the tick (char.go:7158-7560, 2147-2154): a relative removetime of 2 asked
// in the third tick, when an explod made in the first has time 2, removes it at
// time 4, in the fifth tick's update, not the sixth.
func TestTick_ARelativeRemoveTimeOfAnOlderExplodReadsItsTimeBeforeTheTicksUpdate(t *testing.T) {
	prog := explodProgram(map[string]string{"id": "7", "removetime": "-1", "bindtime": "0"},
		ctrlWith("ModifyExplod", "Time = 2", map[string]string{"id": "7", "removetime": "2"}))
	state, progs, rts := projMatch(t, prog, 900)
	rts[match.SideP1].Context.IkemenChar = true
	_, all := runProj(t, state, progs, rts, 6)
	alive := func(tick int) bool { return len(all[tick-1].Explods[match.SideP1]) == 1 }
	if !alive(4) || alive(5) {
		t.Errorf("explod alive after tick 4: %v, after tick 5: %v, want true then false", alive(4), alive(5))
	}
}

// Removal and binding act inside the update of the tick, after the controllers
// (char.go:2150-2154, 2181-2186), and the picture shows them (recorded: Kung Fu
// Man, ModifyExplod removetime below the time, an explod made with removetime 0,
// ModifyExplod bindtime 0 -- Ikemen GO's shots of the tick show the explod gone,
// never drawn, and stopped where the tick before left it).
func TestTick_AnExplodMadeWithRemoveTimeZeroIsNeverThere(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "0", "id": "2", "bindtime": "0"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	for i, r := range all {
		if es := r.Explods[match.SideP1]; len(es) != 0 {
			t.Errorf("tick %d: explods = %+v, want none", i+1, es)
		}
	}
}

func TestTick_ModifyExplodRemoveTimeBelowItsTimeRemovesItInThatTick(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "1"),
		ctrlWith("ModifyExplod", "Time = 2", map[string]string{"id": "1", "removetime": "1"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 4)
	if n := len(all[1].Explods[match.SideP1]); n != 1 {
		t.Errorf("tick 2: %d explods, want 1", n)
	}
	if n := len(all[2].Explods[match.SideP1]); n != 0 {
		t.Errorf("tick 3 (the modification's): %d explods, want 0", n)
	}
}

func TestTick_ModifyExplodBindTimeZeroStopsTheBindInThatTick(t *testing.T) {
	bound := ctrlWith("Explod", "Time = 0", map[string]string{"pos": "20, 0", "anim": "101", "bindtime": "-1", "removetime": "-1", "id": "3"})
	stop := ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "bindtime": "0"})
	res := pushedPair(t, -4, 3, bound, stop)
	x1 := res[0].Explods[match.SideP1][0].Position.X
	x2 := res[1].Explods[match.SideP1][0].Position.X
	if x1 != x2 {
		t.Errorf("explod x %v then %v, want it stopped by the ModifyExplod of the second tick", x1, x2)
	}
}
