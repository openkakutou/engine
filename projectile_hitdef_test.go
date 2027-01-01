package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A projectile keeps the HitDef it was thrown with: v1.0.0 fills what the HitDef leaves out once, at the throw
// (projectile.Run then finalizeParams, bytecode.go:8333, char.go:831-1010), and ModifyProjectile writes only the
// values it names (modifyProjectile.Run, bytecode.go:8433-9560). The tests read the HitDef as a hit reads it.

// throwAndChange runs a thrower whose Projectile (id 1000, params written, in its own states: Ikemen GO ones when
// ikemen) is changed by the ModifyProjectile controllers on ticks 3, 4... of the thrower, and returns the projectile
// as thrown and as changed.
func throwAndChange(t *testing.T, ikemen bool, thrown map[string]string, changes ...map[string]string) (before, after Projectile, rt FighterRuntime) {
	t.Helper()
	build := func(withChanges bool) Projectile {
		prog := casterProgram(map[string]string{"projid": "1000"})
		for key, value := range thrown {
			prog.States[0].Controllers[0].Parameters[key] = value
		}
		prog.States[0] = appendChanges(prog.States[0], withChanges, changes)
		if ikemen {
			prog.IkemenVersion = [3]uint16{1, 0, 0}
		}
		state, progs, rts := projMatch(t, prog, 900)
		final, _ := runProj(t, state, progs, rts, 3+len(changes))
		rt = final.Fighters[match.SideP1]
		if len(rt.Projectiles) != 1 {
			t.Fatalf("projectiles = %+v, want one", rt.Projectiles)
		}
		return rt.Projectiles[0]
	}
	return build(false), build(true), rt
}

func appendChanges(def cns.StateDef, withChanges bool, changes []map[string]string) cns.StateDef {
	if !withChanges {
		return def
	}
	for i, params := range changes {
		params["id"] = "1000"
		trigger := "Time = " + string(rune('2'+i))
		def.Controllers = append(def.Controllers, ctrlWith("ModifyProjectile", trigger, params))
	}
	return def
}

// landingParams is the HitDef of p as a hit reads it.
func landingParams(p Projectile) combat.HitDefParams {
	return *p.hitParams
}

// ground.velocity gives guard.velocity, the corner push and forcestand their default at the throw (char.go:890, 914,
// 926); ModifyProjectile writes the parts of ground.velocity it names (bytecode.go:9317-9327) and nothing else.
func TestProjectile_GroundVelocityWrittenLater_LeavesWhatDependsOnItAsThrown(t *testing.T) {
	thrown := map[string]string{"ground.velocity": "-5, -3", "air.velocity": "-2, -4"}
	before, after, _ := throwAndChange(t, true, thrown, map[string]string{"ground.velocity": "-9, 0"})
	was, now := landingParams(before), landingParams(after)
	if now.GroundVelocityX != -9 || now.GroundVelocityY != 0 {
		t.Errorf("ground velocity = %v, %v, want the -9, 0 written", now.GroundVelocityX, now.GroundVelocityY)
	}
	if now.GuardVelocityX != was.GuardVelocityX || now.GuardVelocityX != -5 {
		t.Errorf("guard velocity = %v, want -5 as thrown", now.GuardVelocityX)
	}
	if now.AirGuardVelocityX != was.AirGuardVelocityX || now.AirGuardVelocityY != was.AirGuardVelocityY {
		t.Errorf("airguard velocity = %v, %v, want as thrown %v, %v", now.AirGuardVelocityX, now.AirGuardVelocityY, was.AirGuardVelocityX, was.AirGuardVelocityY)
	}
	if !now.ForceStand {
		t.Errorf("forcestand false, want true: the y of ground.velocity made it so at the throw")
	}
	if push := now.CornerPush(false); push != was.CornerPush(false) || push[0] != -5 {
		t.Errorf("corner push = %v, want %v as thrown", push, was.CornerPush(false))
	}
}

// damage gives getpower, givepower, redlife, dizzypoints and guardpoints their default at the throw (char.go:934-963);
// ModifyProjectile writes hitdamage and guarddamage alone (bytecode.go:8913-8920).
func TestProjectile_DamageWrittenLater_LeavesThePowerAndThePointsAsThrown(t *testing.T) {
	before, after, _ := throwAndChange(t, false, map[string]string{"damage": "50, 20"}, map[string]string{"damage": "200"})
	was, now := landingParams(before), landingParams(after)
	if was.GetPower != [2]int{35, 17} || was.GivePower != [2]int{30, 15} {
		t.Fatalf("power as thrown = %v and %v, want 35, 17 and 30, 15: 50 of damage by the constants", was.GetPower, was.GivePower)
	}
	if now.GetPower != was.GetPower || now.GivePower != was.GivePower || now.RedLife != was.RedLife || now.DizzyPoints != was.DizzyPoints || now.GuardPoints != was.GuardPoints {
		t.Errorf("after the change: getpower %v, givepower %v, redlife %v, dizzypoints %d, guardpoints %d; want as thrown: %v, %v, %v, %d, %d",
			now.GetPower, now.GivePower, now.RedLife, now.DizzyPoints, now.GuardPoints, was.GetPower, was.GivePower, was.RedLife, was.DizzyPoints, was.GuardPoints)
	}
	if after.HitDef.Parameters["damage"] != "200" {
		t.Errorf("damage = %q, want the 200 written", after.HitDef.Parameters["damage"])
	}
}

// guard.hittime is ground.hittime at the throw for an Ikemen GO thrower, and guard.slidetime, guard.ctrltime and
// airguard.ctrltime follow it (char.go:880-887); ModifyProjectile writes hitdef.ground_hittime alone (bytecode.go:9197).
func TestProjectile_GroundHitTimeWrittenLater_LeavesTheGuardTimesAsThrown(t *testing.T) {
	before, after, _ := throwAndChange(t, true, map[string]string{"ground.hittime": "12"}, map[string]string{"ground.hittime": "30"})
	was, now := landingParams(before), landingParams(after)
	if now.GroundHitTime != 30 {
		t.Errorf("ground.hittime = %d, want the 30 written", now.GroundHitTime)
	}
	got := [4]int{now.GuardHitTime, now.GuardSlideTime, now.GuardCtrlTime, now.AirGuardCtrlTime}
	if got != [4]int{12, 12, 12, 12} || got != [4]int{was.GuardHitTime, was.GuardSlideTime, was.GuardCtrlTime, was.AirGuardCtrlTime} {
		t.Errorf("guard hit, slide, control and air control times = %v, want 12 each as thrown", got)
	}
}

// guard.pausetime written with one value keeps pausetime's second as it is thrown (char.go:875-876); written later with
// one value, ModifyProjectile makes the second 0 (bytecode.go:9259-9266), and pausetime written later leaves it.
func TestProjectile_GuardPauseTimeWrittenWithOneValue_SecondIsOnlyZeroWhenChanged(t *testing.T) {
	thrown := map[string]string{"pausetime": "8, 9", "guard.pausetime": "5"}
	before, after, _ := throwAndChange(t, false, thrown, map[string]string{"guard.pausetime": "3"})
	if got := landingParams(before).GuardPauseTime; got != [2]int{5, 9} {
		t.Errorf("guard pause time as thrown = %v, want 5, 9: the second is pausetime's", got)
	}
	if got := landingParams(after).GuardPauseTime; got != [2]int{3, 0} {
		t.Errorf("guard pause time after guard.pausetime = 3 is %v, want 3, 0: a part not written is 0", got)
	}
	_, after, _ = throwAndChange(t, false, thrown, map[string]string{"pausetime": "20"})
	got := landingParams(after)
	if got.PauseTime != [2]int{20, 0} || got.GuardPauseTime != [2]int{5, 9} {
		t.Errorf("after pausetime = 20: pause time %v, guard pause time %v, want 20, 0 and 5, 9", got.PauseTime, got.GuardPauseTime)
	}
}

// air.animtype and fall.animtype take animtype and air.animtype at the throw (char.go:900-909); ModifyProjectile writes
// hitdef.animtype alone (bytecode.go:8829-8833).
func TestProjectile_AnimTypeWrittenLater_LeavesTheAirAndFallTypesAsThrown(t *testing.T) {
	before, after, _ := throwAndChange(t, false, map[string]string{"animtype": "Hard"}, map[string]string{"animtype": "Light"})
	was, now := landingParams(before), landingParams(after)
	if now.AnimType != 0 {
		t.Errorf("animtype = %d, want Light, 0", now.AnimType)
	}
	if now.AirAnimType != 2 || now.FallAnimType != was.FallAnimType || now.FallAnimType != 3 {
		t.Errorf("air.animtype %d, fall.animtype %d, want 2 (Hard) and 3 (Back) as thrown", now.AirAnimType, now.FallAnimType)
	}
}

// ModifyProjectile acts on the projectile as it was thrown, whoever runs it: the version of the fighter that changes a
// projectile of a MUGEN character's helper (redirectid) decides nothing (bytecode.go:8433-8446, char.go:880-885: the
// version is that of the states that threw it).
func TestProjectile_OfAHelperChangedByAFighterOfAnotherVersion_KeepsItsOwnVersion(t *testing.T) {
	throw := ctrlWith("Projectile", "Time = 1", map[string]string{
		"projid": "1000", "projanim": "100", "attr": "S, SP", "damage": "40",
		"ground.hittime": "12", "ground.slidetime": "7", "ground.velocity": "-5", "guard.velocity": "-6",
	})
	thrower := spawnerProgram(nil)
	helper := thrower.States[1000]
	helper.Controllers = []cns.Controller{throw}
	thrower.States[1000] = helper
	changer := hurtProgramWith(ctrlWith("ModifyProjectile", "Time = 2", map[string]string{
		"id": "1000", "redirectid": "enemy, ID", "ground.hittime": "30", "ground.slidetime": "40", "ground.velocity": "-2",
	}))
	changer.IkemenVersion = [3]uint16{1, 0, 0}
	state, progs, rts := projMatch(t, thrower, 900)
	progs[1] = changer
	rts[1], _ = changer.NewRuntime(state.Fighters[match.SideP2])
	final, _ := runProj(t, state, progs, rts, 5)
	rt := final.Fighters[match.SideP1]
	if len(rt.Projectiles) != 1 || rt.Projectiles[0].HitDef.Parameters["ground.hittime"] != "30" {
		t.Fatalf("projectiles = %+v, want one, changed by the fighter of the other version", rt.Projectiles)
	}
	got := landingParams(rt.Projectiles[0])
	if got.GuardHitTime != 12 || got.GuardSlideTime != 7 || got.GuardCtrlTime != 7 {
		t.Errorf("guard hit, slide and control times %d, %d, %d, want 12, 7, 7: those of a MUGEN character's HitDef as thrown (slideOfMUGEN)", got.GuardHitTime, got.GuardSlideTime, got.GuardCtrlTime)
	}
	if push := got.CornerPush(false)[0]; push != float64(float32(-6)*float32(1.3)) {
		t.Errorf("corner push = %v, want 1.3 times guard.velocity as thrown", push)
	}
}

// Each change writes what it names on what the last left: two in a row keep both, and what neither names as thrown.
func TestProjectile_TwoChangesInARow_KeepBothAndWhatNeitherNames(t *testing.T) {
	thrown := map[string]string{"ground.velocity": "-5, -3", "damage": "50", "animtype": "Hard"}
	first, second := map[string]string{"ground.velocity": "-9, 0"}, map[string]string{"damage": "200", "animtype": "Light"}
	before, after, _ := throwAndChange(t, true, thrown, first, second)
	was, now := landingParams(before), landingParams(after)
	if now.GroundVelocityX != -9 || now.GroundVelocityY != 0 || now.AnimType != 0 || after.HitDef.Parameters["damage"] != "200" {
		t.Errorf("ground velocity %v, %v, animtype %d, damage %q, want -9, 0, 0 and 200 written", now.GroundVelocityX, now.GroundVelocityY, now.AnimType, after.HitDef.Parameters["damage"])
	}
	if now.GuardVelocityX != was.GuardVelocityX || now.GetPower != was.GetPower || now.AirAnimType != was.AirAnimType || now.ForceStand != was.ForceStand {
		t.Errorf("guard velocity %v, getpower %v, air.animtype %d, forcestand %v, want as thrown %v, %v, %d, %v",
			now.GuardVelocityX, now.GetPower, now.AirAnimType, now.ForceStand, was.GuardVelocityX, was.GetPower, was.AirAnimType, was.ForceStand)
	}
}

// A projectile that lands a hit before and one after a change gives the power it was thrown to give each time: a hit reads the HitDef of
// the throw, not the damage written since. It stays on the defender (velocity 0, projremove 0, projhits 2, projmisstime 5), lands once at
// its 50 of damage, is changed to 200, and lands again: the defender loses 50 then 200, and gets the power of 50 of damage twice.
func TestProjectile_ChangedThenLandingTwoHits_GivesThePowerAsThrown(t *testing.T) {
	thrown := map[string]string{"damage": "50", "attr": "S, SP", "velocity": "0, 0", "offset": "20, 0", "projremove": "0", "projhits": "2", "projmisstime": "5"}
	prog := casterProgram(map[string]string{"projid": "1000"})
	for key, value := range thrown {
		prog.States[0].Controllers[0].Parameters[key] = value
	}
	prog.States[0] = appendChanges(prog.States[0], true, []map[string]string{{"damage": "200"}})
	state, progs, rts := projMatch(t, prog, 20)
	final, _ := runProj(t, state, progs, rts, 10)
	attacker, defender := final.Fighters[match.SideP1].Context, final.Fighters[match.SideP2].Context
	if defender.Health != 1000-50-200 {
		t.Fatalf("the defender has %d life, want 750: a hit of 50, then one of the 200 written", defender.Health)
	}
	if attacker.Power != 70 || defender.Power != 60 {
		t.Errorf("power of the attacker %d and of the defender %d, want 70 and 60: 35 and 30 for each of two hits, of 50 damage as thrown", attacker.Power, defender.Power)
	}
}

// modifyProjectile.Run has no case for the corner push distances, unhittabletime or missonoverride, which hitDef.runSub
// reads (bytecode.go:7577-7990 against 8433-9560): a ModifyProjectile that names them changes nothing.
func TestProjectile_ParametersModifyProjectileDoesNotWrite_AreLeftAlone(t *testing.T) {
	thrown := map[string]string{"ground.velocity": "-5", "unhittabletime": "4, 6"}
	changes := map[string]string{"ground.cornerpush.veloff": "-20", "unhittabletime": "9", "missonoverride": "1", "damage": "70"}
	before, after, _ := throwAndChange(t, true, thrown, changes)
	was, now := landingParams(before), landingParams(after)
	if now != was {
		t.Errorf("after the change the HitDef is %+v, want as thrown %+v", now, was)
	}
	if after.HitDef.Parameters["damage"] != "70" || after.HitDef.Parameters["unhittabletime"] != "4, 6" {
		t.Errorf("parameters = %v, want the damage written and the unhittabletime as thrown", after.HitDef.Parameters)
	}
}

// fall.envshake.phase not written is chosen when the shake runs, from the frequency it has then, not when the HitDef is
// read (finalizeParams fills only the amplitude; fallEnvShake.Run then setDefaultPhase, bytecode.go:11115-11127,
// system.go:6700-6708).
func TestProjectile_FallEnvShakePhaseNotWritten_FollowsTheFrequencyWhenTheShakeRuns(t *testing.T) {
	for _, c := range []struct {
		name, thrown, changed string
		want                  float64
	}{{"thrown at 60, changed to 120", "60", "120", 90}, {"thrown at 120, changed to 60", "120", "60", 0}} {
		thrown := map[string]string{"fall.envshake.time": "10", "fall.envshake.freq": c.thrown}
		_, after, rt := throwAndChange(t, false, thrown, map[string]string{"fall.envshake.freq": c.changed})
		var g evaluator.GetHit
		giveFall(&g, landingParams(after), 1, 1)
		if g.FallEnvShake.ShakePhase() != c.want {
			t.Errorf("%s: phase %v, want %v", c.name, g.FallEnvShake.ShakePhase(), c.want)
		}
		_ = rt
	}
	thrown := map[string]string{"fall.envshake.time": "10", "fall.envshake.freq": "60", "fall.envshake.phase": "30"}
	_, after, _ := throwAndChange(t, false, thrown, map[string]string{"fall.envshake.freq": "120"})
	var g evaluator.GetHit
	giveFall(&g, landingParams(after), 1, 1)
	if g.FallEnvShake.ShakePhase() != 30 {
		t.Errorf("a phase written: %v, want 30", g.FallEnvShake.ShakePhase())
	}
}

// ProjVar tests the whole mask of guardflag, as hitflag (bytecode.go:3955): every letter counts, F included.
func TestProjectile_ProjVarGuardFlag_ReadsEveryLetter(t *testing.T) {
	before, _, _ := throwAndChange(t, false, map[string]string{"guardflag": "MAF"}, map[string]string{"damage": "1"})
	if got := projectileState(&before).GuardFlag; got&combat.HitFall == 0 || got&combat.HitAir == 0 || got&combat.HitHigh == 0 {
		t.Errorf("guardflag MAF reads %b, want F, A and H set", got)
	}
}

// A fall.envshake.phase not written gives the fighter hit a phase of 0, as v1.0.0's NaN reads in GetHitVar, whatever the
// frequency: the default 90 is chosen when the shake runs (ShakePhase), not when the HitDef is read (char.go:799).
func TestGiveFall_PhaseNotWrittenAtFrequency120_ReadsZero(t *testing.T) {
	params := combat.ParseHitDef(map[string]string{"fall.envshake.time": "10", "fall.envshake.freq": "120"})
	var g evaluator.GetHit
	giveFall(&g, params, 1, 1)
	if g.FallEnvShake.Phase != 0 || g.FallEnvShake.PhaseWritten {
		t.Errorf("phase %v written %v, want 0 and not written", g.FallEnvShake.Phase, g.FallEnvShake.PhaseWritten)
	}
	if g.FallEnvShake.ShakePhase() != 90 {
		t.Errorf("ShakePhase %v, want 90 from the frequency", g.FallEnvShake.ShakePhase())
	}
}
