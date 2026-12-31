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
// (compiler_functions.go:482-550; bytecode.go:5827-5978): the order decides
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

// applyTag is TagIn and TagOut (bytecode.go:5274-5440). The fighter on changes state and control at once when it is
// the running fighter; every other effect (standby, member order, leader, another fighter's state
// and control, the partner) is recorded as a TagOp of the runner for the engine, which owns
// the match state and applies it as the runner's turn ends.
// shortcut: the parameters are evaluated against the running fighter before
// any effect applies, where Ikemen GO applies each as it reads it; a state
// entered here is not checked for existing (no "changed to invalid state"
// warning).
func applyTag(ctrl cns.Controller, runner, on *evaluator.Context, in bool, params []string) error {
	op := evaluator.TagOp{In: in, Target: on.SelfSlot(), Serial: on.HelperSerial, State: -1, Ctrl: -1, Standby: -1, Partner: -1, PartnerState: -1, PartnerCtrl: -1}
	onSelf := on == runner
	self := -1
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
			op.Partner = n
		case "stateno":
			if n < 0 {
				break read
			}
			if onSelf {
				enterTagState(runner, n)
			} else {
				op.State = n
			}
			if self == -1 {
				self = 1
			}
		case "memberno":
			op.Member, op.HasMember = n-1, true
		case "partnerstateno":
			if n < 0 {
				break read
			}
			partnerState = n
		case "ctrl":
			if onSelf {
				runner.Ctrl = n != 0
			} else {
				op.Ctrl = boolInt(n != 0)
			}
			if self == -1 {
				self = 1
			}
		case "partnerctrl":
			partnerCtrl = boolInt(n != 0)
		case "leader":
			op.Leader, op.HasLeader = n-1, true
		}
	}
	if self == -1 && op.Partner == -1 && (in || partnerState == -1) {
		self = 1
	}
	if self == 1 {
		op.Standby = boolInt(!in)
	}
	if op.Partner != -1 {
		op.PartnerState, op.PartnerCtrl = partnerState, partnerCtrl
	}
	runner.TagOps = append(runner.TagOps, op)
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// enterTagState is the ChangeState a Tag controller makes on the running
// fighter (changeState, char.go:6966-6994): it is entered before the state
// runs, as a ChangeState's.
func enterTagState(ctx *evaluator.Context, number int) {
	ctx.PrevStateNo = ctx.StateNo
	ctx.StateNo = number
	ctx.Time = 0
	ctx.StateChanged = true
	ctx.ChangeCounters()
}
