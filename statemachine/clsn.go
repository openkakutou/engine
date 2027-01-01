package statemachine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func init() {
	registerActing("TransformClsn", applyTransformClsn)
	registerActing("OverrideClsn", applyOverrideClsn)
}

// applyTransformClsn is transformClsn.Run (bytecode.go:14934-14957): a scale multiplies the scale of the boxes of on by
// what it already was, the second value only when it is given, and an angle adds to the one it has. The values are the
// runner's, in no space (they are ratios and degrees).
func applyTransformClsn(ctrl cns.Controller, runner, on *evaluator.Context) error {
	changes := on.ClsnChanges
	wroteScale := false
	if raw, written := ctrl.Parameters["scale"]; written {
		parts := evaluator.SplitList(raw)
		if !changes.Scaled {
			changes.ScaleMul = [2]float64{1, 1}
		}
		for i, part := range parts[:min(len(parts), 2)] {
			v, err := evalPart(ctrl, "scale", part, runner)
			if err != nil {
				return err
			}
			changes.ScaleMul[i] = float64(float32(changes.ScaleMul[i]) * float32(v.Float()))
		}
		changes.Scaled = true
		wroteScale = true
	}
	if angle, written, err := evalOptional(ctrl, "angle", runner); err != nil {
		return err
	} else if written {
		changes.Angle = float64(float32(changes.Angle) + float32(angle))
	}
	on.ClsnChanges = changes
	if wroteScale {
		on.RefreshClsnScale() // the write of a scale refreshes the scale of the boxes (bytecode.go:14947)
	}
	return nil
}

// clsnGroups are the names of the groups of boxes an OverrideClsn takes, by their number (compiler.go:6514-6535).
var clsnGroups = map[string]int{"none": 0, "clsn1": 1, "clsn2": 2, "size": 3}

// applyOverrideClsn is overrideClsn.Run (bytecode.go:15427-15470): a box of a group, by its index (0 without one, -1 for
// every box), with the edges of rect in the space of on, the ones left out 0 and the corners put in order. A group of none, or
// none written, forgets every override instead.
func applyOverrideClsn(ctrl cns.Controller, runner, on *evaluator.Context) error {
	var box evaluator.ClsnOverride
	if raw, written := ctrl.Parameters["group"]; written {
		group, known := clsnGroups[strings.ToLower(strings.TrimSpace(raw))]
		if !known {
			return fmt.Errorf("OverrideClsn group %q: invalid Clsn type", raw)
		}
		box.Group = group
	}
	index, _, err := evalOptional(ctrl, "index", runner)
	if err != nil {
		return err
	}
	box.Index = int(index)
	if err := readClsnRect(ctrl, runner, on, &box); err != nil {
		return err
	}
	if box.Group == 0 {
		on.ClsnChanges.Overrides = nil
		return nil
	}
	on.ClsnChanges.Overrides = append(slices.Clip(on.ClsnChanges.Overrides), box)
	return nil
}

// readClsnRect reads the rect of an OverrideClsn, each edge times the ratio of the spaces of the runner and of on.
func readClsnRect(ctrl cns.Controller, runner, on *evaluator.Context, box *evaluator.ClsnOverride) error {
	raw, written := ctrl.Parameters["rect"]
	if !written {
		return nil
	}
	scale := spaceScale(runner, on)
	parts := evaluator.SplitList(raw)
	for i, part := range parts[:min(len(parts), 4)] {
		v, err := evalPart(ctrl, "rect", part, runner)
		if err != nil {
			return err
		}
		box.Rect[i] = match.ToCommon(v.Float(), scale)
	}
	if box.Rect[0] > box.Rect[2] {
		box.Rect[0], box.Rect[2] = box.Rect[2], box.Rect[0]
	}
	if box.Rect[1] > box.Rect[3] {
		box.Rect[1], box.Rect[3] = box.Rect[3], box.Rect[1]
	}
	return nil
}
