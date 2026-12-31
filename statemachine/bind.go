package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerActing("BindToParent", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyBindToParent(ctrl, runner, on, false)
	})
	registerActing("BindToRoot", func(ctrl cns.Controller, runner, on *evaluator.Context) error {
		return applyBindToParent(ctrl, runner, on, true)
	})
}

// applyBindToParent is bindToParent.Run and bindToRoot (bytecode.go:11429-11520): time (1), facing (kept unless given)
// and pos (0,0, the runner's in the space of on) bind the helper on to its parent or root; a player has none and does
// nothing.
func applyBindToParent(ctrl cns.Controller, runner, on *evaluator.Context, root bool) error {
	if !on.IsHelper {
		return nil
	}
	b := evaluator.HelperBind{Root: root, Time: 1, Facing: on.Bind.Facing}
	t, ok, err := evalOptional(ctrl, "time", runner)
	if err != nil {
		return err
	}
	if ok {
		b.Time = int(t)
	}
	f, ok, err := evalOptional(ctrl, "facing", runner)
	if err != nil {
		return err
	}
	if ok && f < 0 {
		b.Facing = -1
	}
	if ok && f > 0 {
		b.Facing = 1
	}
	scale := spaceScale(runner, on)
	if raw, ok := ctrl.Parameters["pos"]; ok {
		for i, part := range evaluator.SplitList(raw) {
			if i > 1 || part == "" {
				break
			}
			v, err := evalPart(ctrl, "pos", part, runner)
			if err != nil {
				return err
			}
			b.Pos[i] = match.ToCommon(v.Float(), scale)
		}
	}
	on.Bind = b
	return nil
}
