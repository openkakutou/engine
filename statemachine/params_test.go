package statemachine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func ctrlOf(typ string, params map[string]string) cns.Controller {
	return cns.Controller{Type: typ, Triggers: []string{"1"}, TriggerAll: []string{"1"}, TriggerGroups: [][]string{{"1"}}, Parameters: params}
}

func runCompiledController(t *testing.T, ctrl cns.Controller) (*evaluator.Context, error) {
	t.Helper()
	ctx := compiledTestContext()
	_, err := RunCompiled(ctx, Compile(0, cns.StateDef{Number: 0, Controllers: []cns.Controller{ctrl}}), anyState, false)
	return ctx, err
}

func TestParamTable_Indices_AreTheOnesTheHandlersRead(t *testing.T) {
	for _, c := range []struct {
		typ   string
		index int
		name  string
	}{
		{"varrandom", varRandomRedirectID, "redirectid"}, {"varrandom", varRandomV, "v"}, {"varrandom", varRandomRange, "range"},
		{"varrangeset", varRangeSetRedirectID, "redirectid"}, {"varrangeset", varRangeSetFirst, "first"}, {"varrangeset", varRangeSetLast, "last"},
		{"varrangeset", varRangeSetValue, "value"}, {"varrangeset", varRangeSetFValue, "fvalue"},
		{"varset", varAssignRedirectID, "redirectid"},
		{"changestate", changeStateValue, "value"}, {"changestate", changeStateCtrl, "ctrl"}, {"changestate", changeStateAnim, "anim"},
		{"changestate", changeStateContinue, "continue"}, {"changestate", changeStateReadPlayerID, "readplayerid"},
		{"selfstate", changeStateValue, "value"},
		{"velset", posSetX, "x"}, {"posadd", posSetY, "y"},
		{"lifeadd", lifeAddAbsolute, "absolute"}, {"lifeadd", lifeAddKill, "kill"}, {"lifeadd", lifeAddValue, "value"},
		{"lifeset", valueParamValue, "value"}, {"poweradd", valueParamValue, "value"}, {"powerset", valueParamValue, "value"}, {"ctrlset", valueParamValue, "value"},
		{"width", widthEdge, "edge"}, {"width", widthPlayer, "player"}, {"width", widthValue, "value"},
		{"sprpriority", sprPriorityLayerNo, "layerno"}, {"sprpriority", sprPriorityValue, "value"},
	} {
		if got := controllerSpecs[c.typ].Params[c.index].Name; got != c.name {
			t.Errorf("%s parameter %d = %q, want %q", c.typ, c.index, got, c.name)
		}
	}
}

func TestRunCompiled_VarSetParametersEditedAfterCompile_KeepTheResolvedOnes(t *testing.T) {
	ctrl := ctrlOf("VarSet", map[string]string{"var(1)": "3"})
	def := cns.StateDef{Number: 0, Controllers: []cns.Controller{ctrl}}
	compiled := Compile(0, def)
	ctrl.Parameters["var(1)"] = "9"
	ctrl.Parameters["var(2)"] = "9"
	ctx := compiledTestContext()

	if _, err := RunCompiled(ctx, compiled, anyState, false); err != nil {
		t.Fatal(err)
	}

	if ctx.Vars[1] != 3 || ctx.Vars[2] != 0 {
		t.Errorf("var(1), var(2) = %d, %d, want 3, 0: the parameters were read again", ctx.Vars[1], ctx.Vars[2])
	}
}

func TestRunCompiled_MovedControllers_GiveWhatApplyControllerGivesForTheSameText(t *testing.T) {
	for name, ctrl := range map[string]cns.Controller{
		"VarSet var(N)":            ctrlOf("VarSet", map[string]string{"var(3)": "1 + 1"}),
		"VarSet v and value":       ctrlOf("VarSet", map[string]string{"v": "4", "value": "7"}),
		"VarSet fvar":              ctrlOf("VarSet", map[string]string{"fvar(2)": "1.5"}),
		"VarAdd":                   ctrlOf("VarAdd", map[string]string{"var(0)": "5"}),
		"VarRandom with a range":   ctrlOf("VarRandom", map[string]string{"v": "5", "range": "10, 20"}),
		"VarRandom with one bound": ctrlOf("VarRandom", map[string]string{"v": "5", "range": "10"}),
		"VarRangeSet":              ctrlOf("VarRangeSet", map[string]string{"first": "2", "last": "4", "value": "9"}),
		"VarRangeSet fvalue":       ctrlOf("VarRangeSet", map[string]string{"fvalue": "2.5"}),
		"VelSet":                   ctrlOf("VelSet", map[string]string{"x": "3", "y": "-2"}),
		"VelAdd":                   ctrlOf("VelAdd", map[string]string{"x": "3"}),
		"VelMul":                   ctrlOf("VelMul", map[string]string{"y": "2"}),
		"PosSet":                   ctrlOf("PosSet", map[string]string{"x": "30", "y": "-5"}),
		"PosAdd":                   ctrlOf("PosAdd", map[string]string{"x": "3"}),
		"LifeAdd":                  ctrlOf("LifeAdd", map[string]string{"value": "-10", "kill": "0"}),
		"LifeSet":                  ctrlOf("LifeSet", map[string]string{"value": "500"}),
		"PowerAdd":                 ctrlOf("PowerAdd", map[string]string{"value": "40"}),
		"PowerSet":                 ctrlOf("PowerSet", map[string]string{"value": "40"}),
		"CtrlSet":                  ctrlOf("CtrlSet", map[string]string{"value": "1"}),
		"Turn":                     ctrlOf("Turn", map[string]string{}),
		"Gravity":                  ctrlOf("Gravity", map[string]string{}),
		"Width value":              ctrlOf("Width", map[string]string{"value": "20, 10"}),
		"Width edge":               ctrlOf("Width", map[string]string{"edge": "5, 6", "value": "20, 10"}),
		"SprPriority":              ctrlOf("SprPriority", map[string]string{"value": "2"}),
		"ChangeState":              ctrlOf("ChangeState", map[string]string{"value": "200", "ctrl": "1", "anim": "5"}),
		"SelfState":                ctrlOf("SelfState", map[string]string{"value": "200"}),
	} {
		viaCompile, errCompile := runCompiledController(t, ctrl)
		viaText := compiledTestContext()
		_, errText := ApplyController(ctrl, viaText, anyState)
		if (errCompile == nil) != (errText == nil) {
			t.Errorf("%s: compiled error %v, text error %v", name, errCompile, errText)
			continue
		}
		if viaCompile.Vars != viaText.Vars || viaCompile.FVars != viaText.FVars {
			t.Errorf("%s: compiled Vars/FVars differ from ApplyController's", name)
		}
		if viaCompile.FighterState != viaText.FighterState || viaCompile.Anim != viaText.Anim || viaCompile.Body != viaText.Body || viaCompile.SprPriority != viaText.SprPriority {
			t.Errorf("%s: the compiled fighter differs from ApplyController's", name)
		}
	}
}

func TestRunCompiled_UnparsableVarSetValue_FailsWhenRunWithTheTextPathMessage(t *testing.T) {
	ctrl := ctrlOf("VarSet", map[string]string{"var(1)": "3 +"})
	_, textErr := ApplyController(ctrl, compiledTestContext(), anyState)
	if textErr == nil {
		t.Fatal("ApplyController accepted an unparsable value")
	}

	_, err := runCompiledController(t, ctrl)

	if err == nil || err.Error() != "statemachine: state 0 controller 0 (VarSet): "+textErr.Error() {
		t.Errorf("error = %v, want the text path's %q inside the state's", err, textErr)
	}
}

// compiler.go:6556-6558: a .cns ignores an empty parameter, a .zss does not.
func TestRunCompiled_EmptyParameter_IsIgnoredAsIkemenGoDoesForACns(t *testing.T) {
	ctrl := ctrlOf("VarRangeSet", map[string]string{"first": "", "last": "1", "value": "7"})

	ctx, err := runCompiledController(t, ctrl)

	if err != nil {
		t.Fatalf("error = %v, want the empty first ignored", err)
	}
	if ctx.Vars[0] != 7 || ctx.Vars[1] != 7 || ctx.Vars[2] != 0 {
		t.Errorf("var(0..2) = %d, %d, %d, want 7, 7, 0 (first defaults to 0)", ctx.Vars[0], ctx.Vars[1], ctx.Vars[2])
	}
	zss := compiledTestContext()
	zss.ZSS = true
	if _, err := ApplyController(ctrl, zss, anyState); err == nil {
		t.Error("a .zss statement with an empty first ran: want its error")
	}
}

func TestApplyController_VarSetFromText_AllocatesNothingOnceWarm(t *testing.T) {
	ctrl := ctrlOf("VarSet", map[string]string{"var(3)": "var(3) + 1"})
	ctx := compiledTestContext()
	if _, err := ApplyController(ctrl, ctx, anyState); err != nil {
		t.Fatal(err)
	}

	allocs := testing.AllocsPerRun(100, func() {
		if _, err := ApplyController(ctrl, ctx, anyState); err != nil {
			t.Fatal(err)
		}
	})

	if allocs != 0 {
		t.Errorf("allocations per ApplyController = %v, want 0", allocs)
	}
}

func TestParameterExpressions_VarSet_ListsWhatIkemenGoCompiles(t *testing.T) {
	exprs, moved := ParameterExpressions(cns.Controller{Type: "VarSet", Parameters: map[string]string{"var(1+2)": "5", "redirectid": "3", "ignorehitpause": "1"}})

	if !moved {
		t.Fatal("VarSet is read through the table")
	}
	if len(exprs) != 3 || exprs[0] != "3" || exprs[1] != "1+2" || exprs[2] != "5" {
		t.Errorf("expressions = %q, want [3 1+2 5] (ignorehitpause is no expression)", exprs)
	}
	if _, moved := ParameterExpressions(cns.Controller{Type: "HitVelSet"}); moved {
		t.Error("HitVelSet is not read through the table")
	}
}

func TestRunCompiled_ChangeStateParametersEditedAfterCompile_KeepTheResolvedOnes(t *testing.T) {
	ctrl := ctrlOf("ChangeState", map[string]string{"value": "200", "ctrl": "1"})
	compiled := Compile(0, cns.StateDef{Number: 0, Controllers: []cns.Controller{ctrl}})
	ctrl.Parameters["value"] = "300"
	ctrl.Parameters["ctrl"] = "0"
	ctx := compiledTestContext()

	if _, err := RunCompiled(ctx, compiled, anyState, false); err != nil {
		t.Fatal(err)
	}

	if ctx.StateNo != 200 || !ctx.Ctrl {
		t.Errorf("StateNo, Ctrl = %d, %v, want 200, true: the parameters were read again", ctx.StateNo, ctx.Ctrl)
	}
}

// Before the table, anim = F100 failed because the whole text was evaluated;
// it still fails the tick, now for its prefix.
func TestApplyController_ChangeStateAnimWithFightFxPrefix_FailsTheRun(t *testing.T) {
	ctrl := ctrlOf("ChangeState", map[string]string{"value": "200", "anim": "F100"})

	if _, err := ApplyController(ctrl, compiledTestContext(), anyState); err == nil {
		t.Error("ChangeState anim = F100 ran")
	}
	if _, err := runCompiledController(t, ctrl); err == nil {
		t.Error("the compiled ChangeState anim = F100 ran")
	}
}

func TestApplyController_ChangeStateFromText_AllocatesNothingOnceWarm(t *testing.T) {
	ctrl := ctrlOf("ChangeState", map[string]string{"value": "200", "ctrl": "1"})
	ctx := compiledTestContext()
	if _, err := ApplyController(ctrl, ctx, anyState); err != nil {
		t.Fatal(err)
	}

	allocs := testing.AllocsPerRun(100, func() {
		if _, err := ApplyController(ctrl, ctx, anyState); err != nil {
			t.Fatal(err)
		}
	})

	if allocs != 0 {
		t.Errorf("allocations per ApplyController = %v, want 0", allocs)
	}
}

// The anim of a ChangeState is the fighter's own; one it does not have changes nothing (changeAnimEx, v1.0.0,
// char.go:4648-4661, 6739).
func TestApplyController_ChangeStateAnimIsTheFightersOwn(t *testing.T) {
	ctx := compiledTestContext()
	ctx.Anims = map[int]air.Animation{40: {}}
	ctx.Anim, ctx.AnimSource, ctx.PrevAnim = 820, evaluator.AnimSource{Anim: 2}, 5

	if _, err := ApplyController(ctrlOf("ChangeState", map[string]string{"value": "200", "anim": "41"}), ctx, anyState); err != nil {
		t.Fatal(err)
	}
	if ctx.Anim != 820 || ctx.PrevAnim != 5 || ctx.AnimSource.Anim != 2 {
		t.Errorf("a missing anim gives %d after %d, want 820 after 5", ctx.Anim, ctx.PrevAnim)
	}
	if _, err := ApplyController(ctrlOf("ChangeState", map[string]string{"value": "200", "anim": "40"}), ctx, anyState); err != nil {
		t.Fatal(err)
	}
	if ctx.Anim != 40 || ctx.PrevAnim != 820 || ctx.AnimSource.Anim != 0 {
		t.Errorf("anim %d after %d, the source %v, want 40 after 820, its own", ctx.Anim, ctx.PrevAnim, ctx.AnimSource)
	}
}
