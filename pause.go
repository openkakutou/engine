package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/stage"
)

// pausedFor reports a fighter frozen by the running pause (Ikemen GO
// pauseStatus, char.go:2791-2802 for projectiles, the same for fighters): a
// SuperPause freezes it without super move time, a Pause without pause move
// time.
func pausedFor(state *match.TeamState, superMoveTime, pauseMoveTime int) bool {
	if state.SuperTime > 0 {
		return superMoveTime <= 0
	}
	if state.PauseTime > 0 {
		return pauseMoveTime <= 0
	}
	return false
}

// tickOrFreeze is tickFighter for a fighter the pause leaves moving, its
// move time counting down; a frozen one stays as it was, showing its current
// frame.
func tickOrFreeze(state *match.TeamState, progs fighterPrograms, runtime FighterRuntime, fighter match.FighterState, opponent evaluator.Opponent, in input.TickInput, tick int, bounds *stage.StageBoundaries, screen [2]float64, camera evaluator.Camera, round int, seed int32) (fighterTickOutput, error) {
	if pausedFor(state, runtime.SuperMoveTime, runtime.PauseMoveTime) {
		runtime.Context.FighterState = fighter
		runtime.Context.Events = nil
		// Its commands were updated for the tick (stepCommands).
		runtime.inputStepped = false
		// A frozen fighter draws nothing, and hands on the match's seed as it is.
		runtime.Context.RandSeed = seed
		// The guard flag is computed again from the keys, a guard state
		// forcing it only while the fighter acts (char.go:12535-12543,
		// 12895-12897).
		runtime.Context.Guarding = canGuardNow(&runtime.Context, in.Directions(fighter.Facing))
		takeHitPower(&runtime.Context)
		runtime.Unsupported, runtime.SkippedCalls = runtime.Unsupported[:0], runtime.SkippedCalls[:0]
		markOverKO(&runtime.Context)
		frame := runtime.shown
		if !runtime.hasShown {
			frame = currentFrame(findAnimation(progs.anims(&runtime.Context), runtime.Context.Anim), runtime.Context.AnimElapsed)
		}
		return fighterTickOutput{Runtime: runtime, Frame: frame, Frozen: true}, nil
	}
	out, err := tickFighter(progs, runtime, fighter, opponent, in, tick, bounds, screen, camera, round, seed)
	takeHitDamage(&out.Runtime.Context)
	takeHitPower(&out.Runtime.Context)
	markOverKO(&out.Runtime.Context)
	endPauseMoveTime(state, &out.Runtime)
	// A Pause or SuperPause the fighter asked for sets its move time at once, which this same
	// cancel takes back while it is in a hit state and no pause runs: the pause that
	// starts next tick holds it (char.go:9394, 12945-12948).
	cancelRequestedMoveTime(state, &out.Runtime)
	switch {
	case state.SuperTime > 0 && out.Runtime.SuperMoveTime > 0:
		out.Runtime.SuperMoveTime--
	case state.PauseTime > 0 && out.Runtime.PauseMoveTime > 0:
		out.Runtime.PauseMoveTime--
	}
	return out, err
}

// cancelRequestedMoveTime takes back the move time of the Pause or SuperPause an acting fighter in
// move type H has asked for when no pause runs (char.go:9394, 12945-12948).
func cancelRequestedMoveTime(state *match.TeamState, rt *FighterRuntime) {
	if rt.Context.Pause.Set && rt.Context.MoveType == 'H' && state.SuperTime <= 0 && state.PauseTime <= 0 {
		rt.Context.Pause.MoveTime = 0
	}
}

// endPauseMoveTime cancels the move times of an acting fighter in move type H
// once no pause runs (char.go:12945-12948), so that those a hit gave it in a
// pause (holdsPauseMoveTime) do not outlive the pause.
func endPauseMoveTime(state *match.TeamState, rt *FighterRuntime) {
	if rt.Context.MoveType == 'H' && state.SuperTime <= 0 && state.PauseTime <= 0 {
		rt.SuperMoveTime, rt.PauseMoveTime = 0, 0
	}
}

// takeHitDamage takes the damage of the hits of the last tick off the
// fighter's life, at the end of its action, when it is in a hit state
// (ghv.damage, char.go:12612-12617). A pause leaves it for later: the line
// is inside the unpaused part of the action.
func takeHitDamage(ctx *evaluator.Context) {
	if ctx.MoveType == 'H' {
		ctx.Health = max(ctx.Health-ctx.PendingHitDamage, 0)
		if ctx.Health == 0 {
			ctx.RedLife = 0
		}
		if ctx.PendingRedLife != 0 {
			statemachine.SetRedLifeTo(ctx, ctx.RedLife-ctx.PendingRedLife)
		}
	}
	ctx.PendingHitDamage = 0
	ctx.PendingRedLife = 0
	ctx.GetHit.Damage = 0
}

// takeHitPower adds the power the hits of the last tick gave the fighter, as
// their striker or their target, at the end of its action, even during a
// pause (ghv.power and mhv.power, char.go:12720-12727), within 0 and its
// power max (setPower, char.go:9019-9030).
func takeHitPower(ctx *evaluator.Context) {
	if ctx.PendingHitPower == 0 {
		return
	}
	ctx.Power = min(max(ctx.Power+ctx.PendingHitPower, 0), ctx.PowerMax())
	ctx.PendingHitPower = 0
}

// unhittableForItsPause makes the fighter whose SuperPause just ran unhittable for it, from
// the hits of this tick on (setSuperPauseTime, char.go:9421-9424).
func unhittableForItsPause(ctx *evaluator.Context) {
	r := &ctx.Pause
	if !r.Set || !r.Super || !r.Unhittable {
		return
	}
	ctx.UnhittableTime = r.Time
	if r.Time > 0 {
		ctx.UnhittableTime++
	}
}

// startPause starts the Pause or SuperPause the fighter asked for this tick,
// in the next tick as Ikemen GO buffers it (setPauseTime, setSuperPauseTime,
// char.go:9384-9440): the pause time, the fighter's move time; for a
// SuperPause the darkening, the power it adds, its effect explod (shown
// through the pause) and its p2defmul, which raises
// the defence of an opponent already being hit (char.go:9430-9440,
// 12987-12995, issue 3814).
func startPause(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int) {
	rt := &runtimes[slot]
	r := rt.Context.Pause
	rt.Context.Pause = evaluator.PauseRequest{}
	if !r.Set {
		return
	}
	if !r.Super {
		state.PauseTime, rt.PauseMoveTime = r.Time, r.MoveTime
		state.PauseEndCmdBufTime = r.EndCmdBufTime
		return
	}
	state.SuperTime, state.SuperDarken, rt.SuperMoveTime = r.Time, r.Darken, r.MoveTime
	state.SuperEndCmdBufTime = r.EndCmdBufTime
	c := &rt.Context
	c.Power = min(max(c.Power+r.PowerAdd, 0), c.PowerMax())
	if r.Anim >= 0 && len(rt.Explods) < explodMax {
		// bytecode.go:11226-11240: layer 1, its own palette, no id.
		effect := newExplod(0)
		effect.Anim, effect.Common, effect.BaseFacing = r.Anim, r.AnimCommon, c.Facing
		effect.Moved, effect.Rel = c.Position, [2]float64{r.Pos[0] * facingSign(c.Facing), r.Pos[1]}
		effect.RemoveTime, effect.OnTop, effect.MovesInPause, effect.PosType, effect.Space = -2, true, true, "p1", "stage"
		effect.OwnPal, effect.LayerNo = true, 1
		effect.place(evaluator.Camera{})
		rt.Explods = append(rt.Explods, effect)
	}
	// The defence rises for every enemy already being hit (char.go:9430-9440:
	// every fighter of another team).
	for other := 0; other < match.MaxPlayers; other++ {
		if !state.IsPresent(other) || !isEnemy(state, slot, other) {
			continue
		}
		opponent := &runtimes[other].Context
		if opponent.MoveType != 'H' {
			continue
		}
		current := opponent.SuperDefenceMul
		if current == 0 {
			current = 1
		}
		opponent.SuperDefenceMul = current * r.P2DefMul
	}
}
