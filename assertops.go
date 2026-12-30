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

// awaitTurn starts the tick of a fighter: nothing given, its turn to come.
func (rt *FighterRuntime) awaitTurn() {
	rt.given, rt.turnTaken = givenFlags{}, false
}

// giveFlag sets or clears a flag of the fighter from the turn of another. The controller refused a name that is no flag.
// shortcut: what reads a flag of another in the tick it is given, before its turn, does not see it yet: noscore for
// ScoreAdd and TargetScoreAdd, noredlifedamage for TargetRedLifeAdd. v1.0.0 sets it at once (bytecode.go:5049).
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
