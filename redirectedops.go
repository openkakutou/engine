package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// runRedirectedOps does, once the turn of the player or helper by is over, what it asked of others: each fighter a
// redirectid named runs the controller itself.
func runRedirectedOps(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, by evaluator.TargetRef) error {
	runner := runtimeOf(runtimes, by)
	if runner == nil {
		return nil
	}
	ops := runner.Context.RedirectedOps
	runner.Context.RedirectedOps = nil
	for _, op := range ops {
		if err := runFor(state, programs, runtimes, op); err != nil {
			return err
		}
	}
	return nil
}

// runFor has the fighter op names run its controller, on its own targets as they stand. The match's values, the seed
// among them, are lent to it for the controller: they are not its own.
func runFor(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, op evaluator.RedirectedOp) error {
	named := runtimeOf(runtimes, op.To)
	if named == nil {
		return nil
	}
	hooks := &turnHooks{}
	hooks.forTurn(runtimes, programs, op.To.Slot, op.To.Serial, state.HelpersMade, &named.Context)
	named.Context.Score, named.Context.ScoreBefore = state.Score, state.ScoreBefore
	named.Context.SpecialFlags = state.SpecialFlags
	named.Context.RandSeed = state.RandSeed
	_, err := statemachine.ApplyController(op.Controller, &named.Context, programs[op.To.Slot].hasState)
	hooks.endTurn(&named.Context)
	hooks.giveAddedHits(state, runtimes)
	if err != nil {
		return err
	}
	state.Score, state.SpecialFlags = named.Context.Score, named.Context.SpecialFlags
	state.RandSeed = named.Context.RandSeed
	return nil
}
