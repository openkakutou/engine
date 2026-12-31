package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("ReversalDef", applyReversalDef)
}

// applyReversalDef arms a ReversalDef (bytecode.go reversalDef): reversal.attr
// names the attacks it reverses, an empty one disarms it; the rest are the
// HitDef parameters it lands with (pausetime, sparkno, hitsound, p1stateno,
// p2stateno, p1facing, p2facing...). It takes the place of the fighter's HitDef, and an attr of
// its own makes it one that another ReversalDef can reverse (hitdef.reset, v1.0.0, char.go:10638-10645). It is that of the
// fighter on, its numbers evaluated on runner.
func applyReversalDef(ctrl cns.Controller, runner, on *evaluator.Context) error {
	attr, err := evaluator.ParseAttr(ctrl.Parameters["reversal.attr"], false)
	if err != nil {
		return fmt.Errorf("ReversalDef reversal.attr: %w", err)
	}
	// Its numbers are evaluated where it runs, their Random drawn at each run (hitDef.runSub,
	// bytecode.go:8686-8695, 8631-8650), not when it reverses.
	resolved, err := resolveHitDef(ctrl, runner)
	if err != nil {
		return err
	}
	on.DisarmReversal()
	on.HitDefAttr, on.HitDefWritten, on.HitDefIkemen = 0, resolved.Parameters, on.RunsIkemenStates()
	if on != runner {
		giveHitDef(runner, on, cns.Controller{})
	}
	// Its guard.dist is how far the enemy guards while its fighter attacks, as a HitDef's (the match
	// blaque-vs-athena-98 of the store, tick 366).
	on.HitDefGuardDist = GuardDist(resolved, runner, on)
	if attr == 0 {
		return nil
	}
	on.ReversalAttr, on.Reversal, on.ReversalOwner = attr, resolved.Parameters, on.StatesSlot()
	own, err := evaluator.ParseAttr(resolved.Parameters["attr"], true)
	if err == nil {
		on.HitDefAttr = own
	}
	return nil
}
