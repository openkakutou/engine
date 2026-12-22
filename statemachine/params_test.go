package statemachine

import (
	"testing"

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

func TestRunCompiled_VarFamily_GivesWhatApplyControllerGivesForTheSameText(t *testing.T) {
	for name, ctrl := range map[string]cns.Controller{
		"VarSet var(N)":            ctrlOf("VarSet", map[string]string{"var(3)": "1 + 1"}),
		"VarSet v and value":       ctrlOf("VarSet", map[string]string{"v": "4", "value": "7"}),
		"VarSet fvar":              ctrlOf("VarSet", map[string]string{"fvar(2)": "1.5"}),
		"VarAdd":                   ctrlOf("VarAdd", map[string]string{"var(0)": "5"}),
		"VarRandom with a range":   ctrlOf("VarRandom", map[string]string{"v": "5", "range": "10, 20"}),
		"VarRandom with one bound": ctrlOf("VarRandom", map[string]string{"v": "5", "range": "10"}),
		"VarRangeSet":              ctrlOf("VarRangeSet", map[string]string{"first": "2", "last": "4", "value": "9"}),
		"VarRangeSet fvalue":       ctrlOf("VarRangeSet", map[string]string{"fvalue": "2.5"}),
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
	if _, moved := ParameterExpressions(cns.Controller{Type: "VelSet"}); moved {
		t.Error("VelSet is not read through the table")
	}
}
