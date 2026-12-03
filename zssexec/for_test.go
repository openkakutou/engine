package zssexec

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
)

// runForBody runs a Statedef 0 whose body is body and returns var(0) and
// var(1) afterwards.
func runForBody(t *testing.T, body string) (count, sum int) {
	t.Helper()
	prog := compileSource(t, "[Statedef 0]\n"+body)
	if errs := prog.Errors(); len(errs) != 0 {
		t.Fatalf("compile: %v", errs)
	}
	res, err := Step(evaluator.Context{}, prog)
	if err != nil {
		t.Fatalf("Step: %v", err)
	}
	return res.Context.Vars[0], res.Context.Vars[1]
}

// A for block runs its body with the control variable from the begin value to
// the end value inclusive (bytecode.go:5148-5240: the loop stops once begin
// passes end).
func TestStep_ForLoop(t *testing.T) {
	tests := []struct {
		name, body         string
		wantCount, wantSum int
	}{
		{"inclusive end", "for i = 0; 3; 1 {\n var(0) := var(0) + 1;\n var(1) := var(1) + $i;\n}", 4, 6},
		{"default step is 1", "for i = 1; 3 {\n var(0) := var(0) + 1;\n var(1) := var(1) + $i;\n}", 3, 6},
		{"negative step", "for i = 3; 1; -1 {\n var(0) := var(0) + 1;\n var(1) := var(1) + $i;\n}", 3, 6},
		{"begin past end does not run", "for i = 5; 3; 1 {\n var(0) := var(0) + 1;\n}", 0, 0},
		{"break stops the loop", "for i = 0; 5; 1 {\n if $i = 2 {\n break;\n }\n var(0) := var(0) + 1;\n var(1) := var(1) + $i;\n}", 2, 1},
		{"continue skips the rest of the iteration", "for i = 0; 3; 1 {\n if $i = 1 {\n continue;\n }\n var(0) := var(0) + 1;\n var(1) := var(1) + $i;\n}", 3, 5},
		{"without a control variable", "for 0; 2; 1 {\n var(0) := var(0) + 1;\n}", 3, 0},
		{"break only leaves the inner loop", "for i = 0; 1; 1 {\n for j = 0; 5; 1 {\n  if $j = 1 {\n   break;\n  }\n  var(0) := var(0) + 1;\n }\n var(1) := var(1) + 1;\n}", 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count, sum := runForBody(t, tt.body)
			if count != tt.wantCount || sum != tt.wantSum {
				t.Errorf("var(0), var(1) = %d, %d, want %d, %d", count, sum, tt.wantCount, tt.wantSum)
			}
		})
	}
}

func TestStep_ForLoopWithAStepOfZero_StopsAtMaxLoop(t *testing.T) {
	count, _ := runForBody(t, "for i = 0; 3; 0 {\n var(0) := var(0) + 1;\n}")
	if count != maxLoop {
		t.Errorf("iterations = %d, want %d (bytecode.go:15, 5244-5248)", count, maxLoop)
	}
}

func TestCompileWith_StatedefNumberedByExpression_IsIndexedUnderItsValue(t *testing.T) {
	consts, err := evaluator.ParseConstants(strings.NewReader("[Constants]\nStateMine = 7777\n"))
	if err != nil {
		t.Fatal(err)
	}
	source := "[Statedef const(StateMine); type: A;]\nvar(0) := 1;\n[Statedef +1]\nvar(0) := 2;\n"
	with := CompileWith(parseScript(t, source), consts)
	header, ok := with.Header(7777)
	if !ok || header.Type != "A" {
		t.Errorf("Header(7777) = %+v, %v, want the state of type A", header, ok)
	}
	if _, ok := with.Header(RelativeState); !ok {
		t.Errorf("+1 is not indexed under %d", RelativeState)
	}
	without := CompileWith(parseScript(t, source), nil)
	if _, ok := without.Header(7777); ok {
		t.Error("Header(7777) found without constants to evaluate the number")
	}
}

func parseScript(t *testing.T, source string) zss.Script {
	t.Helper()
	script, err := zss.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatalf("zss.Parse: %v", err)
	}
	return script
}
