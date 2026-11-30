package zssexec

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// auditGaps lists what the engine cannot run in prog: a controller of an
// unsupported type (HitDef counts as handled, root Tick acts on it), an
// unknown trigger name in any expression, an unparsable expression, a call to
// a Function the script does not define. Each gap names its block. Trigger
// names come back lower-cased by the evaluator.
func auditGaps(prog CompiledScript) []string {
	var gaps []string
	for _, block := range prog.entries {
		gaps = append(gaps, auditStmts(prog, block.desc, block.stmts)...)
	}
	return gaps
}

func auditStmts(prog CompiledScript, desc string, stmts []stmt) []string {
	var gaps []string
	for _, s := range stmts {
		switch st := s.(type) {
		case *blockStmt:
			for b := st; b != nil; b = b.els {
				if b.hasCond {
					gaps = append(gaps, auditExpr(desc, b.cond)...)
				}
				gaps = append(gaps, auditStmts(prog, desc, b.body)...)
			}
		case letStmt:
			for _, expr := range st.exprs {
				gaps = append(gaps, auditExpr(desc, expr)...)
			}
		case callStmt:
			if _, ok := prog.functions[strings.ToLower(st.name)]; !ok {
				gaps = append(gaps, fmt.Sprintf("%s: call of undefined function %s", desc, st.name))
			}
			for _, arg := range st.args {
				gaps = append(gaps, auditExpr(desc, arg)...)
			}
		case exprStmt:
			gaps = append(gaps, auditExpr(desc, st.expr)...)
		case ctrlStmt:
			if !statemachine.EngineHandles(st.ctrl.Type) {
				gaps = append(gaps, fmt.Sprintf("%s: unsupported controller %s", desc, st.ctrl.Type))
			}
			// A .zss controller has no triggers (conditions are if blocks), so
			// only its parameters are inspected.
			unknown, unparsable := statemachine.UnknownTriggers(st.ctrl)
			if unparsable {
				gaps = append(gaps, fmt.Sprintf("%s: unparsable parameter in a %s controller", desc, st.ctrl.Type))
			}
			for _, name := range unknown {
				gaps = append(gaps, fmt.Sprintf("%s: unknown trigger %s in a %s controller", desc, name, st.ctrl.Type))
			}
		}
	}
	return gaps
}

func auditExpr(desc, expr string) []string {
	names, err := evaluator.TriggerNames(expr)
	if err != nil {
		return []string{fmt.Sprintf("%s: unparsable expression %q: %v", desc, expr, err)}
	}
	var gaps []string
	for _, n := range names {
		if !evaluator.IsKnownTrigger(n.Name, n.Call) {
			gaps = append(gaps, fmt.Sprintf("%s: unknown trigger %s in %q", desc, n.Name, expr))
		}
	}
	return gaps
}

func compileSource(t *testing.T, source string) CompiledScript {
	t.Helper()
	script, err := zss.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatalf("zss.Parse: %v", err)
	}
	return Compile(script)
}

func TestAudit_RealCommon1Zss_HasNoGapAndNoCompileError(t *testing.T) {
	file, err := os.Open("../testdata/reference/common1.cns.zss")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	script, err := zss.Parse(file)
	if err != nil {
		t.Fatalf("zss.Parse: %v", err)
	}
	prog := Compile(script)
	if errs := prog.Errors(); len(errs) != 0 {
		t.Fatalf("Compile errors: %v", errs)
	}
	if len(prog.entries) != 53+9 {
		t.Fatalf("%d blocks compiled, want the 53 Statedefs and 9 Functions of common1.cns.zss", len(prog.entries))
	}
	if gaps := auditGaps(prog); len(gaps) != 0 {
		t.Errorf("common1.cns.zss gaps:\n%s", strings.Join(gaps, "\n"))
	}
}

func TestAudit_SyntheticGaps_AreReported(t *testing.T) {
	tests := []struct {
		name, source, want string
	}{
		{"unsupported controller type", "[Statedef 0]\nnotARealController{\n\ttrigger1: 1;\n}", "unsupported controller notARealController"},
		{"unknown trigger in a condition", "[Statedef 0]\nif bogusTrigger = 1 {\n\tvarSet{v: 1; value: 1;}\n}", "unknown trigger bogusTrigger"},
		{"unknown trigger in a let", "[Statedef 0]\nlet a = bogusLet;", "unknown trigger bogusLet"},
		{"unknown trigger in a call argument", "[Function f()]\nvelSet{x: 1;}\n\n[Statedef 0]\ncall f(bogusArg);", "unknown trigger bogusArg"},
		{"unknown trigger in an expression statement", "[Statedef 0]\nvar(1) := bogusAssign;", "unknown trigger bogusAssign"},
		{"unknown trigger in an else if", "[Statedef 0]\nif 0 {\n\tlet a = 1;\n} else if bogusElse = 1 {\n\tlet b = 1;\n}", "unknown trigger bogusElse"},
		{"unknown trigger in a controller parameter", "[Statedef 0]\nvelSet{x: bogusParam;}", "unknown trigger bogusParam"},
		{"unparsable controller parameter", "[Statedef 0]\nvelSet{x: 1 +;}", "unparsable parameter in a velSet controller"},
		{"unknown trigger in a hitDef local expression", "[Statedef 0]\nlet a = 1;\nhitDef{damage: $a + bogus;}", "unknown trigger bogus in a hitDef controller"},
		{"unparsable condition", "[Statedef 0]\nif 1 + {\n\tlet a = 1;\n}", "unparsable expression"},
		{"call of an undefined function", "[Statedef 0]\ncall noSuchFunction();", "undefined function noSuchFunction"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gaps := auditGaps(compileSource(t, tt.source))
			if len(gaps) != 1 || !strings.Contains(strings.ToLower(gaps[0]), strings.ToLower(tt.want)) || !strings.Contains(gaps[0], "Statedef 0") {
				t.Errorf("gaps = %q, want exactly one naming Statedef 0 and %q", gaps, tt.want)
			}
		})
	}
}

func TestAudit_CleanAndEmptyScripts_ReportNothing(t *testing.T) {
	clean := "[Function f()]\nvelSet{x: 1;}\n\n[Statedef 0]\nif Time = 0 {\n\tcall f();\n\tvelSet{x: 1;}\n\thitDef{damage: 10;}\n}"
	for name, source := range map[string]string{"empty": "", "clean": clean} {
		if gaps := auditGaps(compileSource(t, source)); len(gaps) != 0 {
			t.Errorf("%s: gaps = %q, want none", name, gaps)
		}
	}
}

// The real Kung Fu Man scripts have gaps outside controller parameters (an
// enemy,name comparison, a dialogue controller, a syssnd function); none may
// come from a controller's parameters, its HitDefs included.
func TestAudit_RealKfmZss_HasNoControllerParameterGap(t *testing.T) {
	for _, name := range []string{"kfm.zss", "hits.zss"} {
		file, err := os.Open("../testdata/reference/chars/kfm_zss/" + name)
		if err != nil {
			t.Fatal(err)
		}
		script, err := zss.Parse(file)
		file.Close()
		if err != nil {
			t.Fatalf("%s: zss.Parse: %v", name, err)
		}
		for _, gap := range auditGaps(Compile(script)) {
			if strings.Contains(gap, " controller") && !strings.Contains(gap, "unsupported controller") {
				t.Errorf("%s: %s", name, gap)
			}
		}
	}
}
