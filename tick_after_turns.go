package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// afterTurns is the fifth step of a tick: once everyone has acted, the helpers that are gone, the explods and
// texts, the frames shown, the push and the camera of the slow motion.
func (r *tickRun) afterTurns() {
	r.dropDestroyed()
	r.finishKnockOuts()
	r.updateFlags()
	r.raiseDefences()
	r.stepExplods()
	r.collectFrames()
	r.pushAndFollow()
}

// dropDestroyed takes the helpers that were destroyed in the turns off the field.
func (r *tickRun) dropDestroyed() {
	runtimes, live := r.runtimes, r.live
	letFallFromDestroyed(runtimes, live)
	untieDestroyedHelpers(runtimes, live)
	makers := pauseMakers(runtimes, live)
	for _, i := range live {
		r.departedPausing = dropDestroyedHelpers(&runtimes[i], i, r.departedPausing, makers)
	}
}

// finishKnockOuts knocks out the fighters that have no life left.
func (r *tickRun) finishKnockOuts() {
	finishActions(r.state, r.runtimes, r.live, r.cfg, r.hitSounds)
}

// updateFlags binds the helpers, moves the fighters a hit snapped, frees the targets and updates the flags of the tick.
func (r *tickRun) updateFlags() {
	runtimes, live := r.runtimes, r.live
	bindHelpers(runtimes, r.actors)
	settleSnaps(runtimes, live)
	exitTargets(runtimes, live)
	updateActionFlags(runtimes, live, r.actors)
}

// raiseDefences gives the defence a pause raises to the fighters it was made by.
func (r *tickRun) raiseDefences() {
	for _, a := range r.actors {
		if rt := pausingRuntime(r.runtimes, a, r.departedPausing); rt != nil {
			raiseDefenceOfTheHit(r.state, r.runtimes, a.slot, &rt.Context.SuperPause)
		}
	}
}

// stepExplods updates the explods and the texts, and the palette effect of the background.
func (r *tickRun) stepExplods() {
	runtimes, cfg, screen := r.runtimes, &r.cfg, r.screen
	// Then the explods: the live ones update, the new ones appear.
	for _, i := range r.live {
		tickExplods(&runtimes[i], runtimes, r.programs[i], cfg.Camera.OrDefault(screen[0], screen[1]), r.pause, cfg.shownBeforeLast())
		stepTexts(&runtimes[i])
	}

	// The background's palette effect steps once everyone has acted, in a pause too (v1.0.0, system.go:2871).
	r.state.BGPalFX.Step()
}

// collectFrames keeps the animation frame each player and helper ends its turn with, which the hits read.
func (r *tickRun) collectFrames() {
	programs, runtimes := r.programs, r.runtimes
	for _, i := range r.live {
		r.frames[i] = r.outs[i].Frame
		if ctx := &runtimes[i].Context; ctx.FrameChanged {
			r.frames[i] = currentFrame(findAnimation(fighterPrograms{own: programs[i], opp: programs[opponentProgramSlot(ctx, r.p2[i], runtimes[i].lastP2)]}.anims(ctx), ctx.Anim), ctx.AnimElapsed)
			ctx.FrameChanged = false
		}
		// A helper that has acted and was given another animation by a fighter that acted after it shows the new boxes too.
		for h := range runtimes[i].Helpers {
			helper := &runtimes[i].Helpers[h]
			if helper.Context.FrameChanged {
				anims := fighterPrograms{own: programs[i], opp: programs[opponentProgramSlot(&helper.Context, helper.Context.P2Slot, runtimes[i].lastP2)]}.anims(&helper.Context)
				helper.Frame = currentFrame(findAnimation(anims, helper.Context.Anim), helper.Context.AnimElapsed)
				helper.Context.FrameChanged = false
			}
		}
	}
}

// pushAndFollow follows the camera for the frames of a slow motion, then pushes the fighters apart.
func (r *tickRun) pushAndFollow() {
	runtimes, live, cfg := r.runtimes, r.live, &r.cfg
	r.followedScreen = cfg.Screen
	// Ikemen GO pushes the fighters apart before hit detection, in
	// collisionDetection (v1.0.0, char.go:14193-14205); every pair twice, the
	// teammates too unless both push enemies only (hitPhase.push). See
	// decisions 031 and 063.
	tickWork.phase = hitPhase{state: r.state, programs: r.programs, runtimes: runtimes, frames: r.frames, clock: comboClock{tick: cfg.Tick, window: cfg.ComboWindow}, sounds: r.hitSounds, hitLists: &phaseLists}
	tickWork.phase.gather(r.actors)
	// Every frame ends by moving the camera and holding the fighters on the screen, and the hits
	// are those of the last one (v1.0.0, system.go:2888-2921): in the slow motion of a KO, one that
	// a throw holds past the edge is back on the screen by then (match goku-moves-ko, tick 481).
	for frame := 0; frame < cfg.Frames-1; frame++ {
		if cfg.FollowCamera != nil {
			showMovement(runtimes, live, cfg.shown(frame))
			r.followedScreen = cfg.FollowCamera(cameraTargets(runtimes, live))
			showMovement(runtimes, live, 1)
		}
		holdAllInside(runtimes, live, cfg.limits(), r.followedScreen)
	}
	tickWork.phase.push(cfg.limits(), r.followedScreen)
	rebindIfPushed(runtimes, r.actors)
}

// updateActionFlags is what a fighter's update leaves for the next tick's
// actions to read, in run order (charUpdate, system.go:2935; update,
// char.go:12875-12985): a fighter in a get-hit move type that was not guarded
// gives the opposing side the round's first attack, unless a side already has it
// from an earlier tick (char.go:12938-12946, system.go:2721-2723); the
// HitOverride that caught a hit is forgotten (hoverIdx = -1, char.go:12985); and the
// combo count of a side is the hits the opposing side has taken in a row (the
// lifebar's count, fightscreen.go:6188-6190). The helpers of a side count as its players do.
func updateActionFlags(runtimes *[match.MaxPlayers]FighterRuntime, live []int, actors []actor) {
	var given [2]uint8
	if len(live) > 0 {
		given = runtimes[live[0]].Context.FirstAttackBy
	}
	firstAttackTaken := given[0] != 0 || given[1] != 0
	for _, a := range actors {
		rt := runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if rt == nil {
			continue
		}
		defender := &rt.Context
		defender.SpendHitDef()
		defender.HitOverridden, defender.HoverSlot = false, 0
		if !rt.heldByPause {
			defender.HitLastTick, defender.MoveHit.Frame = false, false // v1.0.0, char.go:12199-12206
		}
		if defender.MoveType != 'H' {
			continue
		}
		if firstAttackTaken || defender.GetHit.Guarded {
			continue
		}
		// Nobody is credited for a fighter no hit has met, and the side stays free (ghv.playerno is -2 until a hit, char.go:1135,
		// 12369); the side given is the opposite of the teamside of the fighter hit, which is 0 or 1 (12368-12371).
		if !defender.GetHit.HasStriker || defender.Side < 0 {
			continue
		}
		striker := defender.GetHit.StrikerSlot
		if striker < 0 || striker >= match.MaxPlayers {
			continue
		}
		side := 1 - defender.Side
		if given[side] == 0 {
			given[side] = uint8(striker + 1)
		}
	}
	for _, i := range live {
		ctx := &runtimes[i].Context
		ctx.FirstAttackBy = given
		ctx.FirstAttack = ctx.Side >= 0 && given[ctx.Side] == uint8(i+1)
	}
	// A teamside whose opponents have received no hit that counts has no combo (the lifebar resets it, v1.0.0,
	// fightscreen.go:2505-2508): the opponents are those of the other teamside, a neutral fighter's hits count for none.
	var hit [2]bool
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		// Only the fighters alive, or dead but not yet in state 5150, count (5466-5480).
		ctx := &rt.Context
		if ctx.ReceivedHits > 0 && ctx.Side >= 0 && (!ctx.KnockedOut || !ctx.OverKO) {
			hit[ctx.Side] = true
		}
	})
	for _, i := range live {
		if side := runtimes[i].Context.Side; side < 0 || !hit[1-side] {
			runtimes[i].Context.ComboCount = 0
		}
	}
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		ctx := &rt.Context
		ctx.BeforeHits = evaluator.BeforeHits{ComboCount: ctx.Player().ComboCount, ReceivedHits: ctx.ReceivedHits, InHitState: ctx.MoveType == 'H'}
	})
}
