package evaluator

import "testing"

func mustParse(t *testing.T, expr string) *Expression {
	t.Helper()
	e, err := Parse(expr)
	if err != nil {
		t.Fatalf("%q: %v", expr, err)
	}
	return e
}

func TestExpression_AlwaysHolds_OnlyForATrueConstant(t *testing.T) {
	for expr, want := range map[string]bool{
		"1": true, "!0": true, "2 > 1 && 3": true, "1 || var(0)": true, "floor(1.5) = 1": true, "-1": true,
		"0": false, "1 - 1": false, "0 && var(0)": false, "var(0)": false, "time >= 0": false, "random >= 0": false, "nosuchtrigger": false,
	} {
		if got := mustParse(t, expr).AlwaysHolds(); got != want {
			t.Errorf("%q always holds = %v, want %v", expr, got, want)
		}
	}
}

// Who calls the reader does without the checks of EvalMut, so it must not be given
// for what may fail, draw or write.
func TestExpression_Reader_OnlyForWhatCannotFailDrawOrWrite(t *testing.T) {
	for expr, want := range map[string]bool{
		"var(3) = 1 && time > 2": true, "enemy, stateno": true, "ifelse(ctrl, 1, 2)": true, `command = "a"`: true, "p2bodydist x < 20": true,
		"random < 500": false, "ctrl && random < 500": false, "enemy(random), life": false, "var(1) := 3": false, "ln(var(1))": false,
		"nosuchtrigger": false, "ctrl || nosuchtrigger": false, "statetype": false, "$local": false,
	} {
		if got := mustParse(t, expr).Reader() != nil; got != want {
			t.Errorf("%q has a reader = %v, want %v", expr, got, want)
		}
	}
}

// Ikemen GO evaluates both operands of a CNS && and ||: what draws, writes or fails
// on the right does so when the left has decided.
func TestEvalMut_RightOperandWithAnEffect_IsEvaluatedWhateverTheLeft(t *testing.T) {
	for _, expr := range []string{"0 && random", "1 || random", "ctrl && (random < 5)", "!ctrl || (random < 5)", "ifelse(ctrl, random, 1)"} {
		ctx := &Context{RandSeed: 99}
		if _, err := mustParse(t, expr).EvalMut(ctx); err != nil {
			t.Fatalf("%q: %v", expr, err)
		}
		if ctx.RandSeed == 99 {
			t.Errorf("%q drew nothing, want one draw", expr)
		}
	}
	ctx := &Context{}
	if _, err := mustParse(t, "0 && (var(2) := 7)").EvalMut(ctx); err != nil || ctx.Vars[2] != 7 {
		t.Errorf("0 && (var(2) := 7): var(2) = %d, %v, want 7", ctx.Vars[2], err)
	}
	if _, err := mustParse(t, "0 && nosuchtrigger").EvalMut(ctx); err == nil {
		t.Error("0 && nosuchtrigger did not fail")
	}
}
