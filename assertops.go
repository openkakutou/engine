package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// lastingFlags are the flags of the match that a pause keeps from a tick to the next.
var lastingFlags = evaluator.AssertFlagSet("nokoslow", "timerfreeze")

// specialFlagsKept is what a tick starts with of the flags of the match (v1.0.0, system.go:2857-2864).
func specialFlagsKept(state *match.TeamState) [2]uint64 {
	if pauseOf(state) == noPause {
		return [2]uint64{}
	}
	return [2]uint64{state.SpecialFlags[0] & lastingFlags[0], state.SpecialFlags[1] & lastingFlags[1]}
}

// giveFlag sets or clears a flag of the fighter from the turn of another, at once, whether the fighter has acted or not:
// its flags have started over before anyone acted (prepareActions). The controller refused a name that is no flag.
func (rt *FighterRuntime) giveFlag(name string, on bool) {
	_ = rt.Context.Asserted.Set(name, on)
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
