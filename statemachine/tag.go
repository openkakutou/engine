package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("TagIn", applyTagIn)
	registerActing("TagOut", applyTagOut)
}

// tagInParams and tagOutParams are the parameters of TagIn and TagOut in the
// order Ikemen GO's compiler stores, and its controller reads, them
// (compiler_functions.go:487-554; bytecode.go:5274-5432): the order decides
// which parameters a negative value stops before.
var (
	tagInParams  = [...]string{"self", "partner", "stateno", "memberno", "partnerstateno", "ctrl", "partnerctrl", "leader"}
	tagOutParams = [...]string{"self", "partner", "stateno", "memberno", "partnerstateno"}
)

func applyTagIn(ctrl cns.Controller, runner, on *evaluator.Context) error {
	return applyTag(ctrl, runner, on, true, tagInParams[:])
}

func applyTagOut(ctrl cns.Controller, runner, on *evaluator.Context) error {
	return applyTag(ctrl, runner, on, false, tagOutParams[:])
}

// applyTag is TagIn and TagOut (tagIn.Run, tagOut.Run, v1.0.0, bytecode.go:5274-5432), which act at once, each parameter
// as it is read: the fighter on changes state and control, its team changes order, leader and standby, and its partner is
// brought in or out and sent into a state, as the controllers that follow read them. The team is the engine's: its steps
// go through Context.ActOnTeam.
func applyTag(ctrl cns.Controller, runner, on *evaluator.Context, in bool, params []string) error {
	self := -1
	partner := -1
	partnerState := -1
	partnerCtrl := -1
read:
	for _, key := range params {
		if _, given := ctrl.Parameters[key]; !given {
			continue
		}
		value, _, err := evalOptional(ctrl, key, runner)
		if err != nil {
			return err
		}
		n := int(value)
		switch key {
		case "self":
			self = boolInt(n != 0)
		case "partner":
			if n < 0 {
				break read
			}
			partner = n
		case "stateno":
			if n < 0 {
				break read
			}
			changeTagState(runner, on, n)
			// The state is entered and run at once, before the parameters after stateno are read: ctrl wins over the
			// header of the new state, the order of the team and the leader come after it ran (bytecode.go:5289-5316).
			if err := EnterNow(runner, on); err != nil {
				return err
			}
			if self == -1 {
				self = 1
			}
		case "memberno":
			teamStep(runner, on, evaluator.TeamOrder, n-1)
		case "partnerstateno":
			if n < 0 {
				break read
			}
			partnerState = n
		case "ctrl":
			on.Ctrl = n != 0
			if self == -1 {
				self = 1
			}
		case "partnerctrl":
			partnerCtrl = boolInt(n != 0)
		case "leader":
			teamStep(runner, on, evaluator.TeamLeader, n-1)
		}
	}
	if self == -1 && partner == -1 && (in || partnerState == -1) {
		self = 1
	}
	if self == 1 {
		teamStep(runner, on, evaluator.TeamStandby, boolInt(!in))
	}
	if partner == -1 {
		return nil
	}
	mate := teamStep(runner, on, evaluator.TeamPartner, partner)
	if mate == nil {
		return nil
	}
	teamStep(runner, mate, evaluator.TeamStandby, boolInt(!in))
	if partnerState >= 0 {
		changeTagState(runner, mate, partnerState)
		// The partner may be the runner itself, when the controller names another fighter: its state runs at once, and
		// partnerctrl comes after it (bytecode.go:5340-5356).
		if err := EnterNow(runner, mate); err != nil {
			return err
		}
	}
	if partnerCtrl != -1 {
		mate.Ctrl = partnerCtrl == 1
	}
	return nil
}

// teamStep asks the engine for one step on the team of the fighter on, and gives the partner a TeamPartner finds.
func teamStep(runner, on *evaluator.Context, kind evaluator.TeamStepKind, value int) *evaluator.Context {
	if runner.ActOnTeam == nil {
		return nil
	}
	return runner.ActOnTeam(runner, on, evaluator.TeamStep{Kind: kind, Value: value})
}

// changeTagState is the crun.changeState(number, -1, -1, "") of a Tag controller (tagIn.Run, tagOut.Run, v1.0.0,
// bytecode.go:5289-5290, 5342-5343, 5384-5385, 5425-5426), the same change of state as a ChangeState with a redirectid: the
// control stays as it is, and the state is entered at the fighter's own turn when it is not the runner. A state the file
// lacks is entered empty (stateChange1, char.go:6639-6647), as ChangeState does.
// shortcut: the warning for it is given for another fighter only: the states the runner runs are not known here.
func changeTagState(runner, on *evaluator.Context, number int) {
	change := stateChange{target: number}
	if on != runner {
		change.warnIfUndefined(runner, on, nil)
	}
	change.apply(runner, on)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
