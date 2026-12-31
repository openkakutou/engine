package engine

import (
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// p2Slot is the slot of the fighter's P2, Ikemen GO's "p2": the nearest enemy
// by distance along the fighter's facing, an enemy behind counting BehindBuffer farther
// so the fighter turns less when surrounded, ties to the lower slot; enemies
// that are over KO (state 5150) are skipped (enemyNear with the p2 list,
// char.go:15015-15080, 3973-4040, SCF_over_ko at 12807). It is -1 when the
// fighter has no enemy.
// With every enemy over KO or on standby (isOutOfFight) it is the nearest of them, whom the
// fighter still turns to but whom its triggers do not see (Context.P2Last).
// shortcut: Ikemen GO turns to the last one it had (p2EnemyBackup, v1.0.0, char.go:6534-6544),
// which among several enemies may be another; the distance is in stage units, without
// localcoord scaling.
func p2Slot(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) int {
	ctx := &runtimes[slot].Context
	x := match.ToCommon(ctx.Position.X, ctx.Scl())
	if bind := &ctx.GetHit.Bind; bind.Held {
		x = evaluator.DistancePlace(ctx, placementOf(binderOf(runtimes, bind))).X
	}
	return p2SlotAt(state, runtimes, slot, x, ctx.Facing)
}

// isOutOfFight reports the enemy of slot nobody has for P2: it is over KO, once it has reached
// state 5150, or on standby (enemyNear with the p2 list, v1.0.0, char.go:14286-14289; match
// eko-moves-ko, tick 5050).
func isOutOfFight(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) bool {
	return slot >= 0 && (runtimes[slot].Context.OverKO || state.IsStandby(slot))
}

// distanceX is the x a helper counts its distances from, in the common space.
func distanceX(runtimes *[match.MaxPlayers]FighterRuntime, rt *FighterRuntime, h *Helper) float64 {
	if bind := &h.Context.GetHit.Bind; bind.Held {
		return evaluator.DistancePlace(&h.Context, placementOf(binderOf(runtimes, bind))).X
	}
	binder := helperBinder(rt, h)
	if binder == nil {
		return match.ToCommon(h.Context.Position.X, h.Context.Scl())
	}
	return evaluator.DistancePlace(&h.Context, evaluator.Placement{Valid: true, FighterState: binder.FighterState, Scl: binder.Scl()}).X
}

// placementOf is where a fighter stands, nowhere for nil.
func placementOf(rt *FighterRuntime) evaluator.Placement {
	if rt == nil {
		return evaluator.Placement{}
	}
	return evaluator.Placement{Valid: true, FighterState: rt.Context.FighterState, Scl: rt.Context.Scl()}
}

// p2SlotAt is p2Slot for a character at x of the common space facing facing, of the side of
// slot: a helper has its own P2, the enemy nearest to it, not to its player
// (enemyNear sorts from the character itself, char.go:5464, 15066-15100).
func p2SlotAt(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, x float64, facing match.Facing) int {
	if best := nearestEnemy(state, runtimes, slot, x, facing, false); best >= 0 {
		return best
	}
	return nearestEnemy(state, runtimes, slot, x, facing, true)
}

// nearestEnemy is p2Slot's search; withStandby counts the enemies on standby
// too, the fallback when every enemy is on standby (Ikemen GO then has no P2).
func nearestEnemy(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, x float64, facing match.Facing, withStandby bool) int {
	best, bestKnockedOut, bestDist := -1, false, 0.0
	for other := 0; other < match.MaxPlayers; other++ {
		if !state.IsPresent(other) || !(isEnemy(state, runtimes, slot, other) || (withStandby && runtimes[other].Context.Side >= 0 && runtimes[other].Context.Side != runtimes[slot].Context.Side)) {
			continue
		}
		knockedOut := runtimes[other].Context.OverKO
		// The distance is in the searching fighter's space.
		reader := &runtimes[slot].Context
		gap := match.ToCommon(runtimes[other].Context.Position.X, runtimes[other].Context.Scl()) - x
		dist := match.FromCommon(gap, reader.Scl()) * facingSign(facing)
		if dist < 0 {
			dist -= reader.BehindBuffer()
		}
		dist = math.Abs(dist)
		if best >= 0 && knockedOut && !bestKnockedOut {
			continue
		}
		if best >= 0 && knockedOut == bestKnockedOut && dist >= bestDist {
			continue
		}
		best, bestKnockedOut, bestDist = other, knockedOut, dist
	}
	return best
}

// opponentProgramSlot is the slot of the program a fighter's opponent-side
// states and animations come from: the owner of the custom state it runs
// (Ikemen GO's ss.sb.playerNo), else its P2.
func opponentProgramSlot(ctx *evaluator.Context, p2 int) int {
	if ctx.InOpponentStates {
		return ctx.StateOwner
	}
	return p2
}
