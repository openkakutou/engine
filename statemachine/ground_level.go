package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerActing("GroundLevelOffset", applyGroundLevelOffset)
}

// applyGroundLevelOffset is groundLevelOffset.Run (bytecode.go:14881-14896): the value, in the space of the runner, is the
// ground level of on until its turn is over.
func applyGroundLevelOffset(ctrl cns.Controller, runner, on *evaluator.Context) error {
	value, written, err := evalOptional(ctrl, "value", runner)
	if err != nil || !written {
		return err
	}
	on.GroundLevelOffset = match.ToCommon(value, spaceScale(runner, on))
	return nil
}
