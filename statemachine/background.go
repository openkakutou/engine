package statemachine

import (
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("ModifyStageBG", modifyStageBG)
	RegisterController("ModifyBGCtrl", modifyBGCtrl)
}

// stageBGParams are ModifyStageBG's parameters in the order v1.0.0 runs them (compiler_functions.go:6791-6930), trans
// apart, with how many numbers each takes.
var stageBGParams = []struct {
	name  string
	parts int
}{
	{"actionno", 1}, {"delta.x", 1}, {"delta.y", 1}, {"layerno", 1}, {"pos.x", 1}, {"pos.y", 1}, {"spriteno", 2},
	{"start.x", 1}, {"start.y", 1}, {"scalestart", 2}, {"trans", 0}, {"angle", 1}, {"xangle", 1}, {"yangle", 1},
	{"velocity.x", 1}, {"velocity.y", 1}, {"xshear", 1}, {"focallength", 1},
}

// modifyStageBG changes elements of the stage's background (v1.0.0, bytecode.go:14997-15165).
// shortcut: projection is not read; no file of the collections writes it.
func modifyStageBG(ctrl cns.Controller, ctx *evaluator.Context) error {
	id, err := backgroundNumber(ctrl, "id", -1, ctx)
	if err != nil {
		return err
	}
	index, err := backgroundNumber(ctrl, "index", -1, ctx)
	if err != nil {
		return err
	}
	background := ctx.MatchInfo.Background
	if background == nil {
		return nil
	}
	for _, param := range stageBGParams {
		change := evaluator.BackgroundChange{Name: param.name}
		written := false
		if param.name == "trans" {
			var alpha [2]int
			change.Trans, alpha, written, err = transOf(ctrl, ctx)
			change.Values = [2]float64{float64(alpha[0]), float64(alpha[1])}
		} else {
			var values []*float64
			values, err = partsOf(ctrl, param.name, param.parts, ctx)
			written = len(values) == param.parts
			for i, v := range values {
				if v == nil {
					written = false
					break
				}
				change.Values[i] = *v
			}
		}
		if err != nil {
			return err
		}
		if written {
			background.Change(id, index, change)
		}
	}
	return nil
}

// modifyBGCtrl changes the controllers of the stage's background (v1.0.0, bytecode.go:12958-13085).
// shortcut: the colours of a palfx or a remappal are not read, the stage library running neither.
func modifyBGCtrl(ctrl cns.Controller, ctx *evaluator.Context) error {
	id, err := backgroundNumber(ctrl, "id", 0, ctx)
	if err != nil {
		return err
	}
	background := ctx.MatchInfo.Background
	if background == nil {
		return nil
	}
	for _, param := range []struct {
		name  string
		parts int
	}{{"time", 3}, {"value", 3}, {"x", 1}, {"y", 1}} {
		values, err := partsOf(ctrl, param.name, param.parts, ctx)
		if err != nil {
			return err
		}
		if len(values) > 0 {
			background.ChangeControllers(id, param.name, values)
		}
	}
	return nil
}

func backgroundNumber(ctrl cns.Controller, name string, absent int, ctx *evaluator.Context) (int, error) {
	v, written, err := evalOptional(ctrl, name, ctx)
	if err != nil || !written {
		return absent, err
	}
	return int(v), nil
}

// partsOf are the numbers of a list parameter, at most so many, a blank one being nil.
func partsOf(ctrl cns.Controller, name string, most int, ctx *evaluator.Context) ([]*float64, error) {
	raw, written := ctrl.Parameters[name]
	if !written {
		return nil, nil
	}
	var values []*float64
	for i, part := range evaluator.SplitList(raw) {
		if i >= most {
			break
		}
		if part == "" {
			values = append(values, nil)
			continue
		}
		v, err := evalPart(ctrl, name, part, ctx)
		if err != nil {
			return nil, err
		}
		number := v.Float()
		values = append(values, &number)
	}
	return values, nil
}
