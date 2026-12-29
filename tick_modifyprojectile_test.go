package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// changedAt3 is the projectile of a thrower whose ModifyProjectile, with params, runs on tick 3:
// thrown at 20 with a velocity of 4, seen after 6 ticks.
func changedAt3(t *testing.T, params map[string]string) []Projectile {
	t.Helper()
	prog := casterProgram(map[string]string{"projid": "1000"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("ModifyProjectile", "Time = 2", params))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 6)
	return final.Fighters[match.SideP1].Projectiles
}

// modifyProjectile.Run, v1.0.0, bytecode.go: the parameters written are changed, the others kept.
func TestTick_ModifyProjectile_ChangesWhatItWritesAndKeepsTheRest(t *testing.T) {
	got := changedAt3(t, map[string]string{"id": "1000", "velocity": "10, -2", "projangle": "-30", "projhits": "3", "damage": "70"})
	if len(got) != 1 {
		t.Fatalf("projectiles = %+v, want one", got)
	}
	p := got[0]
	if p.Position.X != 20+2*4+4*10 || p.Position.Y != 4*2 {
		t.Errorf("position = %+v, want 68, 8: two ticks at 4, then four at 10, up by 2", p.Position)
	}
	if p.Angle != -30 || p.Hits != 3 || p.HitDef.Parameters["damage"] != "70" {
		t.Errorf("angle %v, hits %d, damage %q, want -30, 3, 70", p.Angle, p.Hits, p.HitDef.Parameters["damage"])
	}
	if p.Anim != 100 || p.RemoveTime != -1 || p.HitDef.Parameters["attr"] != "S, SP" {
		t.Errorf("projectile = %+v, want what is not written as it was thrown", p)
	}
}

// The second number of a pair not written is 0, not what the projectile had.
func TestTick_ModifyProjectile_ASecondNumberNotWrittenIsZero(t *testing.T) {
	got := changedAt3(t, map[string]string{"accel": "1", "projscale": "2"})
	if len(got) != 1 || got[0].Accel != [2]float64{1, 0} || got[0].Scale != [2]float64{2, 0} {
		t.Errorf("projectiles = %+v, want accel 1, 0 and scale 2, 0", got)
	}
}

func TestTick_ModifyProjectile_AnotherIDOrIndex_ChangesNothing(t *testing.T) {
	for _, params := range []map[string]string{
		{"id": "7", "velocity": "10"},
		{"id": "1000", "index": "1", "velocity": "10"},
	} {
		got := changedAt3(t, params)
		if len(got) != 1 || got[0].Position.X != 20+6*4 {
			t.Errorf("%v: projectiles = %+v, want one at 44", params, got)
		}
	}
}

// helperIndex != 0 leaves Run at once: a helper changes its player's projectiles through redirectid only.
func TestTick_ModifyProjectile_OfAHelper_NeedsARedirectID(t *testing.T) {
	for _, c := range []struct {
		redirect string
		want     float64
	}{{"", 4}, {"root, ID", 10}} {
		prog := casterProgram(map[string]string{"projid": "1000"})
		zero := prog.States[0]
		zero.Controllers = append(zero.Controllers, ctrlWith("Helper", "Time = 0", map[string]string{"stateno": "50", "id": "5"}))
		prog.States[0] = zero
		params := map[string]string{"id": "1000", "velocity": "10"}
		if c.redirect != "" {
			params["redirectid"] = c.redirect
		}
		fifty := zero
		fifty.Number = 50
		fifty.Controllers = zero.Controllers[:0:0]
		fifty.Controllers = append(fifty.Controllers, ctrlWith("ModifyProjectile", "Time = 2", params))
		prog.States[50] = fifty
		state, progs, rts := projMatch(t, prog, 900)
		final, _ := runProj(t, state, progs, rts, 8)
		got := final.Fighters[match.SideP1].Projectiles
		if len(got) != 1 || got[0].Velocity[0] != c.want {
			t.Errorf("redirectid %q: projectiles = %+v, want a velocity of %v", c.redirect, got, c.want)
		}
	}
}

func TestTick_ModifyProjectile_ARedirectIDOfNobody_ChangesNothing(t *testing.T) {
	got := changedAt3(t, map[string]string{"redirectid": "999", "velocity": "10"})
	if len(got) != 1 || got[0].Velocity[0] != 4 {
		t.Errorf("projectiles = %+v, want a velocity of 4", got)
	}
}

// The id only names the projectiles to change: the one of their HitDef stays.
func TestTick_ModifyProjectile_KeepsTheIDOfTheHitDef(t *testing.T) {
	prog := casterProgram(map[string]string{"projid": "1000", "id": "10"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers, ctrlWith("ModifyProjectile", "Time = 2", map[string]string{"id": "1000", "damage": "70"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 6)
	got := final.Fighters[match.SideP1].Projectiles
	if len(got) != 1 || got[0].HitDef.Parameters["id"] != "10" || got[0].HitDef.Parameters["damage"] != "70" {
		t.Errorf("projectiles = %+v, want one of HitDef id 10 and damage 70", got)
	}
}

// The controllers that run after it in the state count the new projid.
func TestTick_ModifyProjectile_ANewProjIDIsCountedAtOnce(t *testing.T) {
	prog := casterProgram(map[string]string{"projid": "1000"})
	zero := prog.States[0]
	zero.Controllers = append(zero.Controllers,
		ctrlWith("ModifyProjectile", "Time = 2", map[string]string{"projid": "2"}),
		ctrlWith("VarSet", "Time = 2", map[string]string{"var(3)": "NumProjID(2) * 10 + NumProjID(1000)"}))
	prog.States[0] = zero
	state, progs, rts := projMatch(t, prog, 900)
	final, _ := runProj(t, state, progs, rts, 6)
	if v := final.Fighters[match.SideP1].Context.Vars[3]; v != 10 {
		t.Errorf("NumProjID(2), NumProjID(1000) = %v, want 1 then 0", v)
	}
}
