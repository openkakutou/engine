package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// actOnTeam is Context.ActOnTeam: one step of a TagIn or TagOut that runner is running, at once, on the team of the fighter on
// (bytecode.go:5274-5432). A helper has no place in the team and no standby, so only its player's leader, partner and its
// own state are moved.
// shortcut: a helper on standby, which nothing hits, is not modelled, nor its place in the team.
func actOnTeam(runner, on *evaluator.Context, step evaluator.TeamStep) *evaluator.Context {
	m := runner.Hooks.(*turnHooks)
	slot := on.SelfSlot()
	switch step.Kind {
	case evaluator.TeamStandby:
		if !on.IsHelper {
			m.state.SetStandby(slot, step.Value == 1)
			m.syncTeamPlaces()
		}
	case evaluator.TeamOrder:
		if on.IsHelper {
			return nil
		}
		if err := m.state.ChangeTagOrder(slot, step.Value); err != nil {
			runner.Warnings = append(runner.Warnings, err.Error())
		}
		m.syncTeamPlaces()
	case evaluator.TeamLeader:
		m.state.ChangeTagLeader(slot, step.Value)
		m.syncTeamPlaces()
	case evaluator.TeamPartner:
		partner, ok := m.state.PartnerTag(slot, step.Value)
		if ok {
			return &m.players[partner].Context
		}
	}
	return nil
}

// syncTeamPlaces copies what the match state says of standby, member order and leader to every fighter's context, after a
// Tag controller changed them.
func (m *turnHooks) syncTeamPlaces() {
	for i := range match.MaxPlayers {
		if m.state.IsPresent(i) {
			setTeamPlace(m.state, &m.players[i], i)
		}
	}
}
