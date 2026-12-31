package engine

import (
	"slices"

	"github.com/openkakutou/engine/v2/combat"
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
// throws and changes.
type seenProjectiles struct {
	isRead                bool
	slot, throws, changes int
	projectiles           []Projectile
}

// projectilesSeen is projectilesAsLeft, made again only for another player or once runner has thrown or changed more.
func (m *turnHooks) projectilesSeen(runner *evaluator.Context, slot int) []Projectile {
	throws, changes := len(runner.NewProjectiles), len(runner.ProjectileChanges)
	seen := &m.thrown
	if !seen.isRead || seen.slot != slot || seen.throws != throws || seen.changes != changes {
		*seen = seenProjectiles{isRead: true, slot: slot, throws: throws, changes: changes, projectiles: projectilesAsLeft(m.players[slot].Projectiles, runner, slot, m.players)}
	}
	return seen.projectiles
}

// projectilesAsLeft is a copy of the projectiles of the player of slot with the throws and the changes runner has
// queued done on it, or the projectiles themselves when it has queued none.
func projectilesAsLeft(projectiles []Projectile, runner *evaluator.Context, slot int, players *[match.MaxPlayers]FighterRuntime) []Projectile {
	if len(runner.NewProjectiles) == 0 && len(runner.ProjectileChanges) == 0 {
		return projectiles
	}
	isOwn := slot == runner.SelfSlot()
	seen := FighterRuntime{Context: evaluator.Context{Consts: players[slot].Context.Consts, LocalScl: players[slot].Context.LocalScl}}
	seen.Projectiles = slices.Clone(projectiles)
	forEachThrow(runner, func(s *evaluator.ProjectileSpawn) {
		if isOwn {
			seen.Projectiles = append(seen.Projectiles, thrownProjectile(s, runner))
		}
	}, func(change *evaluator.ProjectileChange) {
		if change.Slot == slot || (change.Slot < 0 && isOwn) {
			changeProjectiles(change, runner.Scl(), &seen)
		}
	})
	return seen.Projectiles
}

func projectileState(p *Projectile) evaluator.ProjectileState {
	guardFlag, _ := combat.ParseFlags(p.HitDef.Parameters["guardflag"])
	attr, _ := evaluator.ParseAttr(p.HitDef.Parameters["attr"], true)
	return evaluator.ProjectileState{
		ID: p.ID, Anim: p.Anim, AnimElapsed: p.AnimTime, Time: p.Written.Time, Facing: p.Facing, Scl: p.LocalScl(),
		Pos: [2]float64{p.Position.X, 0 - p.Position.Y}, Vel: p.Velocity, Accel: p.Accel, VelMul: p.VelMul, RemVel: p.RemVel,
		Scale: p.Scale, Angle: p.Angle,
		HitAnim: p.HitAnim, RemAnim: p.RemAnim, CancelAnim: p.CancelAnim,
		Hits: p.Hits, HitsMax: p.Written.Hits, Priority: p.Written.Priority, KeepsOnHit: p.KeepsOnHit,
		RemoveTime: p.RemoveTime, MissTime: p.missLeft, PauseMoveTime: p.PauseMoveTime, SuperMoveTime: p.SuperMoveTime,
		EdgeBound: p.EdgeBound, StageBound: p.StageBound, HeightBound: p.HeightBound,
		SprPriority: p.SprPriority, LayerNo: p.LayerNo, Shadow: p.Shadow, Side: p.Side,
		Attr: attr, GuardFlag: guardFlag, HitFlag: combat.ParseHitDef(p.HitDef.Parameters).HitFlag,
		Position: p.Position, Space: p.space(),
	}
}
