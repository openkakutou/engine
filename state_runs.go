package engine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// maxStateLoop is Ikemen GO's MaxLoop (bytecode.go:15): the most states one
// tick enters and runs after a ChangeState; the ChangeState of the last one
// is refused (stateChange1, char.go:6803-6807).
const maxStateLoop = 2500

// stateRuns collects what the states run in one tick produce, across the
// ChangeStates that run a new state at once.
type stateRuns struct {
	warnings     []string
	unsupported  []string
	skippedCalls []string
	hasHitDef    bool
	hitDef       cns.Controller
	hitSide      match.Side
}

// add records the output of one state run. The HitDef that just applied
// becomes the one HitDefAttr reads; a state change in the same run, entered
// next, clears it unless the new state has hitdefpersist (enterState).
func (r *stateRuns) add(step *stepEffects, ctx *evaluator.Context) {
	r.warnings = append(r.warnings, step.Warnings...)
	r.unsupported = appendMissing(r.unsupported, step.Unsupported)
	r.skippedCalls = appendMissing(r.skippedCalls, step.SkippedCalls)
	// A Projectile's HitDef numbers are evaluated as the controller runs, with
	// the draws of Random in the fighter's sequence, like the HitDef's below
	// (bytecode.go:8631-8650). A spawn resolved by an earlier run is all
	// literals, which resolving again leaves as they are.
	if !step.HasHitDef {
		return
	}
	// Its numbers were evaluated where its controller ran (item 065, hitDef.Run);
	// the last HitDef run in the tick wins.
	r.hasHitDef, r.hitDef = true, step.HitDef
	r.hitSide = hitDefSide(r.hitDef, ctx)
	// A state change in the same run enters the new state next: without hitdefpersist
	// that clears it (enterState), with it the HitDef goes on (bytecode.go:5460-5468).
	// A ReversalDef that ran after it has taken its place.
	if attr, err := evaluator.ParseAttr(step.HitDef.Parameters["attr"], true); err == nil && ctx.ReversalAttr == 0 {
		ctx.HitDefAttr = attr
	}
}

// followChanges enters the state a ChangeState just named and runs it, again
// for every ChangeState that run makes, up to maxStateLoop runs (Ikemen GO
// changeStateEx, char.go:6966-6994). During a hit pause the entry waits
// (char.go:6943): the state is only left pending, but its ignorehitpause
// controllers still run.
func (r *stateRuns) followChanges(progs fighterPrograms, ctx *evaluator.Context, frozen bool) error {
	for loops := 1; ctx.StateChanged; loops++ {
		ctx.StateChanged = false
		if frozen {
			ctx.StateEntryPending = true
		} else {
			ctx.StateEntryPending = false
			entered, _ := progs.states(ctx).stateHeader(ctx.StateNo)
			if _, err := enterState(ctx, entered); err != nil {
				return err
			}
		}
		stateNo, prevStateNo, time := ctx.StateNo, ctx.PrevStateNo, ctx.Time
		persistent, places, spent, carried := ctx.Persistent, ctx.PersistentPlaces, ctx.Spent, ctx.CountersCarried
		effects, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
		if err != nil {
			return err
		}
		r.add(&effects, ctx)
		if loops == maxStateLoop && ctx.StateChanged {
			ctx.StateNo, ctx.PrevStateNo, ctx.Time = stateNo, prevStateNo, time
			ctx.Persistent, ctx.PersistentPlaces, ctx.Spent, ctx.CountersCarried = persistent, places, spent, carried
			ctx.StateChanged = false
		}
	}
	return nil
}

// warnProjectilesRefused reports the throws the limit refused this tick, once
// the last state of the tick has run. Ikemen GO says so for every throw
// (char.go:7854-7856); one line a tick with their number is all a state
// throwing hundreds of times a tick can afford.
func warnProjectilesRefused(ctx *evaluator.Context, runs *stateRuns) []string {
	if ctx.ProjectilesSkipped > 0 {
		runs.warnings = append(runs.warnings, fmt.Sprintf("Reached limit of %d projectiles. New projectile creation skipped (%d times this tick)", evaluator.ProjectileMax, ctx.ProjectilesSkipped))
		ctx.ProjectilesSkipped = 0
	}
	return runs.warnings
}

// land is Ikemen GO's hard-coded landing (char.go:12584-12590): a fighter in
// physics A falling (velocity down) at or below the ground, outside state
// 105, changes to state 52, entered and run at once like any ChangeState
// (changeStateEx, char.go:6987-6994): common1's state 52 puts it on the
// ground itself (common1.cns:273-281).
// A character without state 52 enters it empty, warned, as Ikemen GO does.
func land(ctx *evaluator.Context, prog FighterProgram, runs *stateRuns) error {
	if ctx.Physics != 'A' || ctx.Velocity.Y >= 0 || ctx.Position.Y > 0 || ctx.StateNo == 105 {
		return nil
	}
	warnIfMissing(ctx, prog, 52)
	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = 52
	ctx.ResetCounters()
	ctx.StateChanged = true
	return runs.followChanges(fighterPrograms{prog, prog}, ctx, false)
}

// warnIfMissing warns, as Ikemen GO's changeStateEx does (char.go:6880-
// 6887), when the fighter changes to a state its character lacks: it then
// runs that state empty.
func warnIfMissing(ctx *evaluator.Context, prog FighterProgram, number int) {
	if !prog.hasState(number) {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("changed to invalid state %d (from state %d)", number, ctx.StateNo))
	}
}
