package evaluator

import (
	"strings"
	"testing"
)

// compiler.go:6172-6181 (fullExpression): any token left after the
// expression is "Invalid data"; compiler.go:5664, a name outside the trigger
// switch is too. The error says why.
func TestIkemenRefusal_NamesWhatIkemenRefuses(t *testing.T) {
	cases := []struct {
		expr, wantInError string
	}{
		{"!NumPartner || (StateNo != [1251109,1251114])]", `']' at position 45`},
		{"a = 1)", `')' at position 5`},
		{"Var(59) != 1\x81@\x81@", `"\x81@\x81@" is no token`},
		{"Command = \"x\" && Var(1) = \xb3", `is not a trigger`},
		{"Rand(1,100) < 5", `"rand" is not a trigger`},
		{"Time = 3 + Rand(0,1)", `"rand"`},
	}
	for _, tc := range cases {
		err := IkemenRefusal(tc.expr, false)
		if err == nil || !strings.Contains(err.Error(), tc.wantInError) {
			t.Errorf("IkemenRefusal(%q) = %v, want an error mentioning %s", tc.expr, err, tc.wantInError)
		}
	}
	if err := IkemenRefusal("Rand(1,100) < 5", true); err == nil {
		t.Error("IkemenRefusal accepted Rand(1,100) in a .zss expression")
	}
}

func TestIkemenRefusal_AcceptsWhatIkemenCompiles(t *testing.T) {
	for _, expr := range []string{
		"Var(59) != 1",
		"animelem[1,17] && anim=3600",
		"Random < 500",
		"RandomRange(1,100) <= 20",
		// in Ikemen GO's expValue switch without being in its triggerMap
		"StateTime >= 7",
		"JugglePoints(p2, ID) = 0",
		// an interval closes the bracket it did not open with
		"Time = (0,17]",
		"Vel Y = (0,const(movement.yaccel)]",
		// bytes beyond ASCII inside a string, spaces beyond ASCII around it
		"Command = \"O\xc3\xbb]g1\"",
		"Var(1) = 2\u3000",
		// what the engine does not parse is no proof of a refusal
		"HitVel Y > 0",
		"StageVar(info.name) = \"B\"",
		"movetype! = H",
	} {
		if err := IkemenRefusal(expr, false); err != nil {
			t.Errorf("IkemenRefusal(%q) = %v, want nil", expr, err)
		}
	}
	if err := IkemenRefusal("Random < 500 && stateno != [1,2]", true); err != nil {
		t.Errorf("IkemenRefusal(.zss) = %v, want nil", err)
	}
}

// Expressions of kfm copies Ikemen GO's nightly played (state 7770, a Null
// controller), each with a verdict this engine must reach too. The tokenizer
// (compiler.go:494-636) trims Unicode white space before each token and ends
// a token at the next ASCII special symbol, so a space glued to a name is
// part of the name, a map key is any token, and checkEquality skips any token
// before the "=".
func TestIkemenExpressions_PlayedFormsAreAcceptedAndEvaluated(t *testing.T) {
	cases := []struct {
		name  string
		expr  string
		setup func(*Context)
		want  bool
	}{
		{"ideographic space after a number, Time above 0", "Var(1) = 2\u3000&& Time > 0",
			func(c *Context) { c.Time = 3 }, true},
		{"ideographic space after a number, Time 0", "Var(1) = 2\u3000&& Time > 0",
			func(c *Context) { c.Time = 0 }, false},
		{"no-break space after a number, first tick", "StateNo = 200\u00a0&& Time = 0",
			func(c *Context) { c.Time = 0 }, true},
		{"no-break space after a number, later tick", "StateNo = 200\u00a0&& Time = 0",
			func(c *Context) { c.Time = 1 }, false},
		{"ideographic space ending the expression", "Var(1) = 2\u3000", nil, true},
		{"map key in UTF-8", "map(ゲージ) > 0",
			func(c *Context) { c.SetMap("ゲージ", IntValue(7)) }, true},
		{"map key in UTF-8, unset", "map(ゲージ) > 0", nil, false},
		{"Shift-JIS space before the = of Command", "command \x81\x40= \"a\"",
			func(c *Context) { c.ActiveCommands = map[string]bool{"a": true} }, true},
		{"Shift-JIS space before the = of Command, not active", "command \x81\x40= \"a\"", nil, false},
	}
	for _, tc := range cases {
		ctx := Context{}
		ctx.FighterState.StateNo = 200
		if _, err := ctx.AssignVar("var", 1, IntValue(2)); err != nil {
			t.Fatal(err)
		}
		if tc.setup != nil {
			tc.setup(&ctx)
		}
		if err := IkemenRefusal(tc.expr, false); err != nil {
			t.Errorf("%s: IkemenRefusal(%q) = %v, want nil", tc.name, tc.expr, err)
			continue
		}
		e, err := Parse(tc.expr)
		if err != nil {
			t.Errorf("%s: Parse(%q) = %v", tc.name, tc.expr, err)
			continue
		}
		got, err := e.Eval(ctx)
		if err != nil {
			t.Errorf("%s: Eval(%q) = %v", tc.name, tc.expr, err)
			continue
		}
		if got.Bool() != tc.want {
			t.Errorf("%s: %q = %v, want %v", tc.name, tc.expr, got.Bool(), tc.want)
		}
	}
}

func TestIkemenExpressions_AnimElemSkipsAnyTokenBeforeTheEquals(t *testing.T) {
	expr := "AnimElem \x81\x40= 3"
	if err := IkemenRefusal(expr, false); err != nil {
		t.Fatalf("IkemenRefusal(%q) = %v, want nil", expr, err)
	}
	for _, tc := range []struct {
		animTime int
		want     bool
	}{{3, true}, {4, false}} {
		got := mustEval(t, expr, animCtx(t, 200, tc.animTime))
		if got.Bool() != tc.want {
			t.Errorf("%q at animation time %d = %v, want %v", expr, tc.animTime, got.Bool(), tc.want)
		}
	}
}

func TestIkemenRefusal_RefusesBytesGluedToATokenOrLeftAtTheEnd(t *testing.T) {
	for _, expr := range []string{
		"Time\u3000> 0",        // the space is part of the name "time\u3000": Invalid data
		"Var(59) != 1\x81\x40", // Shift-JIS bytes left after the expression
		"(time = 1)]",          // a closer with nothing open
		"Rand(1,2) = 1",        // not a trigger of Ikemen GO
		"Var(59) != 1\u3000)",  // white space trimmed, the ")" still closes nothing
	} {
		if err := IkemenRefusal(expr, false); err == nil {
			t.Errorf("IkemenRefusal(%q) = nil, want an error", expr)
		}
	}
}
