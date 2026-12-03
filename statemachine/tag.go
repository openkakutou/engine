package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("TagIn", applyTagIn)
	RegisterController("TagOut", applyTagOut)
}

// tagInParams and tagOutParams are the parameters of TagIn and TagOut in the
// order Ikemen GO's compiler stores, and its controller reads, them
// (compiler_functions.go:482-550; bytecode.go:5827-5978): the order decides
// which parameters a negative value stops before.
var (
	tagInParams  = [...]string{"self", "partner", "stateno", "memberno", "partnerstateno", "ctrl", "partnerctrl", "leader"}
	tagOutParams = [...]string{"self", "partner", "stateno", "memberno", "partnerstateno"}
)

func applyTagIn(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	return applyTag(ctrl, ctx, true, tagInParams[:])
}

func applyTagOut(ctrl cns.Controller, ctx evaluator.Context) (evaluator.Context, error) {
	return applyTag(ctrl, ctx, false, tagOutParams[:])
}

// applyTag is TagIn and TagOut. The fighter it acts on (redirectid, else
// itself) changes state and control at once when it is the running fighter;
// every other effect (standby, member order, leader, another fighter's state
// and control, the partner) is recorded as a TagOp for the engine, which owns
// the match state.
// shortcut: the parameters are evaluated against the running fighter before
// any effect applies, where Ikemen GO applies each as it reads it; a state
// entered here is not checked for existing (no "changed to invalid state"
// warning).
func applyTag(ctrl cns.Controller, ctx evaluator.Context, in bool, params []string) (evaluator.Context, error) {
	name := "TagOut"
	if in {
		name = "TagIn"
	}
	op := evaluator.TagOp{In: in, Target: ctx.SelfSlot(), State: -1, Ctrl: -1, Standby: -1, Partner: -1, PartnerState: -1, PartnerCtrl: -1}
	if raw, ok := ctrl.Parameters["redirectid"]; ok {
		v, err := evaluator.EvaluateMut(raw, &ctx)
		if err != nil {
			return evaluator.Context{}, fmt.Errorf("%s redirectid %q: %w", name, raw, err)
		}
		slot, found := ctx.SlotOfID(v.Int())
		if !found {
			ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("invalid RedirectID for %s: %d", name, v.Int()))
			return ctx, nil
		}
		op.Target = slot
	}
	onSelf := op.Target == ctx.SelfSlot()
	self := -1
	partnerState := -1
	partnerCtrl := -1
read:
	for _, key := range params {
		if _, given := ctrl.Parameters[key]; !given {
			continue
		}
		value, _, err := evalOptional(ctrl, key, &ctx)
		if err != nil {
			return evaluator.Context{}, err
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
				enterTagState(&ctx, n)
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
				ctx.Ctrl = n != 0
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
	ctx.TagOps = append(ctx.TagOps, op)
	return ctx, nil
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
	ctx.Persistent = [evaluator.MaxPersistent]int32{}
}
