package statemachine

import (
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func applyVarSetParams(t *testing.T, ctx evaluator.Context, params map[string]string) (evaluator.Context, error) {
	t.Helper()
	_, err := ApplyController(cns.Controller{Type: "VarSet", Parameters: params}, &ctx, func(int) bool { return true })
	return ctx, err
}

func TestApplyController_VarSetVarIndexForm_SetsVariable(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"var(3)": "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Vars[3] != 1 {
		t.Errorf("Vars[3] = %d, want 1", ctx.Vars[3])
	}
}

// Ikemen GO varSetSub (src/compiler_functions.go:2814-2876): the index is a
// full expression.
func TestApplyController_VarSetIndexExpression_IsEvaluated(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"var(1+2)": "5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Vars[3] != 5 {
		t.Errorf("Vars[3] = %d, want 5", ctx.Vars[3])
	}
}

func TestApplyController_VarSetValueExpression_IsEvaluated(t *testing.T) {
	in := evaluator.Context{}
	in.Vars[0] = 40
	ctx, err := applyVarSetParams(t, in, map[string]string{"var(3)": "var(0)+2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Vars[3] != 42 {
		t.Errorf("Vars[3] = %d, want 42", ctx.Vars[3])
	}
}

func TestApplyController_VarSetSysvarForm_SetsSysVar(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"sysvar(2)": "7"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.SysVars[2] != 7 || ctx.Vars[2] != 0 {
		t.Errorf("SysVars[2] = %d, Vars[2] = %d, want 7 and 0", ctx.SysVars[2], ctx.Vars[2])
	}
}

// The parser lower-cases keys but keeps inner spaces; Ikemen GO allows
// spaces before "(" (compiler_functions.go:2814-2876).
func TestApplyController_VarSetParsedMixedCaseAndSpacedKey_SetsVariable(t *testing.T) {
	defs, err := cns.Parse(strings.NewReader("[Statedef 0]\n[State 0, a]\ntype = VarSet\ntrigger1 = 1\nVar (3) = 9\n"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := evaluator.Context{}
	if _, err := ApplyController(defs[0].Controllers[0], &ctx, func(int) bool { return true }); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Vars[3] != 9 {
		t.Errorf("Vars[3] = %d, want 9", ctx.Vars[3])
	}
}

func TestApplyController_VarSetOldVValueForm_StillSetsVar(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"v": "4", "value": "6"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Vars[4] != 6 {
		t.Errorf("Vars[4] = %d, want 6", ctx.Vars[4])
	}
}

func TestApplyController_VarSetInvalidForms_ReturnClearErrors(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]string
		want   string
	}{
		{"empty index", map[string]string{"var()": "1"}, "Missing variable index"},
		{"no variable", map[string]string{"foo": "1"}, "VarSet needs a variable"},
		{"v without value", map[string]string{"v": "3"}, `"value" parameter`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := applyVarSetParams(t, evaluator.Context{}, tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

// Ikemen GO cnsVarSet varType 1 and 3 (char.go:8271-8299) set cnsfvar and
// cnssysfvar as float32.
func TestApplyController_VarSetFloatForms_SetFloatVariables(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"fvar(1)": "1.5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.FVars[1] != 1.5 || ctx.Vars[1] != 0 {
		t.Errorf("FVars[1] = %v, Vars[1] = %d, want 1.5 and 0", ctx.FVars[1], ctx.Vars[1])
	}
	ctx, err = applyVarSetParams(t, evaluator.Context{}, map[string]string{"sysfvar(4)": "0.1 + 2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.SysFVars[4] != float32(2.1) {
		t.Errorf("SysFVars[4] = %v, want float32(2.1)", ctx.SysFVars[4])
	}
}

// Every VarSet in the real common1.cns and kfm.cns applies. A controller
// whose value uses a trigger the evaluator does not know is skipped (the
// error then comes from the evaluator, not the VarSet forms).
func TestApplyController_RealFixtureVarSets_ApplyWithoutError(t *testing.T) {
	for _, path := range []string{"../testdata/reference/common1.cns", "../testdata/reference/chars/kfm/kfm.cns"} {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defs, err := cns.Parse(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		applied := 0
		for _, def := range defs {
			for _, ctrl := range def.Controllers {
				if !strings.EqualFold(ctrl.Type, "VarSet") {
					continue
				}
				ctx := evaluator.Context{FighterState: match.FighterState{StateNo: def.Number}}
				_, err := ApplyController(ctrl, &ctx, func(int) bool { return true })
				if err != nil && strings.Contains(err.Error(), "VarSet needs a variable") {
					t.Errorf("%s state %d: %v (params %v)", path, def.Number, err, ctrl.Parameters)
				} else if err != nil && !strings.Contains(err.Error(), "unknown") {
					t.Errorf("%s state %d: %v", path, def.Number, err)
				}
				applied++
			}
		}
		if applied == 0 {
			t.Errorf("%s: no VarSet controller found", path)
		}
	}
}

// Ikemen GO varSetOlderSub (compiler_functions.go:2705-2735): v, fv, sysv,
// sysfv each pair with value.
func TestApplyController_VarSetSysvOldForm_SetsSysVar(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"sysv": "3", "value": "8"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.SysVars[3] != 8 || ctx.Vars[3] != 0 {
		t.Errorf("SysVars[3] = %d, Vars[3] = %d, want 8 and 0", ctx.SysVars[3], ctx.Vars[3])
	}
}

func TestApplyController_VarSetOldFloatForms_SetFloatVariables(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"fv": "3", "value": "0.25"})
	if err != nil {
		t.Fatalf("fv: unexpected error: %v", err)
	}
	if ctx.FVars[3] != 0.25 {
		t.Errorf("fv: FVars[3] = %v, want 0.25", ctx.FVars[3])
	}
	ctx, err = applyVarSetParams(t, evaluator.Context{}, map[string]string{"sysfv": "0", "value": "7"})
	if err != nil {
		t.Fatalf("sysfv: unexpected error: %v", err)
	}
	if ctx.SysFVars[0] != 7 {
		t.Errorf("sysfv: SysFVars[0] = %v, want 7", ctx.SysFVars[0])
	}
}

// varSetSub (compiler_functions.go:2814-2876) with ignoreMostErrors: of
// several old-form keys the last written (v, fv, sysv, sysfv) wins; the old
// form wins over a var(N) key; of several var(N) keys one is set. Ikemen GO
// only warns.
func TestApplyController_VarSetNamingSeveralVariablesSetsOne(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"v": "1", "sysv": "2", "value": "5"})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.SysVars[2] != 5 || ctx.Vars[1] != 0 {
		t.Errorf("v + sysv: sysvar(2) %d var(1) %d, want sysv set", ctx.SysVars[2], ctx.Vars[1])
	}
	// Ryo (XIII): "VAR(16) = 0" beside "V = 16", "VALUE = 0".
	ctx, err = applyVarSetParams(t, evaluator.Context{}, map[string]string{"var(3)": "9", "v": "4", "value": "6"})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[4] != 6 || ctx.Vars[3] != 0 {
		t.Errorf("var(3) + v: var(4) %d var(3) %d, want the v form", ctx.Vars[4], ctx.Vars[3])
	}
	ctx, err = applyVarSetParams(t, evaluator.Context{}, map[string]string{"var(1)": "1", "sysvar(2)": "1"})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[1]+ctx.SysVars[2] != 1 {
		t.Errorf("two var forms: var(1) %d sysvar(2) %d, want exactly one set", ctx.Vars[1], ctx.SysVars[2])
	}
}

func TestApplyController_VarSetNoVariable_MessageListsAcceptedForms(t *testing.T) {
	_, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"foo": "1"})
	if err == nil || !strings.Contains(err.Error(), "sysv") || !strings.Contains(err.Error(), "fvar(N)") {
		t.Errorf("error = %v, want message listing the accepted forms", err)
	}
}

func TestApplyController_VarSetForms_DoNotAllocateWhenWarm(t *testing.T) {
	for name, params := range map[string]map[string]string{
		"var(N)":    {"var(3)": "1"},
		"v/value":   {"v": "3", "value": "1"},
		"sysv":      {"sysv": "2", "value": "1"},
		"sysvar(N)": {"sysvar(2)": "1"},
	} {
		ctrl := cns.Controller{Type: "VarSet", Parameters: params}
		var ctx evaluator.Context
		apply := func() {
			if _, err := ApplyController(ctrl, &ctx, func(int) bool { return true }); err != nil {
				t.Fatal(err)
			}
		}
		apply() // warm the evaluator parse cache
		if allocs := testing.AllocsPerRun(100, apply); allocs != 0 {
			t.Errorf("%s: AllocsPerRun = %v, want 0", name, allocs)
		}
	}
}

// varSetOlderSub: a value with no variable number warns and does nothing in
// a CNS file (Hulk: "value = var(31) = 0").
func TestApplyController_VarSetValueWithoutVariableDoesNothing(t *testing.T) {
	ctx, err := applyVarSetParams(t, evaluator.Context{}, map[string]string{"value": "var(31) = 0"})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars != (evaluator.Context{}).Vars {
		t.Errorf("vars = %v, want untouched", ctx.Vars)
	}
}

// A "value" beside a var(N) key, with no v, fv, sysv or sysfv, is a value with no
// variable number to Ikemen GO (varSetOlderSub): the controller sets no var(N) and,
// made with no index, sets var(0) to 0 (cnsVarSet). Recorded in the real program:
// var(0) 11, "value = 5, var(26) = 3" left var(26) at 0 and var(0) at 0, while
// "var(27) = 7" alone and "value = 9, v = 28" alone set theirs.
func TestApplyController_VarSetValueBesideAVarKeySetsOnlyVarZeroToZero(t *testing.T) {
	var start evaluator.Context
	start.Vars[0] = 11
	ctx, err := applyVarSetParams(t, start, map[string]string{"value": "5", "var(26)": "3"})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Vars[26] != 0 || ctx.Vars[0] != 0 {
		t.Errorf("var(26) %d var(0) %d, want 0 and 0", ctx.Vars[26], ctx.Vars[0])
	}
	add := cns.Controller{Type: "VarAdd", Parameters: map[string]string{"value": "5", "var(26)": "3"}}
	start.Vars[0] = 11
	if _, err := ApplyController(add, &start, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if start.Vars[26] != 0 || start.Vars[0] != 11 {
		t.Errorf("VarAdd: var(26) %d var(0) %d, want 0 and 11 (0 added)", start.Vars[26], start.Vars[0])
	}
}

// RootVarSet and RootVarAdd write the root's variables: a player has no root, and nothing is written, not even on itself
// (cnsVarSet, v1.0.0, char.go:8064-8080, root, 4881-4890).
func TestApplyController_RootVarSetAndAddWriteNothingForAPlayer(t *testing.T) {
	var ctx evaluator.Context
	for _, c := range []cns.Controller{
		{Type: "RootVarSet", Parameters: map[string]string{"var(4)": "6"}},
		{Type: "RootVarAdd", Parameters: map[string]string{"var(4)": "3"}},
	} {
		if _, err := ApplyController(c, &ctx, func(int) bool { return true }); err != nil {
			t.Fatal(err)
		}
	}
	if ctx.Vars[4] != 0 {
		t.Errorf("var(4) = %d, want 0", ctx.Vars[4])
	}
}
