package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

// runRedirectedOps does, once the turn of the player or helper by is over, what it asked of others: it becomes one of
// those that hold the targets it added (TargetAdd), then each fighter a redirectid named runs the controller itself.
func runRedirectedOps(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, by evaluator.TargetRef) error {
	runner := runtimeOf(runtimes, by)
	if runner == nil {
		return nil
	}
	noteAddedTargets(runtimes, by, &runner.Context)
	ops := runner.Context.RedirectedOps
	runner.Context.RedirectedOps = nil
	for _, op := range ops {
		if err := runFor(state, programs, runtimes, op); err != nil {
			return err
		}
	}
	return nil
}

// noteAddedTargets tells the targets holder added in its turn that it holds them (ghv.addId, v1.0.0, char.go:9905-9906).
func noteAddedTargets(runtimes *[match.MaxPlayers]FighterRuntime, holder evaluator.TargetRef, ctx *evaluator.Context) {
	for _, ref := range ctx.AddedTargets {
		if target := runtimeOf(runtimes, ref); target != nil {
			noteTargetedBy(&target.Context, holder, airJuggle(ctx))
		}
	}
	ctx.AddedTargets = nil
}

// runFor has the fighter op names run its controller, on its own targets as they stand.
func runFor(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, op evaluator.RedirectedOp) error {
	named := runtimeOf(runtimes, op.To)
	if named == nil {
		return nil
	}
	isPlayer := op.To.Serial == 0
	if isPlayer {
		named.Context.FighterState = state.Fighters[op.To.Slot]
	}
	hooks := &turnHooks{}
	hooks.forTurn(&runtimes[op.To.Slot], op.To.Slot, programs[op.To.Slot], op.To.Serial, state.HelpersMade, &named.Context)
	named.Context.Score, named.Context.ScoreBefore = state.Score, state.ScoreBefore
	named.Context.SpecialFlags = state.SpecialFlags
	hooks.lendTargets(named, state, runtimes)
	lifeBefore := named.Context.Health
	_, err := statemachine.ApplyController(op.Controller, &named.Context, programs[op.To.Slot].hasState)
	hooks.endTurn(&named.Context)
	hooks.takeTargetsBack(state, runtimes)
	if err != nil {
		return err
	}
	state.Score, state.SpecialFlags = named.Context.Score, named.Context.SpecialFlags
	holdLifeOfTheAlive(&named.Context, lifeBefore)
	noteAddedTargets(runtimes, op.To, &named.Context)
	if isPlayer {
		state.Fighters[op.To.Slot] = named.Context.FighterState
	}
	refreshSnapshot(state, runtimes, op.To.Slot)
	return nil
}
