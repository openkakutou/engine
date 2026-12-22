package evaluator

import "testing"

func TestParseMemo_Refusal_AnswersAsIkemenRefusalDoes(t *testing.T) {
	lines := []string{
		"Time = 0", "stateno = [1,2]", "Time = 0)", "var(1) = 3 +", "Foo(1) = 2", "Ｔime = 0",
		"  Time = 0  ", "　Time = 0", "", "Time = 0 ]", "ifelse(1, 2, 3) = 2", "Random < 500",
	}
	memo := NewParseMemo()
	for _, line := range lines {
		want := IkemenRefusal(line, false)
		got := memo.Refusal(line)
		if (want == nil) != (got == nil) || (want != nil && want.Error() != got.Error()) {
			t.Errorf("Refusal(%q) = %v, want %v", line, got, want)
		}
	}
}

func TestParseMemo_RefusalThenParse_ParsesTheLineOnce(t *testing.T) {
	memo := NewParseMemo()
	if err := memo.Refusal("Time = 0 && Vel X > 1"); err != nil {
		t.Fatal(err)
	}
	e, err := memo.Parse("Time = 0 && Vel X > 1")
	if err != nil || e == nil {
		t.Fatalf("Parse = %v, %v", e, err)
	}
	if memo.parses != 1 {
		t.Errorf("parses = %d, want 1: the refusal and the compile each parsed the line", memo.parses)
	}
}

func TestParseMemo_SameTextTwice_SharesTheExpression(t *testing.T) {
	memo := NewParseMemo()
	a, _ := memo.Parse("Time = 0")
	b, _ := memo.Parse("Time = 0")
	if a != b || memo.parses != 1 {
		t.Errorf("same expression = %v, parses = %d, want shared and 1", a == b, memo.parses)
	}
}

func TestParseMemo_UnparsableLine_KeepsTheErrorOfParse(t *testing.T) {
	_, want := Parse("1 +")
	_, got := NewParseMemo().Parse("1 +")
	if want == nil || got == nil || got.Error() != want.Error() {
		t.Errorf("error = %v, want %v", got, want)
	}
}
