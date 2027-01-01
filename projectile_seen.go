package engine

import (
	"github.com/openkakutou/engine/v2/combat"
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// seeProjectile is Context.SeeProjectile: the active projectile of the player owner with that id (any for a negative
// one) and index, counted from 0 in the order they were thrown (getMultipleProjs, v1.0.0, char.go:7664-7704). Ikemen GO
// throws and modifies a projectile when its controller runs, where the engine keeps the operations for the end of the
// turn: those that runner has queued are done here on a copy.
// shortcut: it is drawn with the player's palettes, the engine keeping neither which helper threw it nor its ownpal.
func seeProjectile(runner, owner *evaluator.Context, id, index int) (evaluator.ProjectileState, bool) {
	m := runner.Hooks.(*turnHooks)
	projectiles := m.projectilesSeen(runner, owner.SelfSlot())
	matching := 0
	for i := range projectiles {
		p := &projectiles[i]
		if p.Status != ProjectileActive || (id >= 0 && p.ID != id) {
			continue
		}
		if matching == index {
			state := projectileState(p)
			state.Remaps = remapsAsLeft(m.players, runner, owner.SelfSlot(), 0, len(runner.PalRemapOps))
			return state, true
		}
		matching++
	}
	return evaluator.ProjectileState{}, false
}

// seenProjectiles are the projectiles of the player of slot as the fighter of the turn has left them after so many
// controllers of its queue.
type seenProjectiles struct {
	isRead      bool
	slot, ops   int
	projectiles []Projectile
}

// projectilesSeen is projectilesAsLeft, made again only for another player or once runner has queued more.
func (m *turnHooks) projectilesSeen(runner *evaluator.Context, slot int) []Projectile {
	seen := &m.thrown
	if !seen.isRead || seen.slot != slot || seen.ops != len(runner.ProjectileOps) {
		*seen = seenProjectiles{isRead: true, slot: slot, ops: len(runner.ProjectileOps), projectiles: projectilesAsLeft(m.players[slot].Projectiles, runner, slot, m.players)}
	}
	return seen.projectiles
}

// projectilesAsLeft is a copy of the projectiles of the player of slot with the throws and the changes runner has
// queued for it done on it, in their order, or the projectiles themselves when it has queued none.
func projectilesAsLeft(projectiles []Projectile, runner *evaluator.Context, slot int, players *[match.MaxPlayers]FighterRuntime) []Projectile {
	if !queuesFor(runner.ProjectileOps, slot) {
		return projectiles
	}
	seen := FighterRuntime{Context: evaluator.Context{Consts: players[slot].Context.Consts, LocalScl: players[slot].Context.LocalScl}}
	seen.Projectiles = slices.Clone(projectiles)
	for i := range runner.ProjectileOps {
		op := &runner.ProjectileOps[i]
		if op.Owner != slot {
			continue
		}
		if op.Changes {
			changeProjectiles(op, runner.Scl(), &seen)
			continue
		}
		// A throw is seen when it ran on the fighter itself or on the player it is for: the one a helper of another threw
		// for is left to its turn.
		if op.By == runner.Ref() {
			seen.Projectiles = append(seen.Projectiles, thrownProjectile(&op.Spawn, runner))
		} else if op.By.Serial == 0 {
			seen.Projectiles = append(seen.Projectiles, thrownProjectile(&op.Spawn, &players[op.By.Slot].Context))
		}
	}
	return seen.Projectiles
}

// queuesFor reports an op for the player of slot, looked at where it is: an op is large.
func queuesFor(ops []evaluator.ProjectileOp, slot int) bool {
	for i := range ops {
		if ops[i].Owner == slot {
			return true
		}
	}
	return false
}

func projectileState(p *Projectile) evaluator.ProjectileState {
	// ProjVar tests the whole mask of guardflag, as of hitflag (bytecode.go:3955): HitDefParams.GuardFlag has three letters.
	guardFlag, _ := combat.ParseFlags(p.HitDef.Parameters["guardflag"])
	return evaluator.ProjectileState{
		ID: p.ID, Anim: p.Anim, AnimElapsed: p.AnimTime, Time: p.Written.Time, Facing: p.Facing, Scl: p.LocalScl(),
		Pos: [2]float64{p.Position.X, 0 - p.Position.Y}, Vel: p.Velocity, Accel: p.Accel, VelMul: p.VelMul, RemVel: p.RemVel,
		Scale: p.Scale, Angle: p.Angle,
		HitAnim: p.HitAnim, RemAnim: p.RemAnim, CancelAnim: p.CancelAnim,
		Hits: p.Hits, HitsMax: p.Written.Hits, Priority: p.Written.Priority, KeepsOnHit: p.KeepsOnHit,
		RemoveTime: p.RemoveTime, MissTime: p.missLeft, PauseMoveTime: p.PauseMoveTime, SuperMoveTime: p.SuperMoveTime,
		EdgeBound: p.EdgeBound, StageBound: p.StageBound, HeightBound: p.HeightBound,
		SprPriority: p.SprPriority, LayerNo: p.LayerNo, Shadow: p.Shadow, Side: p.Side,
		Attr: p.hitParams.Attr, GuardFlag: guardFlag, HitFlag: p.hitParams.HitFlag,
		Position: p.Position, Space: p.space(),
	}
}
