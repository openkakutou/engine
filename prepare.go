package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// prepareActions is what v1.0.0 does to every char before any of them acts (actionPrepare, char.go:11717-11870, 13385-13387),
// done for real on each runtime: the walk, jump, crouch or guard its keys give it, and its flags and the way it is drawn
// starting over. v1.0.0 goes in run order; here the players come first, each followed by its helpers, which makes no
// difference: a char is prepared from its own state, flags and keys alone, and draws no random number. A helper made in the
// tick is prepared when it is made (spawnHelper), and one destroyed does not act: it is not prepared.
func prepareActions(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		rt.prepare(state, &programs[i])
		for h := range rt.Helpers {
			if rt.Helpers[h].Context.Destroyed {
				continue
			}
			rt.Helpers[h].prepare(state, &programs[i])
		}
	}
}

// prepare is the preparation of one char. One a pause holds keeps its flags and is not moved by its keys; the flags of one
// in the hit pause of a WinMUGEN character are those that do not pass, and it is not drawn plainly again (char.go:11848-11861).
// The version is that of the char itself, whatever states it runs (stWgi at minus 3, char.go:3679-3685).
// The basic actions read the flags of the tick before: the walk reads those of two ticks before for standing guard.
func (rt *FighterRuntime) prepare(state *match.TeamState, prog *FighterProgram) {
	if pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime) {
		return
	}
	ctx := &rt.Context
	rt.startOver()
	flags := ctx.Asserted
	if hasBasicActions(ctx) {
		basicActions(ctx, *prog, rt.basicKeys, rt.Input.UpPressed(), flags)
	}
	if ctx.StateType != 'A' {
		ctx.AirJumpCount = 0 // char.go:11784-11786
	}
	ctx.PrevNoStandGuard = flags.Has("nostandguard")
	if rt.HitPause > 0 && ctx.IsWinMugenCharacter() {
		ctx.Asserted = flags.KeptInHitPause()
		return
	}
	ctx.Asserted = evaluator.AssertFlags{}
	ctx.DrawPlainly()
}

// startOver clears what the controllers of the tick before left on the char, before any char acts, so that one that
// acts on another leaves it for that tick (actionPrepare, char.go:11787-11800, 11869-11895). A hit pause keeps the
// special flags: the freeze of the position, the body, the push. The shadow and the reflection start over in it too.
func (rt *FighterRuntime) startOver() {
	ctx := &rt.Context
	ctx.PosMoved = [2]bool{}
	ctx.Shadow, ctx.Reflection = evaluator.ShadowModifiers{}, evaluator.ShadowModifiers{}
	if rt.HitPause > 0 {
		return
	}
	ctx.PosFreeze = false
	ctx.Body.Begin()
	counts := (!ctx.IsHelper || ctx.PlayerType) && (!ctx.KnockedOut || ctx.NumPartner() == 0)
	ctx.PlayerPush = counts && ctx.RoundState > 0 && ctx.RoundState < 4
	ctx.PushPriority = 0
	ctx.PushAffectTeam = 1
}

// prepare is the third step of a tick: what is done to every char before any of them acts, and the run order they act in.
func (r *tickRun) prepare() {
	state, programs, runtimes, live := r.state, r.programs, r.runtimes, r.live
	countDownUnhittable(runtimes, live)
	dropTargets(runtimes, live)
	// The run order is decided with the flags of the tick before, which the preparation clears.
	r.actors = runOrderOf(r.actorsBuf[:0], runtimes, live, &r.runPriorities, state.Joined)
	prepareActions(state, programs, runtimes, live)
	resetForAction(state, runtimes, live)
	state.SpecialFlags = specialFlagsKept(state)
	r.pause = pauseOf(state)
	r.paused = r.pause != noPause
	// The players act in run order: the ones asserting runfirst, then the
	// attacking ones, the idle ones, the others (updateRunOrder,
	// char.go:14012-14063), a tie going to the lower player number.
	var runOrderBuf [match.MaxPlayers]int
	runOrder := append(runOrderBuf[:0], live...)
	sortSlots(runOrder, &r.runPriorities, state.Joined)
	r.forgetEvents()
}

// forgetEvents empties what the fighters reported in the tick before.
func (r *tickRun) forgetEvents() {
	runtimes := r.runtimes
	// The events are reported for the tick they happen in. A helper may act before its player, whose turn keeps what it
	// reported.
	for _, i := range r.live {
		runtimes[i].Context.Events, runtimes[i].Context.SoundCuts = nil, evaluator.SoundCuts{}
		runtimes[i].Context.AskedSounds = nil
		for h := range runtimes[i].Helpers {
			runtimes[i].Helpers[h].Context.SoundCuts = evaluator.SoundCuts{}
		}
	}
}

// countDownUnhittable takes a tick off the unhittable and the undarkened times of every char before anyone acts,
// a pause or a hit pause holding it or not (actionPrepare, char.go:11912-11914).
func countDownUnhittable(runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	forEachChar(runtimes, live, func(_ evaluator.TargetRef, rt *FighterRuntime) {
		if rt.Context.UnhittableTime > 0 {
			rt.Context.UnhittableTime--
		}
		if rt.Context.UndarkenedTime > 0 {
			rt.Context.UndarkenedTime--
		}
	})
}

// standsOnScreen is false for a player knocked out who lies in 5150 and has a partner: the screen
// does not hold it nor the camera follow it (actionPrepare, v1.0.0, char.go:11790-11793).
func standsOnScreen(ctx *evaluator.Context) bool {
	return !ctx.KnockedOut || ctx.StateNo != koState || ctx.NumPartner() == 0
}

// resetForAction clears the flag of a hit taken of every player and helper not held
// by a pause or its hit pause, and holds the players on the screen again, the camera following
// them, before any of them acts (actionPrepare, v1.0.0, char.go:11787-11793, 13385-13387): the
// corner push of the first to act reads it of the others. Their HitBy and HitOverride slots count down
// there too, and one another gives in the tick keeps its whole time (char.go:11800-11821). A helper is held on no screen, unless it
// is of the player type (standsOnScreen).
func resetForAction(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		rt := &runtimes[i]
		for h := range rt.Helpers {
			helper := &rt.Helpers[h].FighterRuntime
			if helper.HitPause <= 0 && !pausedFor(state, helper.SuperMoveTime, helper.PauseMoveTime) {
				helper.gotHitTick = false
				countDownHitOverride(&helper.Context)
				countDownHitBy(&helper.Context)
				onScreen := helper.Context.PlayerType && standsOnScreen(&helper.Context)
				helper.Context.ScreenBound, helper.Context.MoveCamera = onScreen, [2]bool{onScreen, onScreen}
				helper.Context.StageBound = true
			}
		}
		if rt.HitPause > 0 || pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime) {
			continue
		}
		rt.gotHitTick = false
		ctx := &rt.Context
		countDownHitOverride(ctx)
		countDownHitBy(ctx)
		onScreen := standsOnScreen(ctx)
		ctx.ScreenBound, ctx.MoveCamera = onScreen, [2]bool{onScreen, onScreen}
		ctx.StageBound = true
	}
}
