package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A helper that makes an explod and destroys itself in one tick leaves the
// explod: DestroySelf's removeexplods is false by default (bytecode.go:5999,
// 6005-6006; destroySelf, char.go:7125-7138).
func TestTick_AHelpersExplodOutlivesItsDestroySelfOfTheSameTick(t *testing.T) {
	for _, own := range []string{"0", "1"} {
		prog := spawnerProgram(map[string]string{"ownpal": own})
		h := prog.States[1000]
		h.Controllers = []cns.Controller{
			lastingExplod("Time = 0", "8"),
			ctrlWith("DestroySelf", "Time = 0", nil),
		}
		prog.States[1000] = h
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 2)
		if n := len(all[0].Helpers[match.SideP1]); n != 0 {
			t.Fatalf("ownpal %s: helpers = %d, want it destroyed", own, n)
		}
		es := all[1].Explods[match.SideP1]
		if len(es) != 1 || es[0].ID != 8 || es[0].Owner == 0 {
			t.Fatalf("ownpal %s: explods = %+v, want the helper's explod 8", own, es)
		}
		wantHolder := 0
		if own == "1" {
			wantHolder = es[0].Owner
		}
		if es[0].PalFXOwner != wantHolder {
			t.Errorf("ownpal %s: PalFXOwner = %d, want %d", own, es[0].PalFXOwner, wantHolder)
		}
	}
}

// removeexplods = 1 drops them (destroySelf, char.go:7132-7134), the ones
// made earlier in the tick too.
func TestTick_DestroySelfWithRemoveExplodsDropsTheHelpersExplods(t *testing.T) {
	prog := spawnerProgram(nil)
	h := prog.States[1000]
	h.Controllers = []cns.Controller{
		lastingExplod("Time = 0", "8"),
		ctrlWith("DestroySelf", "Time = 0", map[string]string{"removeexplods": "1"}),
	}
	prog.States[1000] = h
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	if es := all[1].Explods[match.SideP1]; len(es) != 0 {
		t.Errorf("explods = %+v, want none", es)
	}
}

// superPauseProgram pauses on tick 1 with the default effect and, from tick
// 2, runs extra while it still moves (movetime 10).
func superPauseProgram(extra ...cns.Controller) FighterProgram {
	return counterProgram(append([]cns.Controller{
		ctrlWith("SuperPause", "Time = 0", map[string]string{"time": "10", "movetime": "10"}),
	}, extra...)...)
}

// The SuperPause's effect keeps the id -1 of a new Explod (initFromChar,
// char.go:1887), which matchId refuses (char.go:2043-2045): NumExplod,
// RemoveExplod and ModifyExplod do not see it.
func TestTick_TheSuperPauseEffectIsInvisibleToNumRemoveAndModifyExplod(t *testing.T) {
	prog := superPauseProgram(
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(1)": "NumExplod + 10"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"scale": "0.5, 0.5"}),
		ctrlWith("RemoveExplod", "Time = 1", nil),
		ctrlWith("VarSet", "Time = 2", map[string]string{"var(2)": "NumExplod + 10"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	es := all[2].Explods[match.SideP1]
	if len(es) != 1 || es[0].ID != -1 || es[0].Scale != [2]float64{1, 1} {
		t.Fatalf("explods = %+v, want the effect, id -1, scale 1,1, untouched", es)
	}
	vars := all[2].Fighters[match.SideP1].Context.Vars
	if vars[1] != 10 || vars[2] != 10 {
		t.Errorf("NumExplod + 10 = %d, %d; want 10, 10", vars[1], vars[2])
	}
}

// bytecode.go:11226-11240: the effect has its own palette, layer 1 and no
// remap, and the identity PalFX of a new explod.
func TestTick_TheSuperPauseEffectIsOnLayer1WithItsOwnPalAndNoRemap(t *testing.T) {
	state, progs, rts := projMatch(t, superPauseProgram(), 900)
	_, all := runProj(t, state, progs, rts, 1)
	e := all[0].Explods[match.SideP1][0]
	if !e.OwnPal || e.LayerNo != 1 || e.RemapPal != [2]int{-1, 0} || e.PalFX != evaluator.NewPalFX(0) || e.PalFXOwner != 0 {
		t.Errorf("effect = OwnPal %v, LayerNo %d, RemapPal %v, PalFX %+v, PalFXOwner %d", e.OwnPal, e.LayerNo, e.RemapPal, e.PalFX, e.PalFXOwner)
	}
}

// bytecode.go:7498-7502: a MUGEN character cannot change an explod's anim.
func TestTick_ModifyExplodChangesTheAnimOfAnIkemenGOCharacterOnly(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "1"),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "1", "anim": "0"}))
	for _, ikemen := range []bool{false, true} {
		state, progs, rts := projMatch(t, prog, 900)
		rts[0].Context.IkemenChar = ikemen
		_, all := runProj(t, state, progs, rts, 2)
		want := 101
		if ikemen {
			want = 0
		}
		if got := all[1].Explods[match.SideP1][0].Anim; got != want {
			t.Errorf("IkemenChar %v: Anim = %d, want %d", ikemen, got, want)
		}
	}
}

// bytecode.go:7251-7256: an upside-down explod cannot be flipped back by a
// MUGEN character.
func TestTick_ModifyExplodUnflipsAnExplodForAnIkemenGOCharacterOnly(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Explod", "Time = 0", map[string]string{"anim": "101", "removetime": "-1", "id": "1", "vfacing": "-1"}),
		ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "1", "postype": "p1", "vfacing": "1"}))
	for _, ikemen := range []bool{false, true} {
		state, progs, rts := projMatch(t, prog, 900)
		rts[0].Context.IkemenChar = ikemen
		_, all := runProj(t, state, progs, rts, 2)
		if got := all[1].Explods[match.SideP1][0].VFlip; got == ikemen {
			t.Errorf("IkemenChar %v: VFlip = %v, want %v", ikemen, got, !ikemen)
		}
	}
}

// An explod made earlier in the tick has not been updated yet in Ikemen GO:
// its time is 0, so a relative removetime counts from there
// (bytecode.go:7369-7383).
func TestTick_ARelativeRemoveTimeOnAnExplodMadeInTheSameTickCountsFromZero(t *testing.T) {
	prog := orderProgram(nil,
		lastingExplod("Time = 0", "1"),
		ctrlWith("ModifyExplod", "Time = 0", map[string]string{"id": "1", "removetime": "3"}))
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.IkemenChar = true
	_, all := runProj(t, state, progs, rts, 4)
	if got := all[0].Explods[match.SideP1][0].RemoveTime; got != 3 {
		t.Errorf("RemoveTime = %d, want 3", got)
	}
	if n := len(all[2].Explods[match.SideP1]); n != 1 {
		t.Errorf("tick 3: %d explods, want it still there (it lives removetime 3 ticks: 1 to 3)", n)
	}
	if n := len(all[3].Explods[match.SideP1]); n != 0 {
		t.Errorf("tick 4: %d explods, want it gone", n)
	}
}

// char.go:7441-7442: a common fightfx explod has no remap.
func TestTick_ACommonExplodHasNoRemap(t *testing.T) {
	e := firstExplod(t, explodProgram(map[string]string{"anim": "F60", "remappal": "1, 2"}))
	if e.RemapPal != [2]int{-1, 0} {
		t.Errorf("RemapPal = %v, want [-1 0]", e.RemapPal)
	}
}
