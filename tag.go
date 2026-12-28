package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// applyTagOps applies the TagIn and TagOut controllers a fighter or a helper ran
// this tick, after its turn, as Ikemen GO's controllers do (bytecode.go:
// 5827-5978): on the fighter they target, its state (stateno), the order of
// its team (memberno), its control, the team leader (leader) and its
// standby; then on its partnerTag(n) the standby, state and control. A
// warning of the tick, such as an invalid member number, goes to warnings.
func applyTagOps(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, ctx *evaluator.Context, warnings *[]string) {
	ops := ctx.TagOps
	ctx.TagOps = nil
	for _, op := range ops {
		target := op.Target
		if op.Serial != 0 {
			tagHelper(programs[target], &runtimes[target], op)
			// shortcut: a helper on standby, which nothing hits, is not modelled, nor its place in the team.
			op.State, op.Ctrl, op.Standby, op.HasMember = -1, -1, -1, false
		}
		if op.State >= 0 {
			enterOtherState(state, programs, runtimes, target, op.State)
		}
		if op.HasMember {
			if err := state.ChangeTagOrder(target, op.Member); err != nil {
				*warnings = append(*warnings, err.Error())
			}
		}
		if op.Ctrl >= 0 {
			runtimes[target].Context.Ctrl = op.Ctrl == 1
		}
		if op.HasLeader {
			state.ChangeTagLeader(target, op.Leader)
		}
		if op.Standby >= 0 {
			state.SetStandby(target, op.Standby == 1)
		}
		if op.Partner < 0 {
			continue
		}
		if partner, ok := state.PartnerTag(target, op.Partner); ok {
			state.SetStandby(partner, !op.In)
			if op.PartnerState >= 0 {
				enterOtherState(state, programs, runtimes, partner, op.PartnerState)
			}
			if op.PartnerCtrl >= 0 {
				runtimes[partner].Context.Ctrl = op.PartnerCtrl == 1
			}
		}
	}
}

// tagHelper gives a helper the state and the control of a Tag controller whose redirectid is its id.
func tagHelper(program FighterProgram, rt *FighterRuntime, op evaluator.TagOp) {
	h := findHelper(rt.Helpers, op.Serial)
	if h == nil {
		return
	}
	if op.State >= 0 {
		pendStateChange(program, &h.Context, op.State)
	}
	if op.Ctrl >= 0 {
		h.Context.Ctrl = op.Ctrl == 1
	}
}

// enterOtherState sends the fighter of slot into one of its own states, as
// the ChangeState a Tag controller makes on another fighter (changeState,
// char.go:6966-6994): the state number changes at once, its entry (anim, type,
// ctrl) is made at the start of the fighter's own turn, this tick's when the
// fighter has not run yet, else the next tick's (stateChange2, char.go:
// 6943-6944, 6985).
// shortcut: a state the fighter does not have is not entered, without the
// warning Ikemen GO gives.
func enterOtherState(state *match.TeamState, programs *[match.MaxPlayers]FighterProgram, runtimes *[match.MaxPlayers]FighterRuntime, slot, number int) {
	ctx := &runtimes[slot].Context
	ctx.FighterState = state.Fighters[slot]
	pendStateChange(programs[slot], ctx, number)
	state.Fighters[slot] = ctx.FighterState
}

// syncTeamPlaces copies what the match state says of standby, member order
// and leader to every fighter's context and snapshot, after a Tag controller
// changed them.
func syncTeamPlaces(state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, live []int) {
	for _, i := range live {
		setTeamPlace(state, &runtimes[i], i)
	}
	for _, i := range live {
		refreshSnapshot(state, runtimes, i)
	}
}
