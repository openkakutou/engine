package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// givenFlags are the flags others set and cleared on a fighter whose turn is still to come. Its flags start over before
// anyone acts in v1.0.0 (actionPrepare, char.go:11848-11860), and what it does by itself, walking or turning, is decided
// there with those of the tick before: what is given counts from its own turn on.
type givenFlags struct {
	set, cleared evaluator.AssertFlags
}

// on is flags with what was given.
func (g givenFlags) on(flags evaluator.AssertFlags) evaluator.AssertFlags {
	for i := range flags {
		flags[i] = flags[i]&^g.cleared[i] | g.set[i]
	}
	return flags
}

// awaitTurn starts the tick of a fighter: nothing given, its turn to come. It keeps the flags of the tick before under a
// pause, and those a WinMUGEN character's hit pause keeps, and has no other until its turn; nor is it drawn turned,
// moved or seen through, but in those cases (v1.0.0, char.go:11848-11861).
func (rt *FighterRuntime) awaitTurn(state *match.TeamState) {
	rt.given, rt.turnTaken, rt.flagsKept = givenFlags{}, false, evaluator.AssertFlags{}
	switch {
	case pausedFor(state, rt.SuperMoveTime, rt.PauseMoveTime):
		rt.flagsKept = rt.Context.Asserted
	case rt.HitPause > 0 && rt.Context.RunsWinMugenStates():
		rt.flagsKept = rt.Context.Asserted.KeptInHitPause()
	default:
		rt.Context.DrawPlainly()
	}
}

// shownFlags are the fighter's flags as the others read them, its turn taken or still to come.
func (rt *FighterRuntime) shownFlags() evaluator.AssertFlags {
	if rt.turnTaken {
		return rt.Context.Asserted
	}
	return rt.given.on(rt.flagsKept)
}

// showBeforeTurn puts on what the others see of a fighter what is ready before its turn: its flags and the change of
// state of its basic action.
func (rt *FighterRuntime) showBeforeTurn(seen *evaluator.Opponent) {
	seen.Asserted = rt.shownFlags()
	rt.prepared.showOn(seen)
}

// lastingFlags are the flags of the match that a pause keeps from a tick to the next.
var lastingFlags = evaluator.AssertFlagSet("nokoslow", "timerfreeze")

// specialFlagsKept is what a tick starts with of the flags of the match (v1.0.0, system.go:2857-2864).
func specialFlagsKept(state *match.TeamState) [2]uint64 {
	if pauseOf(state) == noPause {
		return [2]uint64{}
	}
	return [2]uint64{state.SpecialFlags[0] & lastingFlags[0], state.SpecialFlags[1] & lastingFlags[1]}
}

// giveFlag sets or clears a flag of the fighter from the turn of another. The controller refused a name that is no flag.
func (rt *FighterRuntime) giveFlag(name string, on bool) {
	if rt.turnTaken {
		_ = rt.Context.Asserted.Set(name, on)
		return
	}
	_ = rt.given.set.Set(name, on)
	_ = rt.given.cleared.Set(name, !on)
}

// applyAssertOps does what the AssertSpecial controllers of the player or helper did to others in its turn (v1.0.0,
// bytecode.go:5035-5085).
func applyAssertOps(runtimes *[match.MaxPlayers]FighterRuntime, by evaluator.TargetRef) {
	runner := namedRuntime(runtimes, by)
	if runner == nil || len(runner.Context.AssertOps) == 0 {
		return
	}
	for _, op := range runner.Context.AssertOps {
		if op.Everyone {
			clearForOthers(runtimes, runner, op.Flag)
			continue
		}
		if named := namedRuntime(runtimes, op.To); named != nil {
			named.giveFlag(op.Flag, op.On)
		}
	}
	runner.Context.AssertOps = nil
}

// namedRuntime is the player or the helper ref names, nil for a helper that is no more.
func namedRuntime(runtimes *[match.MaxPlayers]FighterRuntime, ref evaluator.TargetRef) *FighterRuntime {
	if ref.Serial == 0 {
		return &runtimes[ref.Slot]
	}
	h := findHelper(runtimes[ref.Slot].Helpers, ref.Serial)
	if h == nil {
		return nil
	}
	return &h.FighterRuntime
}

// clearForOthers takes a flag of the match away from whoever asserted it but runner, whose own controllers set and
// cleared it in their order.
func clearForOthers(runtimes *[match.MaxPlayers]FighterRuntime, runner *FighterRuntime, name string) {
	for i := range runtimes {
		runtimes[i].dropFlag(name, runner)
		for h := range runtimes[i].Helpers {
			runtimes[i].Helpers[h].dropFlag(name, runner)
		}
	}
}

func (rt *FighterRuntime) dropFlag(name string, runner *FighterRuntime) {
	if rt != runner {
		_ = rt.Context.Asserted.Set(name, false)
	}
}
