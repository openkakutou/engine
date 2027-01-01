package engine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// maxStateLoop is Ikemen GO's MaxLoop (bytecode.go:15): the most states one
// tick enters and runs after a ChangeState; the ChangeState of the last one
// is refused (stateChange1, char.go:6561-6567).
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

// The change of state, as v1.0.0 makes it (changeStateEx, char.go:6727-6756, with stateChange1 6561-6702 and
// stateChange2 6704-6725; the run of the states, actionRun, 11927-11996; StateBytecode.init and run, bytecode.go:15527-15571).
//
//   - stateChange1 only changes the number and makes the new counters; the entry (stateChange2: the header, the
//     explods and sounds of the old state) waits for a fighter that is not in a hit pause.
//   - Only the outermost run (minus 0, the state of the turn, and nest 0) enters the new state and runs it at once, in a
//     loop that goes on while the run it makes stops with a change (the run returns what its controllers returned, bytecode.go:5215-5217, 15558-15571: no continue). A run
//     that the loop makes (nest > 0) and a run of a negative state (minus < 0) only change the number: the change waits.
//   - A change left waiting is entered at the start of the next action (11954), or, after the state +1, in the same
//     turn, where the state is run as an outermost run again (11991-11996).
//
// runOutermost is that run, followChanges the loop, enterLeftPending the entry after the state +1.

// enterChanged enters the state the fighter changed to, or leaves its entry waiting in a hit pause (stateChange2).
func enterChanged(progs fighterPrograms, ctx *evaluator.Context, frozen bool) error {
	ctx.StateChanged = false
	if frozen {
		ctx.StateEntryPending = true
		return nil
	}
	ctx.StateEntryPending = false
	entered, _ := progs.states(ctx).stateHeader(ctx.StateNo)
	_, err := enterState(ctx, entered)
	return err
}

// handOverHitDefs reports the HitDefs a run has run so far as its own, before a run made at once starts: each run reports
// its own, and the new state clears them as it is entered.
func (r *stateRuns) handOverHitDefs(ctx *evaluator.Context) {
	n := len(ctx.RanHitDefs)
	if n == 0 {
		return
	}
	r.add(&stepEffects{HasHitDef: true, HitDef: ctx.RanHitDefs[n-1]}, ctx)
	ctx.RanHitDefs = nil
}

// followChanges enters the state a ChangeState just named and runs it, again for every ChangeState that run makes without
// continue, up to maxStateLoop runs (changeStateEx, char.go:6746-6755). A run that ends without stopping leaves its
// change waiting, in a hit pause as out of it (the loop breaks, 6749-6751).
func (r *stateRuns) followChanges(progs fighterPrograms, ctx *evaluator.Context, frozen bool) error {
	for loops := 1; ctx.StateChanged; loops++ {
		if err := enterChanged(progs, ctx, frozen); err != nil {
			return err
		}
		stateNo, prevStateNo, time := ctx.StateNo, ctx.PrevStateNo, ctx.Time
		persistent, places, spent, carried := ctx.Persistent, ctx.PersistentPlaces, ctx.Spent, ctx.CountersCarried
		effects, err := progs.states(ctx).stepIn(ctx, ctx.StateNo, frozen)
		if err != nil {
			return err
		}
		r.add(&effects, ctx)
		if ctx.StateChanged && !effects.Stopped {
			if frozen {
				ctx.StateChanged, ctx.StateEntryPending = false, true
			}
			return nil
		}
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

// land is Ikemen GO's hard-coded landing (char.go:12030-12036): a fighter in
// physics A falling (velocity down) at or below the ground, outside state
// 105, changes to state 52, entered and run at once like any ChangeState
// (changeStateEx, char.go:6746-6755): common1's state 52 puts it on the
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
	return runs.followChanges(fighterPrograms{own: prog, opp: prog}, ctx, false)
}

// warnIfMissing warns, as Ikemen GO's changeStateEx does (char.go:6639-
// 6647), when the fighter changes to a state its character lacks: it then
// runs that state empty.
func warnIfMissing(ctx *evaluator.Context, prog FighterProgram, number int) {
	if !prog.hasState(number) {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("changed to invalid state %d (from state %d)", number, ctx.StateNo))
	}
}
