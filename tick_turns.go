package engine

import (
	"fmt"
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// turns is the fourth step of a tick: the players and their helpers act one after the other.
func (r *tickRun) turns() error {
	runtimes := r.runtimes
	// The runtimes handed in stay as they were: the projectiles and explods change
	// in fresh slices (nil stays nil, so a tick without any allocates nothing).
	for _, i := range r.live {
		runtimes[i].Projectiles = slices.Clone(runtimes[i].Projectiles)
		runtimes[i].Explods = slices.Clone(runtimes[i].Explods)
	}
	// Players and helpers act in one run order, as Ikemen GO's charList does
	// (updateRunOrder, char.go:14012-14063, 14076-14090): the runfirst ones, the
	// attacking players and helpers, the idle players, the other players, the idle
	// helpers, the other helpers, the runlast ones, each group by creation; a
	// helper made in the tick acts after all of them, in the order it was made.
	for n, a := range r.actors {
		runtimeOf(runtimes, evaluator.TargetRef{Slot: a.slot, Serial: a.serial}).Context.RunOrder = n + 1
	}
	for n := 0; n < len(r.actors); n++ {
		a := r.actors[n]
		rt := &runtimes[a.slot]
		if rt.hooks == nil {
			rt.hooks = &turnHooks{}
		}
		rt.hooks.actors = len(r.actors)
		var err error
		if a.serial == 0 {
			err = r.playerTurn(a.slot)
		} else {
			err = r.helperTurn(a)
		}
		if err != nil {
			return err
		}
		r.joinMade(a, rt)
	}
	return nil
}

// playerTurn is the turn of the player of slot i.
func (r *tickRun) playerTurn(i int) error {
	state, programs, runtimes := r.state, r.programs, r.runtimes
	helpersEvents := runtimes[i].Context.Events
	r.p2[i] = p2Slot(state, runtimes, i)
	runtimes[i].Context.P2Slot = r.p2[i]
	givesP2(state, runtimes, i, r.p2[i], &runtimes[i].Context)
	runtimes[i].Context.Players = playersSeenBy(state, r.p2[i])
	pullPower(state, &runtimes[i], &r.given[i])
	prepareCornerPush(&runtimes[i].Context, runtimes, r.live, i, 0, state.SuperTime > 0, r.screen)
	runtimes[i].heldByPause = pausedFor(state, runtimes[i].SuperMoveTime, runtimes[i].PauseMoveTime)
	runtimes[i].Context.NoRedLife = r.cfg.NoRedLife
	runtimes[i].hooks.forTurn(state, runtimes, programs, i, &runtimes[i].Context)
	runtimes[i].Context.Score, runtimes[i].Context.ScoreBefore = state.Score, state.ScoreBefore
	runtimes[i].Context.BGPalFX, runtimes[i].Context.SpecialFlags = state.BGPalFX, state.SpecialFlags
	out, err := r.tickOrFreeze(fighterPrograms{own: programs[i], opp: programs[opponentProgramSlot(&runtimes[i].Context, r.p2[i], runtimes[i].lastP2)], all: programs}, &runtimes[i], r.keys[i])
	if err != nil {
		return fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(i), err)
	}
	// Every fighter draws Random from one sequence, P1 first, as Ikemen
	// GO's single seed is advanced in player order; the seed rides in
	// match state.
	state.RandSeed = runtimes[i].Context.RandSeed
	state.Score = runtimes[i].Context.Score
	state.BGPalFX, state.SpecialFlags = runtimes[i].Context.BGPalFX, runtimes[i].Context.SpecialFlags
	r.shareRoundTimer(runtimes[i].Context.RoundTimer)
	r.outs[i] = out
	if len(helpersEvents) > 0 {
		runtimes[i].Context.Events = append(helpersEvents, runtimes[i].Context.Events...)
	}
	runtimes[i].hooks.endTurn(&runtimes[i].Context)
	settlePower(state, runtimes, &r.given, r.live)
	// What the controllers did to position, velocity, facing, health and
	// power is the fighter's new state: hit detection below and the
	// next fighter's tick see it, as in Ikemen GO where a controller's
	// effect is immediate. BindToTarget moves the fighter itself.
	// The camera follows the fighter from where its movement ended, which
	// the explods bound to it read as well (char.go:13004-13016, 2181-2186).
	forgetHitsReceived(&runtimes[i])
	settleInterPos(&runtimes[i], r.outs[i])
	// The fighter is clamped to the screen and the stage when its own actions end, with
	// the edges of the tick before (the end of actionRun, v1.0.0, char.go:12170):
	// the fighters that act after it, the helpers bound to it and its
	// explods read its position clamped. It is
	// clamped again once the camera has moved (system.go:2918).
	holdInside(&runtimes[i], r.cfg.limits(), r.cfg.Screen)
	updateBinding(runtimes, &runtimes[i], i, 0)
	// The projectiles of the turn join the live ones in the order they are thrown, before
	// those of the helpers that act later: that order is the one they hit in
	// (spawnProjectile, v1.0.0, char.go:7555-7571; match ramlethal-ex-moves-4, tick 1283).
	// They all move before the collisions (charUpdate, system.go:2715-2718).
	spawnProjectiles(&runtimes[i].Context, &runtimes[i], runtimes)
	return nil
}

// shareRoundTimer is the round's time as a turn left it (a RoundTimeAdd or RoundTimeSet), which the fighters and the
// helpers read from then on: the clock is the match's, not the fighter's (sys.curRoundTime, v1.0.0).
func (r *tickRun) shareRoundTimer(ticks int) {
	if ticks == r.state.RoundTimer {
		return
	}
	r.state.RoundTimer = ticks
	for _, i := range r.live {
		r.runtimes[i].Context.RoundTimer = ticks
		for h := range r.runtimes[i].Helpers {
			r.runtimes[i].Helpers[h].Context.RoundTimer = ticks
		}
	}
}

// helperTurn is the turn of the helper a.
func (r *tickRun) helperTurn(a actor) error {
	state, runtimes := r.state, r.runtimes
	// A helper reads the power of its player's team as it stands.
	pullPower(state, &runtimes[a.slot], &r.given[a.slot])
	if err := r.tickHelper(a.slot, a.serial); err != nil {
		return fmt.Errorf("engine: Tick: side %v: %w", match.SideOfSlot(a.slot), err)
	}
	// What the helper did to its player's power joins the pool before anyone
	// pulls it again.
	settlePower(state, runtimes, &r.given, r.live)
	return nil
}

// joinMade adds what the turn of a made to the player's helpers: they act after the others.
func (r *tickRun) joinMade(a actor, rt *FighterRuntime) {
	state, runtimes := r.state, r.runtimes
	// What the turn made joins the player's helpers, and acts after the others.
	state.HelpersMade = max(state.HelpersMade, rt.hooks.born)
	before := len(rt.Helpers)
	firstMade := len(r.actors)
	r.helpers[a.slot].warnings = append(r.helpers[a.slot].warnings, rt.hooks.take(rt)...)
	for _, h := range rt.Helpers[before:] {
		r.actors = append(r.actors, actor{slot: a.slot, serial: h.Serial})
	}
	if len(rt.hooks.others) > 0 {
		r.actors = rt.hooks.takeOthers(runtimes, r.actors, &r.helpers[a.slot].warnings)
		sortByCreation(r.actors[firstMade:], runtimes)
	}
}
