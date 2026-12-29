package zssexec

import (
	"fmt"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// switchBlock (v1.0.0, compiler.go): the first case that is equal runs, and it alone; the default runs when none is,
// wherever it is written.
func TestStep_SwitchRunsOneCase(t *testing.T) {
	const cases = "case 1:\nvar(0) := 10;\nvar(1) := 1;\ncase 2; 3:\nvar(0) := 23;\ncase [5, 7]:\nvar(0) := 57;\ncase 6:\nvar(0) := 6;\n"
	for _, c := range []struct {
		value, body string
		want        int
	}{
		{"1", cases, 10},
		{"2", cases, 23},
		{"3", cases, 23},
		{"6", cases, 57},
		{"4", cases, 0},
		{"4", cases + "default:\nvar(0) := 99;\n", 99},
		{"1", cases + "default:\nvar(0) := 99;\n", 10},
		{"4", "default:\nvar(0) := 99;\n" + cases, 99},
		{"3", "default:\nvar(0) := 99;\n" + cases, 23},
		{"4", "default:\nvar(0) := 99;\n", 99},
	} {
		got, _ := runForBody(t, fmt.Sprintf("let v = %s;\nswitch $v {\n%s}\nvar(1) := 0;", c.value, c.body))
		if got != c.want {
			t.Errorf("switch %s {%s}: var(0) = %d, want %d", c.value, c.body, got, c.want)
		}
	}
}

func TestStep_BreakInASwitchLeavesTheLoopAroundIt(t *testing.T) {
	count, after := runForBody(t, "for i = 0; 5; 1 {\nswitch $i {\ncase 2:\nif 1 { break; }\ndefault:\nvar(0) := var(0) + 1;\n}\n}\nvar(1) := 1;")
	if count != 2 || after != 1 {
		t.Errorf("%d turns and %d after the loop, want 2 and 1", count, after)
	}
}

// In a hit pause a switch runs when it ignores it, or when its first case holds something that does.
func TestStepStateDuringHitPause_ASwitchThatIgnoresItRuns(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       int
	}{
		{"plain", "switch 1 {\ncase 1:\nvar(0) := 1;\n}", 0},
		{"ignoring it", "ignoreHitPause switch 1 {\ncase 1:\nvar(0) := 1;\n}", 1},
		{"its first case", "switch 1 {\ncase 1:\nignoreHitPause { var(0) := 1; }\n}", 1},
		{"its first case, after the default", "switch 1 {\ndefault:\nvar(0) := 5;\ncase 1:\nignoreHitPause { var(0) := 1; }\n}", 1},
		{"its second case", "switch 2 {\ncase 1:\nvar(0) := 5;\ncase 2:\nignoreHitPause { var(0) := 1; }\n}", 0},
	} {
		script := compileSource(t, "[Statedef 0]\n"+c.body)
		res, err := StepStateDuringHitPause(evaluator.Context{}, 0, script, func(int) bool { return true })
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := res.Context.Vars[0]; got != c.want {
			t.Errorf("%s: var(0) = %d, want %d", c.name, got, c.want)
		}
	}
}
