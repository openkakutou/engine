package statemachine

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("ReversalDef", applyReversalDef)
}

// applyReversalDef arms a ReversalDef (bytecode.go reversalDef): reversal.attr
// names the attacks it reverses, an empty one disarms it; the rest are the
// HitDef parameters it lands with (pausetime, sparkno, hitsound, p1stateno,
// p2stateno, p1facing, p2facing...).
func applyReversalDef(ctrl cns.Controller, ctx *evaluator.Context) error {
	attr, err := evaluator.ParseAttr(ctrl.Parameters["reversal.attr"], false)
	if err != nil {
		return fmt.Errorf("ReversalDef reversal.attr: %w", err)
	}
	// Its numbers are evaluated where it runs, their Random drawn at each run (hitDef.runSub,
	// bytecode.go:8686-8695, 8631-8650), not when it reverses.
	resolved, err := resolveHitDef(ctrl, ctx)
	if err != nil {
		return err
	}
	ctx.DisarmReversal()
	if attr != 0 {
		ctx.ReversalAttr, ctx.Reversal = attr, resolved.Parameters
	}
	return nil
}
