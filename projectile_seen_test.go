package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// A projectile is read as the controllers before have left it, in the very tick they run, then as the ticks move it.
func TestTick_ProjVarReadsWhatTheControllersBeforeHaveDone(t *testing.T) {
	thrown := ctrlWith("Projectile", "Time = 0", map[string]string{"projanim": "101", "projid": "7", "projhits": "3", "projpriority": "2",
		"offset": "20, -5", "velocity": "3, 0", "accel": "1, 0", "attr": "S, SP", "guardflag": "M"})
	prog := orderProgram(nil,
		varFrom("0", "Time = 0", "ProjVar(7, 0, Anim)"),
		thrown,
		varFrom("1", "Time = 0", "ProjVar(7, 0, Anim)"),
		varFrom("2", "Time = 0", "ProjVar(7, 0, Pos X)"),
		varFrom("3", "Time = 2", "ProjVar(7, 0, Pos X)"),
		varFrom("4", "Time = 2", "ProjVar(7, 0, Vel X)"),
		varFrom("5", "Time = 2", "ProjVar(7, 0, Time)"),
		ctrlWith("ModifyProjectile", "Time = 2", map[string]string{"id": "7", "projhits": "9", "projpriority": "5", "velocity": "20, 0"}),
		varFrom("6", "Time = 2", "ProjVar(7, 0, Vel X)"),
		varFrom("7", "Time = 2", "ProjVar(7, 0, ProjHits)"),
		varFrom("8", "Time = 2", "ProjVar(7, 0, ProjHitsMax)"),
		varFrom("9", "Time = 2", "ProjVar(7, 0, ProjPriority)"),
		varFrom("10", "Time = 2", "ProjVar(7, 0, Attr) = SCA, AP"),
		varFrom("11", "Time = 2", "ProjVar(7, 0, GuardFlag) = L"),
		varFrom("12", "Time = 2", "ProjVar(7, 0, Pos Y)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	got := all[2].Fighters[match.SideP1].Context.Vars
	// 20, then 3 and 4 more.
	want := [13]int{0, 101, 20, 27, 5, 2, 20, 9, 3, 5, 1, 1, -5}
	for i, value := range want {
		if got[i] != value {
			t.Errorf("var(%d) = %d, want %d", i, got[i], value)
		}
	}
}

// What a helper has just thrown is its player's: the helper reads it through its root alone.
func TestTick_AHelperReadsTheProjectileItHasJustThrownOnItsRoot(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0"}),
		ctrlWith("Projectile", "IsHelper && Time = 0", map[string]string{"projanim": "101", "projid": "7"}),
		varFrom("0", "IsHelper && Time = 0", "root, ProjVar(7, 0, Anim)"),
		varFrom("1", "IsHelper && Time = 0", "ProjVar(7, 0, Anim)"),
		varFrom("2", "!IsHelper && Time = 1", "ProjVar(-1, 0, ProjID)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	fighter := all[1].Fighters[match.SideP1]
	helper := fighter.Helpers[0].Context.Vars
	if helper[0] != 101 || helper[1] != 0 {
		t.Errorf("read by the helper: %d on its root, %d on itself, want 101 and 0", helper[0], helper[1])
	}
	if got := fighter.Context.Vars[2]; got != 7 {
		t.Errorf("read by its player the tick after = %d, want 7", got)
	}
}

func TestTick_HelperVarReadsTheParametersOfTheHelper(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0", "helpertype": "projectile", "preserve": "1",
			"keyctrl": "1", "ownpal": "1", "ownclsnscale": "0", "ownprojectile": "1", "clsnproxy": "0"}),
		varFrom("0", "IsHelper && Time = 0", "HelperVar(HelperType)*1000 + HelperVar(KeyCtrl)*100 + HelperVar(OwnPal)*10 + HelperVar(Preserve)"),
		varFrom("1", "IsHelper && Time = 0", "HelperVar(OwnProjectile)*100 + HelperVar(OwnClsnScale)*10 + HelperVar(ClsnProxy)"))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 1)
	got := all[0].Fighters[match.SideP1].Helpers[0].Context.Vars
	if got[0] != 3111 || got[1] != 100 {
		t.Errorf("HelperVar = %d and %d, want 3111 and 100", got[0], got[1])
	}
}
