package input

import "testing"

func TestParseSteps_QuarterCircleForwardPunch_ReturnsFourSteps(t *testing.T) {
	// The exact real-world command this item's own "Done" criterion names:
	// character/cmd's sample.cmd fixture defines "QCF_a" as this string.
	got := parseSteps(`~D, DF, F, a`)

	if len(got) != 4 {
		t.Fatalf("parseSteps returned %d steps, want 4: %+v", len(got), got)
	}

	want := []step{
		{hasDir: true, dirs: directionSet{down: true}, dirTilde: true},
		{hasDir: true, dirs: directionSet{down: true, forward: true}},
		{hasDir: true, dirs: directionSet{forward: true}},
		{buttons: []stepButton{{name: "a"}}},
	}
	for i, w := range want {
		if !stepEqual(got[i], w) {
			t.Errorf("step %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestParseSteps_SimultaneousDirectionAndButton_CombinesBothInOneStep(t *testing.T) {
	got := parseSteps(`D+a`)

	if len(got) != 1 {
		t.Fatalf("parseSteps returned %d steps, want 1: %+v", len(got), got)
	}
	want := step{hasDir: true, dirs: directionSet{down: true}, buttons: []stepButton{{name: "a"}}}
	if !stepEqual(got[0], want) {
		t.Errorf("step 0 = %+v, want %+v", got[0], want)
	}
}

func TestParseSteps_MultipleSimultaneousButtons_RequiresAllOfThem(t *testing.T) {
	got := parseSteps(`b+y`)

	if len(got) != 1 {
		t.Fatalf("parseSteps returned %d steps, want 1: %+v", len(got), got)
	}
	want := step{buttons: []stepButton{{name: "b"}, {name: "y"}}}
	if !stepEqual(got[0], want) {
		t.Errorf("step 0 = %+v, want %+v", got[0], want)
	}
}

func TestParseSteps_EmptyInput_ReturnsNoSteps(t *testing.T) {
	got := parseSteps(``)
	if len(got) != 0 {
		t.Errorf("parseSteps(\"\") returned %d steps, want 0: %+v", len(got), got)
	}
}

func TestParseSteps_StraySeparatorProducesNoEmptyStep(t *testing.T) {
	// A stray double comma (e.g. a trailing one, or an authoring slip) must
	// not produce a bogus empty step that could never be matched, which
	// would permanently block the whole command from ever completing.
	got := parseSteps(`D,,F`)

	if len(got) != 2 {
		t.Fatalf("parseSteps returned %d steps, want 2: %+v", len(got), got)
	}
}

func TestParseSteps_ChargedDollarRelease_ReadsTheModifiersInOrder(t *testing.T) {
	got := parseSteps(`~30$B, F, a`)
	if len(got) != 3 {
		t.Fatalf("parseSteps returned %d steps, want 3: %+v", len(got), got)
	}
	want := step{hasDir: true, dirs: directionSet{back: true}, dollar: true, dirTilde: true, dirCharge: 30}
	if !stepEqual(got[0], want) {
		t.Errorf("step 0 = %+v, want %+v", got[0], want)
	}
}

func TestParseSteps_TildeOnOneButtonOfTwo_ReleasesOnlyThatOne(t *testing.T) {
	got := parseSteps(`~x+y`)
	want := step{buttons: []stepButton{{name: "x", tilde: true}, {name: "y"}}}
	if len(got) != 1 || !stepEqual(got[0], want) {
		t.Errorf("parseSteps = %+v, want [%+v]", got, want)
	}
}

func TestParseSteps_RepeatedDirection_ExpandsToReleaseAndPress(t *testing.T) {
	got := parseSteps(`F, F`)
	f := directionSet{forward: true}
	want := []step{
		{hasDir: true, dirs: f},
		{hasDir: true, dirs: f, dirTilde: true, greater: true},
		{hasDir: true, dirs: f, greater: true},
	}
	if len(got) != len(want) {
		t.Fatalf("parseSteps returned %d steps, want 3: %+v", len(got), got)
	}
	for i := range want {
		if !stepEqual(got[i], want[i]) {
			t.Errorf("step %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseSteps_StrictRepeat_IsNotExpanded(t *testing.T) {
	if got := parseSteps(`F, >F`); len(got) != 2 {
		t.Errorf("parseSteps(F, >F) returned %d steps, want 2: %+v", len(got), got)
	}
}

func TestParseSteps_TildeWithoutAChargeTime_HasChargeZero(t *testing.T) {
	for _, in := range []string{"~B", "~0B"} {
		got := parseSteps(in)
		want := step{hasDir: true, dirs: directionSet{back: true}, dirTilde: true}
		if len(got) != 1 || !stepEqual(got[0], want) {
			t.Errorf("parseSteps(%q) = %+v, want [%+v]", in, got, want)
		}
	}
}

// stepEqual compares two step values for the purpose of these tests --
// slice equality (buttons) needs element-wise comparison, so a plain ==
// isn't available on step.
func stepEqual(a, b step) bool {
	if a.hasDir != b.hasDir || a.dirs != b.dirs || a.hold != b.hold || a.dollar != b.dollar ||
		a.greater != b.greater || a.dirTilde != b.dirTilde || a.dirCharge != b.dirCharge {
		return false
	}
	if len(a.buttons) != len(b.buttons) {
		return false
	}
	for i := range a.buttons {
		if a.buttons[i] != b.buttons[i] {
			return false
		}
	}
	return true
}
