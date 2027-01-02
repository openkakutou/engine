package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// pausedFor reports a fighter frozen by the running pause (Ikemen GO
// pauseStatus, char.go:2791-2802 for projectiles, the same for fighters): a
// SuperPause freezes it without super move time, a Pause without pause move
// time. A move time below 0, which only a helper's parameters can give (a number too
// big for an int32 wraps to one), never runs out (v1.0.0, char.go:11725-11730, 11826-11833).
func pausedFor(state *match.TeamState, superMoveTime, pauseMoveTime int) bool {
	if state.SuperTime > 0 {
		return superMoveTime == 0
	}
	if state.PauseTime > 0 {
		return pauseMoveTime == 0
	}
	return false
}

// tickOrFreeze is tickFighter for a fighter the pause leaves moving, its
// move time counting down (runtime.heldByPause tells which); a frozen one stays as it was, showing its current
// frame.
func (r *tickRun) tickOrFreeze(progs fighterPrograms, runtime *FighterRuntime, in input.TickInput) (fighterTickOutput, error) {
	state, seed := r.state, r.state.RandSeed
	if runtime.heldByPause {
		runtime.Context.Events, runtime.Context.SoundCuts = nil, evaluator.SoundCuts{}
		settleInPause(runtime)
		// Its commands were updated for the tick (stepCommands).
		runtime.inputStepped = false
		// A frozen fighter draws nothing, and hands on the match's seed as it is.
		runtime.Context.RandSeed = seed
		runtime.Unsupported, runtime.SkippedCalls = runtime.Unsupported[:0], runtime.SkippedCalls[:0]
		warnings, err := runGlobalState(progs, runtime, in, r.cfg.Tick, r.screen, r.cfg.Camera, state.Round, state.RandSeed)
		if err != nil {
			return fighterTickOutput{}, err
		}
		// The guard flag is computed again from the keys, a guard state
		// forcing it only while the fighter acts (char.go:11960-11968,
		// 12332-12334).
		runtime.Context.Guarding = canGuardNow(&runtime.Context, in.Directions(runtime.Context.Facing).Back)
		takeHitPower(&runtime.Context)
		frame := runtime.shown
		if !runtime.hasShown {
			frame = currentFrame(findAnimation(progs.anims(&runtime.Context), runtime.Context.Anim), runtime.Context.AnimElapsed)
		}
		return fighterTickOutput{Frame: frame, Frozen: true, Warnings: warnings}, nil
	}
	inHitPause := runtime.HitPause > 0
	out, err := tickFighter(progs, runtime, in, r.cfg.Tick, r.screen, r.cfg.Camera, state.Round, seed)
	takeHitDamage(&runtime.Context)
	takeHitPower(&runtime.Context)
	spendMoveTime(state, runtime, inHitPause)
	if runtime.Context.ProjContact.Kind != evaluator.ProjContactNone {
		runtime.Context.ProjContact.Time++ // char.go:12713-12715
	}
	runtime.Context.DustSpacing++
	return out, err
}

// settleInPause ends the action of a char that a pause holds: only a hit pause keeps
// its body from being settled, and the place of its ground dust from being kept (v1.0.0, char.go:11979-11999).
func settleInPause(rt *FighterRuntime) {
	if rt.HitPause <= 0 {
		statemachine.KeepDustPlace(&rt.Context)
		rt.Context.Body.Settle(rt.Context.StateType)
	}
}

// spendMoveTime counts down the move time a char that acted has in the running pause, a helper's
// as a player's; a tick in a hit pause costs none (v1.0.0, char.go:11783-11833).
func spendMoveTime(state *match.TeamState, rt *FighterRuntime, inHitPause bool) {
	endPauseMoveTime(state, rt)
	// A Pause or SuperPause the fighter asked for sets its move time at once, which this same
	// cancel takes back while it is in a hit state and no pause runs: the pause that
	// starts next tick holds it (char.go:9394, 12945-12948).
	cancelRequestedMoveTime(state, rt)
	if inHitPause {
		return
	}
	switch {
	case state.SuperTime > 0 && rt.SuperMoveTime > 0:
		rt.SuperMoveTime--
	case state.PauseTime > 0 && rt.PauseMoveTime > 0:
		rt.PauseMoveTime--
	}
}

// cancelRequestedMoveTime takes back the move time of the Pause or SuperPause an acting fighter in
// move type H has asked for when no pause runs (char.go:9394, 12945-12948).
func cancelRequestedMoveTime(state *match.TeamState, rt *FighterRuntime) {
	if rt.Context.MoveType == 'H' && state.SuperTime <= 0 && state.PauseTime <= 0 {
		rt.Context.Pause.MoveTime, rt.Context.SuperPause.MoveTime = 0, 0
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
		// Received as it is taken (lifeAdd, v1.0.0, char.go:8730-8732; drill-helper-hits, tick 237).
		ctx.ReceivedDamage += min(ctx.Health, ctx.PendingHitDamage)
		statemachine.SetLife(ctx, ctx.Health-ctx.PendingHitDamage)
		if ctx.PendingRedLife != 0 {
			statemachine.SetRedLifeTo(ctx, ctx.RedLife-ctx.PendingRedLife)
		}
	}
	takeStunPoints(ctx)
	ctx.PendingHitDamage = 0
	ctx.PendingRedLife = 0
	ctx.GetHit.Damage = 0
}

// takeHitPower adds the power the hits of the last tick gave the fighter, as
// their striker or their target, at the end of its action, even during a
// pause (ghv.power and mhv.power, char.go:12720-12727), within 0 and its
// power max (setPower, char.go:9019-9030).
func takeHitPower(ctx *evaluator.Context) {
	ctx.MoveHit.Power = 0
	if ctx.PendingHitPower == 0 {
		return
	}
	owner := ctx.Player()
	owner.Power = owner.ClampPower(owner.Power + ctx.PendingHitPower)
	ctx.PendingHitPower = 0
}

// unhittableForItsPause makes the fighter whose SuperPause just ran unhittable for it, from
// the hits of this tick on (setSuperPauseTime, char.go:9421-9424).
func unhittableForItsPause(ctx *evaluator.Context) {
	r := &ctx.SuperPause
	if !r.Set || !r.Unhittable {
		return
	}
	ctx.UnhittableTime = r.Time
	if r.Time > 0 {
		ctx.UnhittableTime++
	}
}

// undarkenForItsPause leaves the char ref, whose SuperPause just ran, out of its darkening, and with it the chars that
// share its palette: its makers up to the first with a palette of its own, and every helper made from there without one
// (propagateIgnoreDarkenTime, v1.0.0, char.go:9197-9253).
func undarkenForItsPause(runtimes *[match.MaxPlayers]FighterRuntime, ref evaluator.TargetRef) {
	r := &runtimeOf(runtimes, ref).Context.SuperPause
	if !r.Set {
		return
	}
	time := r.Time
	if time > 0 {
		time++
	}
	root := &runtimes[ref.Slot]
	top := ref.Serial
	for h := findHelper(root.Helpers, top); h != nil && !h.OwnPal; h = findHelper(root.Helpers, top) {
		if h.Parent != 0 && findHelper(root.Helpers, h.Parent) == nil {
			// Its maker is gone (parent, char.go:4863-4872).
			break
		}
		top = h.Parent
	}
	undarken(root, top, time)
}

// undarken gives time to the char of serial and to the helpers it made that share its palette, theirs included.
func undarken(root *FighterRuntime, serial, time int) {
	rt := root
	if h := findHelper(root.Helpers, serial); h != nil {
		rt = &h.FighterRuntime
	}
	rt.Context.UndarkenedTime = time
	for i := range root.Helpers {
		if h := &root.Helpers[i]; h.Parent == serial && !h.OwnPal && h.Serial != serial {
			undarken(root, h.Serial, time)
		}
	}
}

// runningPauses are the Pause and the SuperPause the chars asked for in a tick, so far.
type runningPauses struct {
	pause, super askedPause
	// inPause and inSuper are the pauses that ran in the tick itself: one asked inside another
	// has a tick less to move (v1.0.0, char.go:9168-9170, 9188-9190).
	inPause, inSuper bool
}

// moveTimeInside is the move time left of one asked in a tick that a pause of the same kind held.
func moveTimeInside(moveTime int, held bool) int {
	if held && moveTime > 0 {
		return moveTime - 1
	}
	return moveTime
}

type askedPause struct {
	asked      bool
	slot, time int
}

// takes reports whether a pause of time asked by a char of slot replaces the one asked before it
// in the tick: a longer one, one of the same player, and one asked from another player's state
// (char.go:9385-9393).
func (p *askedPause) takes(slot, time int, ctx *evaluator.Context) bool {
	if p.asked && p.slot != slot && time <= p.time && !ctx.InOpponentStates {
		return false
	}
	p.asked, p.slot, p.time = true, slot, time
	return true
}

// startPause starts the Pause and the SuperPause a player or a helper asked for this tick: both, the
// second running first (the match athena-98-vs-ant-man of the store, tick 958),
// in the next tick as Ikemen GO buffers it (setPauseTime, setSuperPauseTime,
// char.go:9384-9440): the pause time, the fighter's move time; for a
// SuperPause the darkening, the power it adds, its effect explod (shown
// through the pause), made by the fighter that ran the controller, a helper that left in the tick included (departed).
// Its p2defmul is raiseDefenceOfTheHit's.
func startPause(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, asker actor, rt *FighterRuntime, departed []departedHelper, running *runningPauses) {
	slot := asker.slot
	pause, r := rt.Context.Pause, rt.Context.SuperPause
	rt.Context.Pause, rt.Context.SuperPause = evaluator.PauseRequest{}, evaluator.PauseRequest{}
	if pause.Set {
		rt.PauseMoveTime = moveTimeInside(pause.MoveTime, running.inPause)
		if running.pause.takes(slot, pause.Time, &rt.Context) {
			state.PauseTime = pause.Time
		}
		// Set as the controller runs, even by one that does not replace the pause asked before it, as are the
		// darkening and the command buffer of a SuperPause (bytecode.go:10427, 10473-10475).
		state.PauseEndCmdBufTime = pause.EndCmdBufTime
	}
	if !r.Set {
		return
	}
	rt.SuperMoveTime = moveTimeInside(r.MoveTime, running.inSuper)
	if running.super.takes(slot, r.Time, &rt.Context) {
		state.SuperTime = r.Time
	}
	state.SuperDarken, state.SuperBrightness, state.SuperEndCmdBufTime = r.Darken, r.Brightness, r.EndCmdBufTime
	if r.Anim < 0 {
		return
	}
	maker := pausingRuntime(runtimes, actor{slot: r.By.Slot, serial: r.By.Serial}, departed)
	if maker != nil {
		addPauseEffect(&runtimes[r.By.Slot], maker, r.By.Serial, r)
	}
}

// addPauseEffect shows the effect of the SuperPause r that the fighter maker, of serial in the player root, ran: its
// explod. A helper's explods are its player's.
func addPauseEffect(root, maker *FighterRuntime, serial int, r evaluator.PauseRequest) {
	if len(root.Explods) >= explodMax {
		return
	}
	// A p1 explod of the fighter with no id, on layer 1 with its own palette, in the fighter's space and where it
	// is drawn (superPause.Run, v1.0.0, bytecode.go:10534-10550; setPos and update, char.go:1768-1777, 1986-1992).
	c := &maker.Context
	effect := newExplod(serial)
	effect.Anim, effect.Common, effect.BaseFacing = r.Anim, r.AnimCommon, c.Facing
	effect.Scl = c.Scl()
	follow(&effect, c)
	effect.Rel = [2]float64{r.Pos[0] * facingSign(c.Facing), r.Pos[1]}
	effect.RemoveTime, effect.OnTop, effect.PosType, effect.Space = -2, true, "p1", "stage"
	effect.SuperMoveTime, effect.PauseMoveTime = -1, -1
	effect.OwnPal, effect.LayerNo = true, 1
	effect.place(evaluator.Camera{})
	root.Explods = append(root.Explods, effect)
}

// pauseMakers are the fighters that ran a SuperPause that another holds: the effect of that pause is the explod of the
// fighter that ran it, which can be a helper that destroys itself in the tick.
func pauseMakers(runtimes *[match.MaxPlayers]FighterRuntime, live []int) []evaluator.TargetRef {
	var makers []evaluator.TargetRef
	forEachChar(runtimes, live, func(ref evaluator.TargetRef, rt *FighterRuntime) {
		if rt.Context.SuperPause.Set && rt.Context.SuperPause.By != ref {
			makers = append(makers, rt.Context.SuperPause.By)
		}
	})
	return makers
}

// pausingRuntime is the char a, one that left in the tick included: what it asked for in it holds.
func pausingRuntime(runtimes *[match.MaxPlayers]FighterRuntime, a actor, departed []departedHelper) *FighterRuntime {
	for _, gone := range departed {
		if gone.actor == a {
			return gone.rt
		}
	}
	return runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
}

// raiseDefenceOfTheHit multiplies by the p2defmul of a SuperPause the player of slot, or a
// helper of it, just asked for the defence of the players of another teamside, neutral ones and helpers included, that were being
// hit before the hits of this tick (setSuperPauseTime and update, v1.0.0, char.go:9200-9211,
// 12414-12422; match ramlethal-ex-moves-2, tick 2777).
func raiseDefenceOfTheHit(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, slot int, r *evaluator.PauseRequest) {
	if !r.Set {
		return
	}
	for other := range runtimes {
		if !state.IsPresent(other) || !isOfAnotherTeam(runtimes, slot, other) {
			continue
		}
		raiseDefence(&runtimes[other].Context, r.P2DefMul)
		for h := range runtimes[other].Helpers {
			raiseDefence(&runtimes[other].Helpers[h].Context, r.P2DefMul)
		}
	}
}

func raiseDefence(ctx *evaluator.Context, mul float64) {
	if ctx.MoveType != 'H' {
		return
	}
	if ctx.SuperDefenceMul == 0 {
		ctx.SuperDefenceMul = 1
	}
	ctx.SuperDefenceMul *= mul
}
