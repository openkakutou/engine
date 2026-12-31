package evaluator

import "testing"

// StageVar (v1.0.0, bytecode.go:2755-2921): the case of a text does not count, and a length goes from the stage's
// space (1280 wide, 0.25) to the fighter's (640 wide, 0.5), cut to an integer but for the bounds of the fighters.
func TestStageVar(t *testing.T) {
	ctx := &Context{LocalScl: 0.5, MatchInfo: MatchInfo{Stage: &StageInfo{
		Name: "Namek", DisplayName: "Planet Namek", Author: "Water", LocalScl: 0.25, Constants: map[string]float64{"slowdown": 1.5},
		Numbers: map[string]float64{
			"camera.boundleft": -601, "playerinfo.leftbound": -1001, "stageinfo.xscale": 0.75, "stageinfo.resetbg": 1,
			"stageinfo.localcoord.x": 1280, "shadow.yscale": 0.4, "shadow.ydelta": 1,
		},
	}}}
	for expression, want := range map[string]float64{
		`StageVar(info.name) = "namek"`:               1,
		`StageVar(info.name) != "NAMEK"`:              0,
		`StageVar(info.name) = "Planet Namek"`:        0,
		`StageVar(info.displayname) = "planet namek"`: 1,
		`StageVar(info.author) = "water"`:             1,
		`StageVar(info.author) != "Light"`:            1,
		`enemy, StageVar(info.author) = "water"`:      1,
		"StageVar(camera.boundleft)":                  -300,
		"StageVar(playerinfo.leftbound)":              -500.5,
		"StageVar(stageinfo.xscale)":                  0.75,
		"StageVar(stageinfo.resetbg)":                 1,
		"StageVar(stageinfo.localcoord.x)":            1280,
		"StageConst(SlowDown)":                        1.5, "StageConst(nothing)": 0,
		"enemy, StageVar(stageinfo.xscale)": 0.75, "enemy, StageConst(slowdown)": 1.5,
		"StageVar(camera.zoomin)":                           0,
		"StageVar(shadow.ydelta) = StageVar(shadow.yscale)": 1,
	} {
		ctx.P2.Valid = true
		expr, err := Parse(expression)
		if err != nil {
			t.Errorf("%s: %v", expression, err)
			continue
		}
		got, err := expr.Eval(*ctx)
		if err != nil || got.Float() != want {
			t.Errorf("%s = %v (%v), want %v", expression, got.Float(), err, want)
		}
	}
	expr, err := Parse("StageVar(camera.nothing)")
	if err == nil {
		_, err = expr.Eval(*ctx)
	}
	if err == nil {
		t.Error("an argument Ikemen GO refuses gives no error")
	}
}
