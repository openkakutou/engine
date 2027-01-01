package engine

import (
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
)

// end is the last step of a tick: the binds, the camera, the animations, the pauses and the clock,
// and the result of the tick.
func (r *tickRun) end() slotsTick {
	r.bindAndRecover()
	r.moveCamera()
	r.closeObjects()
	var result slotsTick
	r.collectSounds(&result)
	r.runPauses()
	r.countProjectiles()
	r.settleClock(&result)
	return result
}

// bindAndRecover moves what is bound, lets the fighters lying down rise, and spends the HitDefs that made contact.
func (r *tickRun) bindAndRecover() {
	state, runtimes := r.state, r.runtimes
	stepBinds(runtimes, r.live)
	stepHelperBinds(runtimes, r.live)
	for _, a := range r.actors {
		rt := runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial})
		if rt == nil {
			continue
		}
		// Char.tick spends the HitDef of a contact, and applies the mark of a projectile that touched a lying owner, after the
		// hits of the same frame (system.go:2879-2890; char.go:12537-12546), a pause or not.
		rt.Context.SpendHitDef()
		if rt.heldByPause {
			continue
		}
		keys := &rt.Input
		if a.serial != 0 && !rt.Context.KeyCtrl[0] {
			keys = &runtimes[a.slot].Input // its player's (Char.tick, char.go:12525-12534)
		}
		state.RandSeed = fastRecoverFromLyingDown(rt, keys, state.RandSeed)
	}
}

// moveCamera moves the camera and holds the fighters on the screen.
func (r *tickRun) moveCamera() {
	cfg, screen := &r.cfg, r.screen
	// The camera moves and holds the fighters on the screen once the hits are resolved
	// (cam.action and xScreenBound after globalCollision, v1.0.0, system.go:2889-2918): their boxes met
	// where the edges of the tick before had left them.
	clamp := r.followedScreen
	if cfg.FollowCamera != nil {
		clamp = cfg.FollowCamera(r.targets)
	}
	holdAllInside(r.runtimes, r.live, cfg.limits(), clamp)
	followBounds(r.runtimes, r.live, cfg.Camera.OrDefault(screen[0], screen[1]))
}

// closeObjects ends the tick of the explods, the projectiles and the animations.
func (r *tickRun) closeObjects() {
	runtimes := r.runtimes
	// The explods of a fighter that got hit in this tick's hit detection that were made to go
	// with removeongethit go: Explod.update reads CSF_gethit after the hits (system.go:2976,
	// char.go:2160-2166), a guard state excepted.
	for _, i := range r.live {
		if runtimes[i].gotHitTick {
			removeExplodsOnGetHit(&runtimes[i])
		}
	}
	for _, i := range r.live {
		tickProjectiles(&runtimes[i])
	}
	for _, i := range r.live {
		stepAnimations(&runtimes[i])
	}
}

// collectSounds reports the sounds and the warnings of each fighter.
func (r *tickRun) collectSounds(result *slotsTick) {
	runtimes := r.runtimes
	for _, i := range r.live {
		asked := soundsThatOutliveTheHits(&runtimes[i], runtimes[i].Context.AskedSounds)
		result.Sounds[i] = append(asked, r.hitSounds[i]...)
		result.Warnings[i] = append(r.outs[i].Warnings, r.helpers[i].warnings...)
	}
}

// runPauses counts the running pause down, then starts the pauses asked for this tick.
func (r *tickRun) runPauses() {
	state, runtimes, live := r.state, r.runtimes, r.live
	// The running pause counts down, then the pauses asked for this tick
	// start (in the next one).
	running := runningPauses{inPause: state.PauseTime > 0, inSuper: state.SuperTime > 0}
	switch {
	case state.SuperTime > 0:
		state.SuperTime--
	case state.PauseTime > 0:
		state.PauseTime--
	}
	settlePower(state, runtimes, &r.given, live)
	for _, a := range r.actors {
		rt := pausingRuntime(runtimes, a, r.departedPausing)
		if rt == nil {
			continue
		}
		startPause(state, runtimes, a, rt, r.departedPausing, &running)
		settlePower(state, runtimes, &r.given, live)
	}
}

// countProjectiles counts what the players have thrown, from the list as it ends the tick:
// a projectile removed in its own tick or taken off by a hit no longer counts
// (numProj reads the live list).
func (r *tickRun) countProjectiles() {
	for _, i := range r.live {
		ctx := &r.runtimes[i].Context
		ctx.ProjectileTotal = len(r.runtimes[i].Projectiles)
		ctx.ProjectileIDs = activeProjectileIDs(r.runtimes[i].Projectiles)
		ctx.NumProjectiles = len(ctx.ProjectileIDs)
	}
}

// settleClock tells whether the tick counts for the round, counts the round timer down and hands out the match state.
func (r *tickRun) settleClock(result *slotsTick) {
	state, cfg := r.state, &r.cfg
	paused := r.pause != noPause
	// Only the fight (RoundState 2) counts the time and decides the round.
	held := cfg.Round != nil && cfg.Round.DialogueHeld
	result.Fighting = (cfg.Round == nil || cfg.Round.State == 2) && !held
	counts := result.Fighting || (cfg.Round != nil && cfg.Round.CountsTime && !held)
	timeHeld := paused
	if cfg.Round != nil {
		timeHeld = cfg.Round.TimeHeld
	}
	result.FightTime = counts && !timeHeld
	result.Paused = paused
	// A RoundTimer of 0 at the start of a tick is an untimed round
	// (MUGEN/Ikemen's "unlimited time" convention): it neither counts down
	// nor ends on time. Otherwise the timer counts down one tick, and
	// reaching 0 is a timeout, which CheckTeamOutcome resolves.
	result.Untimed = state.RoundTimer <= 0 || !counts || paused
	// A round runner has counted the tick before it, as Ikemen GO does (stepTimer).
	if !result.Untimed && cfg.Round == nil {
		state.RoundTimer--
	}
	// The match state is handed out from the fighters: their power is settled last.
	for _, i := range r.live {
		state.Fighters[i] = r.runtimes[i].Context.FighterState
	}
	result.State = *state
}

// stepAnimations steps the animation of a fighter, and of its helpers, that
// acted in the tick. Ikemen GO does it in Char.tick (char.go:13050-13061), once
// every fighter has acted and the hits are resolved: a fighter that acts after
// another, or a helper, reads the other's animation as the other's controllers
// did.
func stepAnimations(rt *FighterRuntime) {
	if rt.animStep {
		rt.Context.DrawAnim() // chosen before the step (v1.0.0, anim.go:789)
		rt.Context.AnimElapsed++
		rt.animStep = false
	}
	for i := range rt.Helpers {
		stepAnimations(&rt.Helpers[i].FighterRuntime)
	}
}

// fastRecoverFromLyingDown shortens the lie-down of a fighter that presses a
// key (Char.tick, once the hits are resolved, char.go:13231-13242): one that can recover (its HitDef's down.recover),
// has time left lying, has fallen or lies down, and has not asserted
// nofastrecoverfromliedown, takes RandI(1, (time+1)/2) off the time, drawn
// from the match's seed. The key is a press of the tick (a counter at 1), any
// direction or button but the menu's.
func fastRecoverFromLyingDown(rt *FighterRuntime, keys *input.State, seed int32) int32 {
	ctx := &rt.Context
	hit := &ctx.GetHit
	if !hit.DownRecover || hit.DownRecoverTime <= 0 || ctx.Asserted.Has("nofastrecoverfromliedown") {
		return seed
	}
	if hit.FallCount <= 0 && ctx.StateType != 'L' {
		return seed
	}
	if !keys.AnyKeyPressed() {
		return seed
	}
	ctx.RandSeed = seed
	hit.DownRecoverTime -= int(evaluator.RandomRange(ctx, 1, int32((hit.DownRecoverTime+1)/2)))
	return ctx.RandSeed
}

// soundsThatOutliveTheHits are the sounds the player and its helpers asked for in their turn, less those that end when
// their char is hit, if it was hit since (v1.0.0, char.go:11035-11043).
func soundsThatOutliveTheHits(rt *FighterRuntime, sounds []evaluator.SoundEvent) []evaluator.SoundEvent {
	return slices.DeleteFunc(sounds, func(s evaluator.SoundEvent) bool {
		if !s.Mix.StopOnGetHit {
			return false
		}
		if s.From == 0 {
			return rt.Context.SoundCuts.GotHit
		}
		return slices.ContainsFunc(rt.Helpers, func(h Helper) bool { return h.Serial == s.From && h.Context.SoundCuts.GotHit })
	})
}
