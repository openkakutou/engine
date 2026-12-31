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

// fighterToWrite is the Context to write of the fighter ref names: the one lent to the turn when it is its target (the
// turn gives it back as it leaves it, so it is marked changed), the helper the turn has made but its player does not
// hold yet, else the player or helper itself. nil for a helper that is gone.
func (m *turnHooks) fighterToWrite(ref evaluator.TargetRef) *evaluator.Context {
	if lent := m.lent(ref); lent != nil {
		lent.changed = true
		return &lent.ctx
	}
	if ref.Serial == 0 {
		return &m.players[ref.Slot].Context
	}
	if h := findHelper(m.players[ref.Slot].Helpers, ref.Serial); h != nil {
		return &h.Context
	}
	if !m.started || ref.Slot != m.slot {
		return nil
	}
	for i := range m.b.helpers {
		if m.b.helpers[i].Serial == ref.Serial {
			return &m.b.helpers[i].Context
		}
	}
	return nil
}

// writeVarOfOther is Context.WriteOther: the variable of the fighter to names is written where it stands. A fighter that is
// gone, as the parent helper of an orphan, takes none (v1.0.0, char.go:5188-5199, 8288-8298).
func writeVarOfOther(writer *evaluator.Context, to evaluator.TargetRef, op evaluator.VarOp) error {
	m := writer.Hooks.(*turnHooks)
	named := m.fighterToWrite(to)
	if named == nil {
		return nil
	}
	m.written = append(m.written, to)
	return named.ApplyVarOp(op)
}

// shareVarWrites gives the copies the others hold of the fighters hooks' turn wrote a variable in.
func shareVarWrites(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, hooks *turnHooks) {
	for _, ref := range hooks.written {
		named := runtimeOf(runtimes, ref)
		if named == nil {
			continue
		}
		helpers := runtimes[ref.Slot].Context.Helpers
		for i := range helpers {
			if ref.Serial != 0 && helpers[i].HelperSerial == ref.Serial {
				helpers[i].TakeVarsOf(&named.Context)
			}
		}
		refreshSnapshot(state, runtimes, ref.Slot)
	}
	hooks.written = hooks.written[:0]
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
	hooks := &turnHooks{}
	hooks.forTurn(runtimes, op.To.Slot, programs[op.To.Slot], op.To.Serial, state.HelpersMade, &named.Context)
	named.Context.Score, named.Context.ScoreBefore = state.Score, state.ScoreBefore
	named.Context.SpecialFlags = state.SpecialFlags
	hooks.lendTargets(named, runtimes)
	lifeBefore := named.Context.Health
	_, err := statemachine.ApplyController(op.Controller, &named.Context, programs[op.To.Slot].hasState)
	hooks.endTurn(&named.Context)
	hooks.takeTargetsBack(state, runtimes)
	shareVarWrites(state, runtimes, hooks)
	if err != nil {
		return err
	}
	state.Score, state.SpecialFlags = named.Context.Score, named.Context.SpecialFlags
	holdLifeOfTheAlive(&named.Context, lifeBefore)
	noteAddedTargets(runtimes, op.To, &named.Context)
	refreshSnapshot(state, runtimes, op.To.Slot)
	return nil
}
