package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/combat"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A hit that takes the defender's whole life makes it fall with the fall
// animation type and adds the KO velocities of its constants to the
// knock-back (char.go:12012-12055): on the ground, x 3 and y -4 become
// 3 + 2.5 and -4 - 2 (velocity.ground.gethit.ko.add -2.5, -2, ymin -6).
func TestTick_AHitTakingTheWholeLifeMakesTheDefenderFallWithTheKOVelocities(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(map[string]string{"damage": "5000", "ground.velocity": "-3,-4", "fall.animtype": "Back"}), 40)
	final, _ := runProj(t, state, progs, rts, 1)
	g := final.Fighters[match.SideP2].Context.GetHit
	if !g.Fall || g.AnimType != 3 || g.Xvel != 5.5 || g.Yvel != -6 {
		t.Errorf("get hit = fall %v, animtype %d, xvel %v, yvel %v; want true, 3 (Back), 5.5, -6", g.Fall, g.AnimType, g.Xvel, g.Yvel)
	}
}

// A hit that leaves life does not: its velocities and animation type stay.
func TestTick_AHitLeavingLifeKeepsTheDefendersKnockBack(t *testing.T) {
	state, progs, rts := projMatch(t, helperHitter(map[string]string{"damage": "999", "ground.velocity": "-3,-4", "fall.animtype": "Back", "animtype": "Light"}), 40)
	final, _ := runProj(t, state, progs, rts, 1)
	g := final.Fighters[match.SideP2].Context.GetHit
	if g.Fall || g.AnimType != 0 || g.Xvel != 3 || g.Yvel != -4 {
		t.Errorf("get hit = fall %v, animtype %d, xvel %v, yvel %v; want false, 0 (Light), 3, -4", g.Fall, g.AnimType, g.Xvel, g.Yvel)
	}
}

// The KO velocities by stance and by what the knock-back already is
// (char.go:12021-12051): in the air x only moves when it is not 0, y (negative
// upward) is brought down to ymin when it is above it (-3 in the air, -6 on
// the ground); on the ground a knock-back with no y speed has
// its x times ko.xmul first, and a lying fighter's is left alone.
func TestKnockOut_AddsTheKOVelocitiesOfTheStance(t *testing.T) {
	for _, tc := range []struct {
		name       string
		stance     byte
		xvel, yvel float64
		wantX      float64
		wantY      float64
	}{
		{"air, pushed right", 'A', 3, -4, 5.5, -6},
		{"air, pushed left", 'A', -3, -4, -5.5, -6},
		{"air, no x", 'A', 0, -4, 0, -6},
		{"air, nearly flat", 'A', 3, 0, 5.5, -3},
		{"air, going down", 'A', 3, 2, 5.5, 2},
		{"ground, sliding", 'S', 3, 0, 4.480000019073486, -6},
		{"ground, popped up", 'C', 3, -4, 5.5, -6},
		{"lying", 'L', 3, -4, 3, -4},
	} {
		ctx := &evaluator.Context{StateType: tc.stance}
		g := evaluator.GetHit{Xvel: tc.xvel, Yvel: tc.yvel}
		knockOut(ctx, &g, 2)
		if !g.Fall || g.AnimType != 2 || g.Xvel != tc.wantX || g.Yvel != tc.wantY {
			t.Errorf("%s: fall %v, animtype %d, xvel %v, yvel %v; want true, 2, %v, %v", tc.name, g.Fall, g.AnimType, g.Xvel, g.Yvel, tc.wantX, tc.wantY)
		}
	}
}

// nokofall and nokovelocity keep the fall and the velocities out.
func TestKnockOut_ObeysNoKOFallAndNoKOVelocity(t *testing.T) {
	ctx := &evaluator.Context{StateType: 'S'}
	for _, flag := range []string{"nokofall", "nokovelocity"} {
		if err := ctx.Asserted.Set(flag, true); err != nil {
			t.Fatal(err)
		}
	}
	g := evaluator.GetHit{Xvel: 3, Yvel: -4}
	knockOut(ctx, &g, 2)
	if g.Fall || g.AnimType != 0 || g.Xvel != 3 || g.Yvel != -4 {
		t.Errorf("get hit = fall %v, animtype %d, xvel %v, yvel %v; want it untouched", g.Fall, g.AnimType, g.Xvel, g.Yvel)
	}
}

// A guard that takes the whole life is a KO as well (the block of
// char.go:12012-12055 runs for guards): the knock-back gets the KO velocities.
// Standing, guard velocity 6 with no y speed: x 6 * 0.66 + 2.5, y 0 - 2 raised to ymin -6.
func TestGuardReaction_ThatKillsGivesTheKnockBackTheKOVelocities(t *testing.T) {
	ctx := &evaluator.Context{StateType: 'S'}
	guardReaction(ctx, combat.HitDefParams{GuardVelocityX: -6, GuardHitTime: 10, GuardSlideTime: 10, GuardCtrlTime: 10, FallAnimType: 3}, match.FacingRight, true, 1, 1)
	g := ctx.GetHit
	if !g.Fall || g.AnimType != 3 || math.Abs(g.Xvel-6.46) > 1e-5 || g.Yvel != -6 {
		t.Errorf("guard KO get hit = fall %v, animtype %d, xvel %v, yvel %v; want true, 3, 6.46, -6", g.Fall, g.AnimType, g.Xvel, g.Yvel)
	}
}

// A HitDef with kill = 0 leaves one life whatever its damage (computeDamage,
// char.go:8907-8915); the default kills.
func TestTick_AHitWithKillZeroLeavesOneLifeAndNoKOFall(t *testing.T) {
	for kill, want := range map[string]int{"0": 1, "1": 0} {
		state, progs, rts := projMatch(t, helperHitter(map[string]string{"damage": "5000", "kill": kill}), 40)
		final, all := runProj(t, state, progs, rts, 2)
		if life := final.State.Fighters[match.SideP2].Health; life != want {
			t.Errorf("kill = %s: defender life = %d, want %d", kill, life, want)
		}
		if fall := all[0].Fighters[match.SideP2].Context.GetHit.Fall; fall != (kill == "1") {
			t.Errorf("kill = %s: fall = %v, want %v", kill, fall, kill == "1")
		}
	}
}

// A guard that takes the whole life follows the get-hit chain of the hit (char.go:12602-12625): 5080 for a fighter
// lying on the ground, 5070 for a trip, else 5000 or 5020 by stance after forcestand. The match probe-target, tick 884.
func TestGuardReaction_ThatKillsFollowsTheGetHitChain(t *testing.T) {
	for _, c := range []struct {
		name   string
		ctx    evaluator.Context
		params combat.HitDefParams
		want   int
	}{
		{"a trip", evaluator.Context{StateType: 'S'}, combat.HitDefParams{GroundType: 3}, 5070},
		{"lying on the ground", evaluator.Context{StateType: 'L'}, combat.HitDefParams{}, 5080},
		{"crouching with forcestand", evaluator.Context{StateType: 'C'}, combat.HitDefParams{ForceStand: true}, 5000},
		{"standing", evaluator.Context{StateType: 'S'}, combat.HitDefParams{}, 5000},
		{"in the air", evaluator.Context{StateType: 'A'}, combat.HitDefParams{}, 5020},
	} {
		if got := guardReaction(&c.ctx, c.params, match.FacingRight, true, 1, 1); got != c.want {
			t.Errorf("%s: the guard that kills enters %d, want %d", c.name, got, c.want)
		}
	}
}
