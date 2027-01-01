package engine

import (
	"math"
	"math/bits"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// p2Slot is the slot of the fighter's P2, Ikemen GO's "p2": the nearest enemy
// by distance along the fighter's facing, an enemy behind counting BehindBuffer farther
// so the fighter turns less when surrounded, ties to the lower slot; enemies
// that are over KO (state 5150) or on standby are not one (enemyNear with the p2 list,
// v1.0.0, char.go:14258-14330; SCF_over_ko at 12249). It is -1 when the
// fighter has no such enemy: it then turns to the last P2 it had (lastP2, p2EnemyBackup,
// v1.0.0, char.go:6534-6544) and its triggers read nobody.
// shortcut: the distance is in stage units, without localcoord scaling.
func p2Slot(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) int {
	ctx := &runtimes[slot].Context
	x := match.ToCommon(ctx.Position.X, ctx.Scl())
	if bind := &ctx.GetHit.Bind; bind.Held {
		x = evaluator.DistancePlace(ctx, placementOf(binderOf(runtimes, bind))).X
	}
	return p2SlotAt(state, runtimes, slot, ctx.Side, x, ctx.Facing)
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

// p2SlotAt is p2Slot for a character of the player in slot, of teamside side, at x of the common space facing facing:
// a helper has its own P2, the enemy nearest to it, not to its player
// (enemyNear sorts from the character itself, char.go:5464, 15066-15100).
func p2SlotAt(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, side match.Side, x float64, facing match.Facing) int {
	best, bestDist := -1, 0.0
	for other := 0; other < match.MaxPlayers; other++ {
		if !state.IsPresent(other) || !isEnemy(state, runtimes, side, other) || runtimes[other].Context.OverKO {
			continue
		}
		// The distance is in the searching fighter's space.
		reader := &runtimes[slot].Context
		gap := match.ToCommon(runtimes[other].Context.Position.X, runtimes[other].Context.Scl()) - x
		dist := match.FromCommon(gap, reader.Scl()) * facingSign(facing)
		if dist < 0 {
			dist -= reader.BehindBuffer()
		}
		dist = math.Abs(dist)
		if best >= 0 && dist >= bestDist {
			continue
		}
		best, bestDist = other, dist
	}
	return best
}

// opponentProgramSlot is the slot of the program a fighter's opponent-side
// states and animations come from: the owner of the custom state it runs
// (Ikemen GO's ss.sb.playerNo), else its P2, else the last one it had, else its own.
// shortcut: the slot an animation of the opponent came from is not kept: it is taken for the P2's.
func opponentProgramSlot(ctx *evaluator.Context, p2 int, last lastP2) int {
	switch {
	case ctx.InOpponentStates:
		return ctx.StateOwner
	case p2 >= 0:
		return p2
	case last.known:
		return last.slot
	}
	return ctx.SelfSlot()
}

// lastP2 is the slot of the last P2 a player had, which it still turns to once it has none (p2EnemyBackup,
// v1.0.0, char.go:3374, 5140-5143, 6534-6544); known is false until it has had one.
type lastP2 struct {
	slot  int
	known bool
}

// contextAt is the Context of the player in slot, nil for none.
func contextAt(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) *evaluator.Context {
	if slot < 0 || !state.IsPresent(slot) {
		return nil
	}
	return &runtimes[slot].Context
}

// givesP2 gives ctx, the Context of the player in slot, the P2 in p2 (-1 for none) and the last one it had, which it
// turns to when it has none. A P2 becomes the last one.
func givesP2(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot, p2 int, ctx *evaluator.Context) {
	rt := &runtimes[slot]
	if p2 >= 0 {
		rt.lastP2 = lastP2{slot: p2, known: true}
	}
	ctx.P2 = contextAt(state, runtimes, p2)
	ctx.P2Backup = nil
	if rt.lastP2.known {
		ctx.P2Backup = contextAt(state, runtimes, rt.lastP2.slot)
	}
}

// playersSeenBy is the list of players a fighter with the P2 p2 reads: every one in a team match, and in a match of two
// the one a fighter with no P2 would not reach otherwise. A fighter with a P2 reaches the other player through it.
func playersSeenBy(state *match.TeamState, p2 int) []*evaluator.Context {
	if bits.OnesCount8(state.Present) > 2 || p2 < 0 {
		return tickWork.players[:]
	}
	return nil
}

// chooseP2Again is Context.SidesChanged: the runner, a player or a helper, looks for its P2 again after a teamside changed.
func chooseP2Again(runner *evaluator.Context) {
	m := runner.Hooks.(*turnHooks)
	if !runner.IsHelper {
		p2 := p2Slot(m.state, m.players, m.slot)
		runner.P2Slot = p2
		givesP2(m.state, m.players, m.slot, p2, runner)
		runner.Players = playersSeenBy(m.state, p2)
		return
	}
	h := findHelper(m.players[m.slot].Helpers, runner.HelperSerial)
	if h == nil {
		return
	}
	p2 := p2SlotAt(m.state, m.players, m.slot, runner.Side, distanceX(m.players, &m.players[m.slot], h), runner.Facing)
	runner.P2, runner.P2Slot = contextAt(m.state, m.players, p2), p2
	runner.Players = playersSeenBy(m.state, p2)
}
