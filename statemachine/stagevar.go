package statemachine

import (
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("ModifyStageVar", modifyStageVar)
}

// stageVarParam is a parameter of ModifyStageVar: how many numbers it takes, and whether they are lengths, given in the
// fighter's space.
type stageVarParam struct {
	name     string
	parts    int
	isLength bool
	// isWhole is a whole number in v1.0.0: a constant loses its decimals before it is converted (typedExp,
	// compiler.go:5777), an expression after.
	isWhole bool
}

// stageVarParams are those of v1.0.0 (bytecode.go:14240-14456). The places the players start from are not converted
// there, though StageVar converts them.
// shortcut: the angles, focallength, projection and window of the shadow and the reflection are not read; no file of
// the collections writes them.
var stageVarParams = []stageVarParam{
	{"camera.autocenter", 1, false, false}, {"camera.boundleft", 1, true, true}, {"camera.boundright", 1, true, true},
	{"camera.boundhigh", 1, true, true}, {"camera.boundlow", 1, true, true}, {"camera.verticalfollow", 1, false, false},
	{"camera.floortension", 1, true, true}, {"camera.lowestcap", 1, false, false}, {"camera.tensionhigh", 1, true, true},
	{"camera.tensionlow", 1, true, true}, {"camera.tension", 1, true, true}, {"camera.tensionvel", 1, false, false},
	{"camera.cuthigh", 1, true, true}, {"camera.cutlow", 1, true, true}, {"camera.startzoom", 1, false, false},
	{"camera.zoomout", 1, false, false}, {"camera.zoomin", 1, false, false}, {"camera.zoomindelay", 1, false, true},
	{"camera.zoominspeed", 1, false, false}, {"camera.zoomoutspeed", 1, false, false}, {"camera.ytension.enable", 1, false, false},
	{"camera.yscrollspeed", 1, false, false},
	{"playerinfo.leftbound", 1, true, false}, {"playerinfo.rightbound", 1, true, false}, {"playerinfo.topbound", 1, true, false},
	{"playerinfo.botbound", 1, true, false}, {"playerinfo.p1startx", 1, false, true}, {"playerinfo.p1starty", 1, false, true},
	{"playerinfo.p2startx", 1, false, true}, {"playerinfo.p2starty", 1, false, true}, {"playerinfo.p1startz", 1, false, true},
	{"playerinfo.p2startz", 1, false, true}, {"playerinfo.p1facing", 1, false, true}, {"playerinfo.p2facing", 1, false, true},
	{"scaling.topz", 1, false, false}, {"scaling.botz", 1, false, false}, {"scaling.topscale", 1, false, false}, {"scaling.botscale", 1, false, false},
	{"bound.screenleft", 1, true, true}, {"bound.screenright", 1, true, true},
	{"stageinfo.autoturn", 1, false, false}, {"stageinfo.resetbg", 1, false, false}, {"stageinfo.xscale", 1, false, false},
	{"stageinfo.yscale", 1, false, false}, {"stageinfo.zoffset", 1, true, true}, {"stageinfo.zoffsetlink", 1, false, true},
	{"shadow.intensity", 1, false, true}, {"shadow.color", 3, false, true}, {"shadow.yscale", 1, false, false}, {"shadow.ydelta", 1, false, false},
	{"shadow.fade.range", 2, true, true}, {"shadow.xshear", 1, false, false}, {"shadow.offset", 2, true, false},
	{"reflection.intensity", 1, false, true}, {"reflection.color", 3, false, true}, {"reflection.yscale", 1, false, false},
	{"reflection.ydelta", 1, false, false}, {"reflection.fade.range", 2, true, true}, {"reflection.xshear", 1, false, false},
	{"reflection.offset", 2, true, false},
}

// modifyStageVar changes the stage of the match, for good: nothing puts it back at the next round.
func modifyStageVar(ctrl cns.Controller, ctx *evaluator.Context) error {
	change := ctx.MatchInfo.ChangeStage
	if change == nil {
		return nil
	}
	var changes []evaluator.StageChange
	for _, param := range stageVarParams {
		parts, err := partsOf(ctrl, param.name, param.parts, ctx)
		if err != nil {
			return err
		}
		var values []float64
		for i, part := range parts {
			if part == nil {
				break
			}
			v := *part
			if param.isWhole && isConstant(ctrl.Parameters[param.name], i) {
				v = math.Trunc(v)
			}
			// The first number of the reflection's offset is not converted, a slip of v1.0.0 (bytecode.go:14441).
			if param.isLength && !(param.name == "reflection.offset" && i == 0) {
				v = ctx.MatchInfo.Stage.FromFighter(v, ctx)
			}
			values = append(values, v)
		}
		if len(values) > 0 {
			changes = append(changes, evaluator.StageChange{Name: stageVarWritten(param.name), Values: values})
		}
	}
	if len(changes) > 0 {
		change(changes)
	}
	return nil
}

// isConstant is whether the part of a list is a number as it stands.
// shortcut: v1.0.0 also takes a sum of constants for one.
func isConstant(raw string, part int) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(evaluator.SplitList(raw)[part]), 64)
	return err == nil
}

// stageVarWritten is the name of the value v1.0.0 writes for a parameter: the reflection's ydelta goes to its yscale, a
// slip (bytecode.go:14405-14406).
func stageVarWritten(name string) string {
	if name == "reflection.ydelta" {
		return "reflection.yscale"
	}
	return name
}
