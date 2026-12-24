package evaluator

import (
	"strings"
	"testing"
)

// A trigger of a million parentheses or prefix operators is refused, where it once
// exhausted the Go stack and killed the process (item 031).
func TestParse_DeepNestingIsAnErrorNotAStackOverflow(t *testing.T) {
	for name, src := range map[string]string{
		"parentheses": strings.Repeat("(", 1<<20) + "1" + strings.Repeat(")", 1<<20),
		"not":         strings.Repeat("!", 1<<22) + "1",
		"minus":       strings.Repeat("-", 1<<22) + "1",
	} {
		if _, err := Parse(src); err == nil {
			t.Errorf("%s: a nesting of %d was accepted", name, len(src))
		}
	}
	if _, err := Parse(strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200)); err != nil {
		t.Errorf("a nesting of 200 parentheses is refused: %v", err)
	}
}

// FuzzParseAndEval: whatever the text of a trigger, parsing it and evaluating it
// returns a value or an error and does not panic.
func FuzzParseAndEval(f *testing.F) {
	for _, seed := range []string{
		"1+1", "var(3) > 5 && !Time", "AnimElem = 3, < 2", "(((1)))", "Random % 100 < 20",
		"P2Dist X < 30 || StateNo = [200, 299]", "NumHelper(1000) = 0", "Const(size.xscale) * 2",
		"ifelse(Time > 3, 1, 0)", "ProjContact(1000) = 5", "-!~1", "1 ** 2 ** 3", "var(1) := 3",
		`GetHitVar(damage)`, "Cond(1, 2, 3) ", "Pos X + Vel X", "[",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<12 {
			t.Skip()
		}
		ctx := Context{}
		_, _ = EvaluateMut(src, &ctx)
	})
}
