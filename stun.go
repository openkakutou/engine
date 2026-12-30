package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// noteStunPoints notes what a landed hit takes off the dizzy points, or a guard off the guard points, taken with the
// damage in the defender's next action (v1.0.0, char.go:11352-11371): the value the HitDef writes, else a share of its
// written damage by the attacker's constants, even on guard (char.go:940-957); scaled as damage by the attacker's
// attack and the defender's defence, but not kept within its life.
func noteStunPoints(defender, attacker *evaluator.Context, params *combat.HitDefParams, written map[string]string, guarded bool) {
	if guarded {
		if defender.Asserted.Has("noguardpointsdamage") {
			return
		}
		attack := attackOver100(attacker, attacker.HasAttackMulGuardPoints, attacker.AttackMulGuardPoints)
		points := writtenOrShare(params.GuardPoints, attacker, params.Attr, written, "lifetoguardpointsmul")
		defender.PendingGuardPoints += scaledPoints(points, attack, defender)
		return
	}
	if defender.Dizzy || defender.Asserted.Has("nodizzypointsdamage") {
		return
	}
	attack := attackOver100(attacker, attacker.HasAttackMulDizzyPoints, attacker.AttackMulDizzyPoints)
	points := writtenOrShare(params.DizzyPoints, attacker, params.Attr, written, "lifetodizzypointsmul")
	defender.PendingDizzyPoints += scaledPoints(points, attack, defender)
}

// writtenOrShare is the points a HitDef writes, else its damage times the attacker's constant default.<mul>, or
// super.<mul> for a hyper.
func writtenOrShare(points int, attacker *evaluator.Context, attr int32, written map[string]string, mul string) int {
	if points != combat.Unwritten {
		return points
	}
	damage, _ := combat.Damages(combat.DamageParams{Damage: written["damage"]})
	return int(float32(damage) * float32(lifeToPoints(attacker, attr, mul)))
}

// lifeToPoints is the constant of the attacker that turns life into points: super.<mul> for a hyper, else
// default.<mul>.
func lifeToPoints(attacker *evaluator.Context, attr int32, mul string) float64 {
	if evaluator.IsHyper(attr) {
		return attacker.Consts.Lookup("super." + mul).Number
	}
	return attacker.Consts.Lookup("default." + mul).Number
}

// scaledPoints is computeDamage without the bounds of the life (v1.0.0, char.go:8667-8696): times the attack, over the
// defender's final defence, a loss under 1 counting 1.
func scaledPoints(points int, attack float64, defender *evaluator.Context) int {
	scaled := float64(points) * attack
	if defence := defender.FinalDefence(); defence != 0 {
		scaled /= defence
	}
	if scaled > 0 && scaled < 1 {
		scaled = 1
	}
	return int(math.Round(scaled))
}

// takeStunPoints takes what the hits of the last tick noted off the points of a fighter in a hit state, and forgets it
// in any case (v1.0.0, char.go:12068-12079).
func takeStunPoints(ctx *evaluator.Context) {
	if ctx.MoveType == 'H' {
		statemachine.AddDizzyPoints(ctx, -float64(ctx.PendingDizzyPoints))
		statemachine.AddGuardPoints(ctx, -float64(ctx.PendingGuardPoints))
	}
	ctx.PendingDizzyPoints, ctx.PendingGuardPoints = 0, 0
}

// targetStunPoints is the points a TargetDizzyPointsAdd or a TargetGuardPointsAdd adds, over the target's defence unless
// absolute, never more than its life less 1, but with no life in the states of an Ikemen GO character (computeDamage
// without kill, v1.0.0, char.go:8472-8495 and 8687-8691).
func targetStunPoints(attacker, target *evaluator.Context, op evaluator.TargetOp) float64 {
	add := float64(op.Value)
	if defence := target.FinalDefence(); !op.Absolute && defence != 0 {
		add /= defence
	}
	if add > 0 && add < 1 {
		add = 1
	}
	if add != 0 && add >= float64(target.Health) && (target.Health > 0 || !inIkemenStates(attacker, target)) {
		add = float64(target.Health - 1)
	}
	return add
}

// giveStunSettings has the points of the fighter and of its helpers count or not, before anyone acts: another may change
// them before their own turn.
func giveStunSettings(rt *FighterRuntime, cfg *TickConfig) {
	rt.Context.CountsDizzyPoints, rt.Context.CountsGuardPoints = cfg.DizzyPoints, cfg.GuardPoints
	for h := range rt.Helpers {
		ctx := &rt.Helpers[h].Context
		ctx.CountsDizzyPoints, ctx.CountsGuardPoints = cfg.DizzyPoints, cfg.GuardPoints
	}
}
