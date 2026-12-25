package input

import (
	"maps"
	"math/rand"
	"slices"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/match"
)

// qcfCommands mirrors character/cmd's own real sample.cmd fixture
// (backlog item 008's own "Done" example): a single "QCF_a" command --
// quarter-circle-forward plus the "a" punch button -- with a 15-tick
// recognition window and a 1-tick post-match buffer.
func qcfCommands() cmd.CommandFile {
	return cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{
			{Name: "QCF_a", Input: "~D, DF, F, a"},
		},
	}
}

func TestStep_ExactQuarterCircleForwardSequence_RecognizesTheCommand(t *testing.T) {
	cmds := qcfCommands()
	s := State{}

	// Tick 0: D. Tick 1: DF. Tick 2: F. Tick 3: press "a" (neutral stick).
	ticks := []TickInput{
		{Down: true},
		{Down: true, Right: true},
		{Right: true},
		{Buttons: map[string]bool{"a": true}},
	}

	var active map[string]bool
	for i, in := range ticks {
		s, active = Step(s, i, match.FacingRight, in, cmds)
	}

	if !active["QCF_a"] {
		t.Errorf("QCF_a not recognized after the exact sequence completed; active = %+v", active)
	}
}

func TestStep_SequenceMissingTheFinalDirection_NeverRecognizesTheCommand(t *testing.T) {
	cmds := qcfCommands()
	s := State{}

	// D, DF, then straight to the button -- skips the required "F" step,
	// which is close to (but not) the real command.
	ticks := []TickInput{
		{Down: true},
		{Down: true, Right: true},
		{Buttons: map[string]bool{"a": true}},
	}

	var active map[string]bool
	for i, in := range ticks {
		s, active = Step(s, i, match.FacingRight, in, cmds)
	}

	if active["QCF_a"] {
		t.Errorf("QCF_a incorrectly recognized from a sequence missing its final direction step")
	}
}

func TestStep_SequenceCompletedAfterTheBufferWindowElapses_NeverRecognizesTheCommand(t *testing.T) {
	cmds := qcfCommands() // Defaults.Time = 15
	s := State{}

	s, _ = Step(s, 0, match.FacingRight, TickInput{Down: true}, cmds)

	// Nothing happens for longer than the 15-tick recognition window --
	// the partial progress must be abandoned, not left waiting forever.
	for tick := 1; tick <= 16; tick++ {
		s, _ = Step(s, tick, match.FacingRight, TickInput{}, cmds)
	}

	// Now finish the sequence -- too late, the window already elapsed.
	var active map[string]bool
	s, _ = Step(s, 17, match.FacingRight, TickInput{Down: true, Right: true}, cmds)
	s, _ = Step(s, 18, match.FacingRight, TickInput{Right: true}, cmds)
	_, active = Step(s, 19, match.FacingRight, TickInput{Buttons: map[string]bool{"a": true}}, cmds)

	if active["QCF_a"] {
		t.Errorf("QCF_a incorrectly recognized after its recognition window (%d ticks) had already elapsed", cmds.Defaults.Time)
	}
}

func TestStep_RawRightWithFighterFacingLeft_CountsAsForward(t *testing.T) {
	// .cmd command strings are authored relative to the fighter's own
	// facing (F = forward, whichever way that currently is) -- a fighter
	// facing left must read a raw Left press as "forward", not "back".
	cmds := qcfCommands()
	s := State{}

	ticks := []TickInput{
		{Down: true},
		{Down: true, Left: true},
		{Left: true},
		{Buttons: map[string]bool{"a": true}},
	}

	var active map[string]bool
	for i, in := range ticks {
		s, active = Step(s, i, match.FacingLeft, in, cmds)
	}

	if !active["QCF_a"] {
		t.Errorf("QCF_a not recognized from a facing-left fighter's raw-left quarter circle; active = %+v", active)
	}
}

// Ikemen GO's Command.Step takes one off the buffer time before it matches and
// sets it to buffer.time on the completing tick (input.go:2557-2559, 2707); the
// command reads active while that time is above 0 (input.go:3070), so a
// buffer.time of 1 lasts the completing tick only.
func TestStep_RecognizedCommandStaysActiveOnlyForItsBufferWindow(t *testing.T) {
	cmds := qcfCommands() // Defaults.BufferTime = 1
	s := State{}

	ticks := []TickInput{
		{Down: true},
		{Down: true, Right: true},
		{Right: true},
		{Buttons: map[string]bool{"a": true}},
	}
	var active map[string]bool
	for i, in := range ticks {
		s, active = Step(s, i, match.FacingRight, in, cmds)
	}
	if !active["QCF_a"] {
		t.Fatalf("QCF_a not recognized at the completing tick; active = %+v", active)
	}

	_, active = Step(s, len(ticks), match.FacingRight, TickInput{}, cmds)
	if active["QCF_a"] {
		t.Errorf("QCF_a still active the tick after the completing tick with a buffer time of 1; active = %+v", active)
	}
}

// How many ticks a tapped command "a" reads active from its completing tick,
// for a buffer.time and a [Defaults] buffer time (0 when the file gives none).
func tapActiveTicks(buffer, defaultBuffer int) int {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: defaultBuffer},
		Commands: []cmd.Command{{Name: "tap", Input: "a", BufferTime: buffer}},
	}
	s := State{}
	count := 0
	for i := range 10 {
		in := TickInput{}
		if i == 0 {
			in.Buttons = map[string]bool{"a": true}
		}
		var active map[string]bool
		s, active = Step(s, i, match.FacingRight, in, cmds)
		if active["tap"] {
			count++
		}
	}
	return count
}

// buffer.time 3 reads active on the completing tick and the two after it
// (input.go:2557-2559, 2707, 3070).
func TestStep_BufferTimeOfThreeKeepsTheCommandActiveForThreeTicks(t *testing.T) {
	if got := tapActiveTicks(3, 1); got != 3 {
		t.Errorf("a command with buffer.time 3 read active for %d ticks, want 3", got)
	}
}

// A [Defaults] buffer time applies to a command that gives none
// (compiler.go:8730).
func TestStep_DefaultsBufferTimeAppliesToACommandWithNone(t *testing.T) {
	if got := tapActiveTicks(0, 2); got != 2 {
		t.Errorf("a command taking the default buffer time 2 read active for %d ticks, want 2", got)
	}
}

// buffer.time is at least 1 (compiler.go:8745-8746): without any buffer time
// the command still reads active on its completing tick.
func TestStep_NoBufferTimeStillReadsActiveOnTheCompletingTick(t *testing.T) {
	if got := tapActiveTicks(0, 0); got != 1 {
		t.Errorf("a command with no buffer time read active for %d ticks, want 1", got)
	}
}

func TestStep_MultipleCommands_AreTrackedIndependently(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{
			{Name: "holdback", Input: "B"},
			{Name: "holdfwd", Input: "F"},
		},
	}
	s := State{}

	_, active := Step(s, 0, match.FacingRight, TickInput{Left: true}, cmds)

	if !active["holdback"] {
		t.Errorf("holdback not recognized while holding back; active = %+v", active)
	}
	if active["holdfwd"] {
		t.Errorf("holdfwd incorrectly recognized while holding back, not forward; active = %+v", active)
	}
}

// kfmDashCommands are kfm.cmd's own "FF" (F, F within 10 ticks) and
// "holdfwd" (/$F) commands (testdata/reference/chars/kfm/kfm.cmd:248-251,
// 312-314).
func kfmDashCommands() cmd.CommandFile {
	return cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{
			{Name: "FF", Input: "F, F", Time: 10},
			{Name: "holdfwd", Input: "/$F", Time: 1},
		},
	}
}

func TestStep_ForwardHeldWithoutRelease_IsOnePressNotADoubleTap(t *testing.T) {
	// Ikemen GO input.go:2621-2625: a step without "/" matches only on the
	// tick its key becomes pressed (State == 1); "/" matches while held.
	cmds := kfmDashCommands()
	s := State{}
	var active map[string]bool
	for tick := 0; tick < 6; tick++ {
		s, active = Step(s, tick, match.FacingRight, TickInput{Right: true}, cmds)
		if active["FF"] {
			t.Fatalf("tick %d: FF recognized while forward is only held", tick)
		}
		if !active["holdfwd"] {
			t.Fatalf("tick %d: holdfwd not recognized while forward is held", tick)
		}
	}
}

func TestStep_ForwardTappedTwice_IsADoubleTap(t *testing.T) {
	cmds := kfmDashCommands()
	s := State{}
	var active map[string]bool
	for tick, in := range []TickInput{{Right: true}, {}, {Right: true}} {
		s, active = Step(s, tick, match.FacingRight, in, cmds)
	}
	if !active["FF"] {
		t.Errorf("FF not recognized after forward, neutral, forward; active = %+v", active)
	}
}

// Two [Command] blocks named alike are alternatives (Ikemen GO keeps one
// Command per block): each has its own progress, and either activates the
// name. A shorter one used to read the longer one's step and panic (backlog
// item 038; Arale, Necro, Fiona Belli).
func TestStep_SameNameAlternativesKeepTheirOwnProgress(t *testing.T) {
	cmds := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{
		{Name: "fireball", Input: "~D, F, x"},
		{Name: "fireball", Input: "~D, DF, F, x"},
	}}
	var st State
	feed := func(seq []TickInput) bool {
		active := false
		for i, in := range seq {
			var a map[string]bool
			st, a = Step(st, i+1, match.FacingRight, in, cmds)
			active = active || a["fireball"]
		}
		return active
	}
	down, df, fwd := TickInput{Down: true}, TickInput{Down: true, Right: true}, TickInput{Right: true}
	x := TickInput{Right: true, Buttons: map[string]bool{"x": true}}
	if !feed([]TickInput{{}, down, df, fwd, x}) {
		t.Error("the long alternative did not activate the name")
	}
	st = State{}
	if !feed([]TickInput{{}, down, {}, fwd, x}) {
		t.Error("the short alternative did not activate the name")
	}
}

// input.go:901-960: "$F" holds on F, UF and DF; plain "F" only on F.
func TestStep_DollarDirectionsIgnoreTheOtherDirections(t *testing.T) {
	cf := cmd.CommandFile{Commands: []cmd.Command{
		{Name: "holdfwd", Input: "/$F", Time: 1},
		{Name: "plainfwd", Input: "/F", Time: 1},
		{Name: "holddown", Input: "/$D", Time: 1},
	}}
	cases := []struct {
		in   TickInput
		want map[string]bool
	}{
		{TickInput{Right: true}, map[string]bool{"holdfwd": true, "plainfwd": true}},
		{TickInput{Up: true, Right: true}, map[string]bool{"holdfwd": true}},
		{TickInput{Down: true, Left: true}, map[string]bool{"holddown": true}},
	}
	for _, c := range cases {
		var st State
		var act map[string]bool
		for tick := 1; tick <= 2; tick++ {
			st, act = Step(st, tick, match.FacingRight, c.in, cf)
		}
		for _, name := range []string{"holdfwd", "plainfwd", "holddown"} {
			if act[name] != c.want[name] {
				t.Errorf("%+v: %s = %v, want %v", c.in, name, act[name], c.want[name])
			}
		}
	}
}

// feedTicks runs seq through Step, one tick per element from tick 1, and
// returns, per tick, whether the command name is active.
func feedTicks(cmds cmd.CommandFile, name string, seq []TickInput) []bool {
	var st State
	out := make([]bool, len(seq))
	for i, in := range seq {
		var act map[string]bool
		st, act = Step(st, i+1, match.FacingRight, in, cmds)
		out[i] = act[name]
	}
	return out
}

// repeat returns n copies of in.
func repeat(n int, in TickInput) []TickInput {
	out := make([]TickInput, n)
	for i := range out {
		out[i] = in
	}
	return out
}

func seqOf(parts ...[]TickInput) []TickInput {
	var out []TickInput
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func btn(names ...string) TickInput {
	in := TickInput{Buttons: map[string]bool{}}
	for _, n := range names {
		in.Buttons[n] = true
	}
	return in
}

func oneCommand(input string) cmd.CommandFile {
	return cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "c", Input: input}},
	}
}

// firstActive returns the 1-based tick of the first active tick, 0 if none.
func firstActive(active []bool) int {
	for i, a := range active {
		if a {
			return i + 1
		}
	}
	return 0
}

// Ikemen GO input.go:1323-1330 (release button state), 2616-2625: "~a" is
// true on the tick a is released, after the tick-1 press and the held
// tick 2 left it false.
func TestStep_ReleaseButton_MatchesOnReleaseNotOnPress(t *testing.T) {
	got := firstActive(feedTicks(oneCommand("~a"), "c", seqOf(repeat(2, btn("a")), repeat(2, TickInput{}))))
	if got != 3 {
		t.Errorf("~a first active on tick %d, want 3 (the release)", got)
	}
}

// Charge: StateCharge (input.go:1818-1822) is the key's previous buffer, the
// number of ticks it was held before the release tick.
func TestStep_ReleaseButtonWithChargeTime_NeedsThatManyTicksHeld(t *testing.T) {
	cmds := oneCommand("~30a")
	cases := []struct {
		held int
		want int // first active tick, 0 for never
	}{
		{29, 0},
		{30, 31},
		{45, 46},
	}
	for _, c := range cases {
		got := firstActive(feedTicks(cmds, "c", seqOf(repeat(c.held, btn("a")), repeat(3, TickInput{}))))
		if got != c.want {
			t.Errorf("~30a after a %d-tick hold: first active tick %d, want %d", c.held, got, c.want)
		}
	}
}

// ~D leaves the exclusive-D state when DF is reached (input.go:981-989), so
// the quarter circle's window runs from that tick, not from the D press.
func TestStep_QuarterCircleAfterALongDownHold_CountsFromTheRelease(t *testing.T) {
	cmds := qcfCommands() // Time 15
	seq := seqOf(
		repeat(20, TickInput{Down: true}),
		[]TickInput{{Down: true, Right: true}, {Right: true}, btn("a")},
	)
	got := firstActive(feedTicks(cmds, "QCF_a", seq))
	if got != 23 {
		t.Errorf("QCF_a first active on tick %d, want 23", got)
	}
}

// "~30B, F, a" (back charged 30 ticks, forward, a): the charge counts the
// ticks B was held before it was released (input.go:1532-1541).
func TestStep_ChargeBackForwardButton_NeedsTheCharge(t *testing.T) {
	cmds := oneCommand("~30B, F, a")
	back, fwd := TickInput{Left: true}, TickInput{Right: true}
	cases := []struct {
		name string
		seq  []TickInput
		want int
	}{
		{"30 ticks, then forward, then a", seqOf(repeat(30, back), repeat(2, fwd), []TickInput{{Right: true, Buttons: map[string]bool{"a": true}}}), 33},
		{"30 ticks, neutral, forward, a", seqOf(repeat(30, back), repeat(2, TickInput{}), repeat(2, fwd), []TickInput{{Right: true, Buttons: map[string]bool{"a": true}}}), 35},
		{"29 ticks, then forward, then a", seqOf(repeat(29, back), repeat(2, fwd), []TickInput{{Right: true, Buttons: map[string]bool{"a": true}}}), 0},
		{"no charge", seqOf(repeat(2, fwd), []TickInput{{Right: true, Buttons: map[string]bool{"a": true}}}), 0},
	}
	for _, c := range cases {
		if got := firstActive(feedTicks(cmds, "c", c.seq)); got != c.want {
			t.Errorf("%s: first active tick %d, want %d", c.name, got, c.want)
		}
	}
}

// input.go:901-960: "$F" counts from the last change of any direction, so F
// held through the release of D is a fresh "$F" on the tick of the release: kfm's
// blocking, "$F, x", is recognised by x pressed the tick D is let go while F stays
// held. F held alone, with no direction changing, is not.
func TestStep_DollarDirectionCountsFromTheLastChangeOfAnyDirection(t *testing.T) {
	downForward := TickInput{Down: true, Right: true}
	forwardX := TickInput{Right: true, Buttons: map[string]bool{"x": true}}
	blocking := cmd.CommandFile{Commands: []cmd.Command{{Name: "c", Input: "$F, x", Time: 3}}}
	fromDownForward := seqOf(repeat(10, downForward), []TickInput{forwardX})
	if got := firstActive(feedTicks(blocking, "c", fromDownForward)); got != 11 {
		t.Errorf("$F, x with D let go as x is pressed: first active tick %d, want 11", got)
	}
	fromForward := seqOf(repeat(10, TickInput{Right: true}), []TickInput{forwardX})
	if got := firstActive(feedTicks(blocking, "c", fromForward)); got != 0 {
		t.Errorf("$F, x with F held alone for 10 ticks: first active tick %d, want never", got)
	}
}

// Down-back held 30 ticks: the strict ~30B loses its charge as D is released
// on the same tick (input.go:1532-1541, conflict), while ~30$B counts B alone
// (input.go:1428-1434).
func TestStep_ChargeHeldWithADiagonal_CountsOnlyWithDollar(t *testing.T) {
	downBack := TickInput{Down: true, Left: true}
	finish := seqOf(repeat(30, downBack), repeat(2, TickInput{Right: true}), []TickInput{{Right: true, Buttons: map[string]bool{"a": true}}})
	if got := firstActive(feedTicks(oneCommand("~30$B, F, a"), "c", finish)); got != 33 {
		t.Errorf("~30$B, F, a: first active tick %d, want 33", got)
	}
	if got := firstActive(feedTicks(oneCommand("~30B, F, a"), "c", finish)); got != 0 {
		t.Errorf("~30B, F, a after a down-back charge: first active tick %d, want never", got)
	}
}

// ">" (input.go:1868-1930, 2661-2667): any other key pressed or released on
// the tick the step is checked cancels the previous step.
func TestStep_StrictStep_FailsWhenAnotherInputLandsBetween(t *testing.T) {
	cmds := oneCommand("x, >y")
	cases := []struct {
		name string
		seq  []TickInput
		want int
	}{
		{"y right after x", []TickInput{btn("x"), btn("x", "y")}, 2},
		{"quiet ticks between", []TickInput{btn("x"), btn("x"), btn("x"), btn("x", "y")}, 4},
		{"z pressed between", []TickInput{btn("x"), btn("x", "z"), btn("x", "z", "y")}, 0},
		{"x released between", []TickInput{btn("x"), {}, btn("y")}, 0},
	}
	for _, c := range cases {
		if got := firstActive(feedTicks(cmds, "c", c.seq)); got != c.want {
			t.Errorf("%s: first active tick %d, want %d", c.name, got, c.want)
		}
	}
}

// The same sequences without ">" keep matching: the strictness is the
// modifier's, not a change to plain steps.
func TestStep_PlainStep_ToleratesAnotherInputBetween(t *testing.T) {
	seq := []TickInput{btn("x"), btn("x", "z"), btn("x", "z", "y")}
	if got := firstActive(feedTicks(oneCommand("x, y"), "c", seq)); got != 3 {
		t.Errorf("x, y first active tick %d, want 3", got)
	}
}

// Repeated directions are expanded to "F, >~F, >F" (AutoGreaterExpand,
// input.go:2415-2466): F, up-forward, F is not a double tap, F, neutral, F is.
func TestStep_RepeatedDirection_NeedsAReleaseBetween(t *testing.T) {
	cmds := oneCommand("F, F")
	f, uf := TickInput{Right: true}, TickInput{Up: true, Right: true}
	if got := firstActive(feedTicks(cmds, "c", []TickInput{f, {}, f})); got != 3 {
		t.Errorf("F, neutral, F: first active tick %d, want 3", got)
	}
	if got := firstActive(feedTicks(cmds, "c", []TickInput{f, uf, f})); got != 0 {
		t.Errorf("F, UF, F: first active tick %d, want never", got)
	}
}

// ~DF is the strict hold of DF negated once both axes are leaving
// (input.go:1105-1120): it fires on the tick down-forward ends, whether both
// axes are let go (tick 4) or one stays held and the stick falls to D (DF to
// D, F released on tick 4), and not while DF is still held.
func TestStep_ReleaseDiagonal_MatchesWhenTheDiagonalEnds(t *testing.T) {
	cmds := oneCommand("~DF")
	df := TickInput{Down: true, Right: true}
	got := firstActive(feedTicks(cmds, "c", seqOf(repeat(3, df), repeat(2, TickInput{}))))
	if got != 4 {
		t.Errorf("~DF first active tick %d, want 4", got)
	}
}

// A first step matching again leaves the further attempt running (Ikemen GO
// keeps each completed step apart, input.go:2589-2686): x, y, x, z still
// completes "x, y, z".
func TestStep_FirstStepRepeatedMidSequence_KeepsTheFurtherProgress(t *testing.T) {
	seq := []TickInput{btn("x"), btn("y"), btn("x"), btn("z")}
	if got := firstActive(feedTicks(oneCommand("x, y, z"), "c", seq)); got != 4 {
		t.Errorf("x, y, z after x, y, x, z: first active tick %d, want 4", got)
	}
}

// The quarter circle let go to neutral between its directions: each end of
// a direction is a "~D" release again, which must not lose the progress.
func TestStep_QuarterCircleThroughNeutralTicks_StillCompletes(t *testing.T) {
	d, df, f := TickInput{Down: true}, TickInput{Down: true, Right: true}, TickInput{Right: true}
	seq := seqOf(repeat(2, d), repeat(1, TickInput{}), repeat(2, df), repeat(1, TickInput{}), repeat(2, f), repeat(1, TickInput{}), repeat(2, btn("a")))
	if got := firstActive(feedTicks(qcfCommands(), "QCF_a", seq)); got != 10 {
		t.Errorf("QCF_a first active tick %d, want 10", got)
	}
}

// A completed step waits at most the recognition window for the next one
// (stepTimers, input.go:2566-2580): a step 0 that matched again does not keep
// an older attempt alive.
func TestStep_StepOlderThanTheWindow_IsNotKeptByAnotherFirstStep(t *testing.T) {
	cmds := cmd.CommandFile{Commands: []cmd.Command{{Name: "c", Input: "x, y, z", Time: 3}}}
	// x (1), y (2), x (4) restarts the window at 4, z (6): the y of tick 2 is
	// 4 ticks old, past Time 3, so only the x of tick 4 is left, at step 1.
	seq := []TickInput{btn("x"), btn("y"), {}, btn("x"), {}, btn("z")}
	if got := firstActive(feedTicks(cmds, "c", seq)); got != 0 {
		t.Errorf("x, y, z first active tick %d, want never", got)
	}
}

func TestStep_ReleaseDiagonalIntoACardinal_MatchesWhenTheDiagonalEnds(t *testing.T) {
	df, d := TickInput{Down: true, Right: true}, TickInput{Down: true}
	got := firstActive(feedTicks(oneCommand("~DF"), "c", seqOf(repeat(3, df), repeat(2, d))))
	if got != 4 {
		t.Errorf("~DF on DF, DF, DF, D: first active tick %d, want 4", got)
	}
}

// ">" looks at directions too (input.go:1894-1920): a direction pressed or
// released on the step's tick, that the step does not name, drops the progress.
func TestStep_StrictStep_FailsOnADirectionChangedBetween(t *testing.T) {
	cmds := oneCommand("x, >y")
	right := func(in TickInput) TickInput { in.Right = true; return in }
	cases := []struct {
		name string
		seq  []TickInput
		want int
	}{
		{"direction pressed between", []TickInput{btn("x"), right(btn("x")), right(btn("x", "y"))}, 0},
		{"direction held through", []TickInput{right(btn("x")), right(btn("x")), right(btn("x", "y"))}, 3},
		{"held direction released between", []TickInput{right(btn("x")), btn("x"), btn("x", "y")}, 0},
	}
	for _, c := range cases {
		if got := firstActive(feedTicks(cmds, "c", c.seq)); got != c.want {
			t.Errorf("%s: first active tick %d, want %d", c.name, got, c.want)
		}
	}
}

// A lone direction release between direction steps: "D, >B" fails when D is
// let go before B, "D, >~D" is the step that names that release.
func TestStep_StrictDirectionStep_FailsOnALoneRelease(t *testing.T) {
	d, b := TickInput{Down: true}, TickInput{Left: true}
	if got := firstActive(feedTicks(oneCommand("D, >B"), "c", []TickInput{d, {}, b})); got != 0 {
		t.Errorf("D, >B on D, neutral, B: first active tick %d, want never", got)
	}
	if got := firstActive(feedTicks(oneCommand("D, >~D"), "c", []TickInput{d, {}})); got != 2 {
		t.Errorf("D, >~D on D, neutral: first active tick %d, want 2", got)
	}
}

// A charge time of 1 or less is no condition (input.go:2628, "chargetime > 1"):
// ~2a needs 2 ticks held, ~1a and ~a fire after one.
func TestStep_SmallChargeTime_ThresholdIsAboveOne(t *testing.T) {
	for _, c := range []struct {
		input string
		held  int
		want  int
	}{
		{"~2a", 1, 0},
		{"~2a", 2, 3},
		{"~1a", 1, 2},
		{"~a", 1, 2},
	} {
		got := firstActive(feedTicks(oneCommand(c.input), "c", seqOf(repeat(c.held, btn("a")), repeat(2, TickInput{}))))
		if got != c.want {
			t.Errorf("%s held %d: first active tick %d, want %d", c.input, c.held, got, c.want)
		}
	}
}

// Step allocates its progress slice and the active map, and nothing for the
// attempts it keeps from tick to tick.
func TestStep_RunningAttempts_DoNotAllocateEachTick(t *testing.T) {
	cmds := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{
		{Name: "a", Input: "~D, DF, F, a"},
		{Name: "b", Input: "x, y, z"},
	}}
	var st State
	st, _ = Step(st, 1, match.FacingRight, btn("x"), cmds)
	st, _ = Step(st, 2, match.FacingRight, TickInput{Down: true}, cmds)
	st, _ = Step(st, 3, match.FacingRight, TickInput{}, cmds) // attempts running on both commands
	tick := 4
	allocs := testing.AllocsPerRun(8, func() {
		st, _ = Step(st, tick, match.FacingRight, TickInput{}, cmds)
		tick++
	})
	if allocs > 2 {
		t.Errorf("Step allocates %v per tick with attempts running, want at most 2 (progress, active)", allocs)
	}
}

// A WinMUGEN character's commands are buffered one tick longer when they
// complete during its hit pause (extratime of CommandList.Step, char.go:13977-13986,
// input.go:2707): the recorded match of Aino has "holdfwd" (/$F, buffer time 1)
// still active on the tick after the hit pause, when the key already points
// the other way.
func TestStepWith_ACommandCompletedWithExtraTimeStaysActiveOneTickLonger(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "holdfwd", Input: "/$F", Time: 1}},
	}
	for _, extra := range []int{0, 1} {
		s := State{}
		s, active := StepWith(s, 0, match.FacingRight, TickInput{Right: true}, cmds, Rules{ExtraBuffer: extra})
		if !active["holdfwd"] {
			t.Fatalf("extra %d: holdfwd not active on the tick F is held", extra)
		}
		_, active = StepWith(s, 1, match.FacingRight, TickInput{Left: true}, cmds, Rules{})
		if want := extra == 1; active["holdfwd"] != want {
			t.Errorf("extra %d: holdfwd active on the next tick = %v, want %v", extra, active["holdfwd"], want)
		}
	}
}

// A command completed during the hit pause keeps its whole buffer until the
// pause is over: CommandList.Step does not take a tick off the buffer while the
// player is frozen (input.go:2557-2559, hpbuf at char.go:13981), and adds the
// extra time to the buffer it sets (input.go:2707). The recorded match of Kira:
// "z" pressed on the second to last tick of a 6-tick pause is still recognized
// on the tick the pause ends, where "holdfwd" (a held key, buffer 1) too.
func TestStepWith_AFrozenTickDoesNotUseUpTheBufferOfACommand(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "z", Input: "z", Time: 1}},
	}
	frozen := Rules{ExtraBuffer: 2, FreezeBuffer: true}
	free := Rules{}
	steps := []struct {
		in    TickInput
		rules Rules
		want  bool
	}{
		{btn("z"), frozen, true},
		{TickInput{}, frozen, true},
		{TickInput{}, frozen, true},
		{TickInput{}, free, true},  // buffer 3 -> 2
		{TickInput{}, free, true},  // 2 -> 1
		{TickInput{}, free, false}, // 1 -> 0
	}
	var s State
	for tick, st := range steps {
		var active map[string]bool
		s, active = StepWith(s, tick, match.FacingRight, st.in, cmds, st.rules)
		if active["z"] != st.want {
			t.Errorf("tick %d: z active = %v, want %v", tick, active["z"], st.want)
		}
	}
}

// A command with no time of its own, in a file with no [Defaults] time, is
// recognized within 15 ticks, the default of Ikemen GO's command list
// (input.go:2731, compiler.go:8728-8734): the recorded match of Aino has
// "~D, DB, B, c" with neither, which Ikemen GO recognizes.
func TestStepWith_ACommandWithNoTimeAtAllIsRecognizedWithinFifteenTicks(t *testing.T) {
	cmds := cmd.CommandFile{Commands: []cmd.Command{{Name: "ab", Input: "a, b"}}}
	var s State
	s, _ = StepWith(s, 0, match.FacingRight, btn("a"), cmds, Rules{})
	for tick := 1; tick < 8; tick++ {
		s, _ = StepWith(s, tick, match.FacingRight, TickInput{}, cmds, Rules{})
	}
	_, active := StepWith(s, 8, match.FacingRight, btn("b"), cmds, Rules{})
	if !active["ab"] {
		t.Errorf("a then b 8 ticks later: ab not recognized, want it within the 15 ticks")
	}
	s = State{}
	s, _ = StepWith(s, 0, match.FacingRight, btn("a"), cmds, Rules{})
	for tick := 1; tick < 16; tick++ {
		s, _ = StepWith(s, tick, match.FacingRight, TickInput{}, cmds, Rules{})
	}
	_, active = StepWith(s, 16, match.FacingRight, btn("b"), cmds, Rules{})
	if active["ab"] {
		t.Errorf("a then b 16 ticks later: ab recognized, want the window of 15 to be over")
	}
}

// A "+" part that writes two keys without a "+" ("/$BD") is an error that a
// character without an ikemenversion ignores, and only its first key is read
// (input.go:2154-2178, 2266-2342, compiler.go:8752-8757): the recorded match of
// Aino has "holdbd" and "holdbu" (/$BD, /$BU) active while back alone is held.
func TestStepWith_APartWithTwoKeysReadsItsFirstKey(t *testing.T) {
	cases := []struct {
		name    string
		command string
		in      TickInput
	}{
		{"back-down read as back", "/$BD", TickInput{Left: true}},
		{"back-up read as back", "/$BU", TickInput{Left: true}},
		{"two buttons read as the first", "xy", btn("x")},
		{"down-back is still one diagonal", "/DB", TickInput{Left: true, Down: true}},
	}
	for _, c := range cases {
		cmds := cmd.CommandFile{
			Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
			Commands: []cmd.Command{{Name: "c", Input: c.command, Time: 1}},
		}
		_, active := StepWith(State{}, 0, match.FacingRight, c.in, cmds, Rules{})
		if !active["c"] {
			t.Errorf("%s: %q not active", c.name, c.command)
		}
	}
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "c", Input: "/DB", Time: 1}},
	}
	if _, active := StepWith(State{}, 0, match.FacingRight, TickInput{Left: true}, cmds, Rules{}); active["c"] {
		t.Errorf("/DB active with back alone: the diagonal must still need both keys")
	}
}

// A command made only of held keys is buffered for one tick, whatever the
// file's buffer time, for a character without an ikemenversion: the recorded
// match of C18 (buffer.time 3 in its [Defaults]) has "holdback" and the hold
// commands end the tick after the key is released, not two ticks later.
func TestStepWith_LegacyCharacterBuffersAHoldOnlyCommandForOneTick(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 3},
		Commands: []cmd.Command{{Name: "holdback", Input: "/$B", Time: 1}},
	}
	for _, legacy := range []bool{false, true} {
		s := State{}
		s, _ = StepWith(s, 0, match.FacingRight, TickInput{Left: true}, cmds, Rules{Legacy: legacy})
		s, active := StepWith(s, 1, match.FacingRight, TickInput{}, cmds, Rules{Legacy: legacy})
		if want := !legacy; active["holdback"] != want {
			t.Errorf("legacy %v: holdback active one tick after the release = %v, want %v", legacy, active["holdback"], want)
		}
	}
}

func TestStepWith_LegacyKeepsTheBufferTimeOfACommandWithAPressedStep(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 3},
		Commands: []cmd.Command{{Name: "tap", Input: "a", Time: 1}},
	}
	s := State{}
	s, _ = StepWith(s, 0, match.FacingRight, TickInput{Buttons: map[string]bool{"a": true}}, cmds, Rules{Legacy: true})
	_, active := StepWith(s, 1, match.FacingRight, TickInput{}, cmds, Rules{Legacy: true})
	if !active["tap"] {
		t.Error("a pressed command lost its buffer time of 3 for a legacy character")
	}
}

// A completed command clears the progress of the other commands of its name
// (CommandList.Step, input.go:2999-3016, ClearName, input.go:2980-2992): the
// "b, ~x" read before the press of x no longer ends when x is released, so a
// move written twice (with x pressed and with x released) comes out once.
func TestStep_ACommandOfTheSameNameCompleted_ClearsTheProgressOfTheOthers(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{
			{Name: "Ram", Input: "x"},
			{Name: "Ram", Input: "b, ~x"},
		},
	}
	ticks := []TickInput{
		{Buttons: map[string]bool{"b": true}},
		{Buttons: map[string]bool{"x": true}},
		{},
	}
	s := State{}
	var active []bool
	for i, in := range ticks {
		var a map[string]bool
		s, a = Step(s, i, match.FacingRight, in, cmds)
		active = append(active, a["Ram"])
	}
	want := []bool{false, true, false}
	for i := range want {
		if active[i] != want[i] {
			t.Errorf("tick %d: Ram active = %v, want %v (all ticks %v)", i, active[i], want[i], active)
		}
	}
}

func TestStep_ACommandOfAnotherNameCompleted_KeepsTheProgressOfTheOthers(t *testing.T) {
	cmds := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{
			{Name: "Press", Input: "x"},
			{Name: "Release", Input: "b, ~x"},
		},
	}
	ticks := []TickInput{
		{Buttons: map[string]bool{"b": true}},
		{Buttons: map[string]bool{"x": true}},
		{},
	}
	s := State{}
	var released bool
	for i, in := range ticks {
		var a map[string]bool
		s, a = Step(s, i, match.FacingRight, in, cmds)
		released = a["Release"]
	}
	if !released {
		t.Error("Release not recognized on the tick x is released: a command of another name must not clear it")
	}
}

// A command written "time = 0" has maxtime 0 in Ikemen GO: the steps done are
// dropped on the tick they are (curtime 0 < maxtime 0 is false, input.go:2698),
// so a command of several steps never completes by hand, which is how the
// "CPU1".."CPU50" commands of Baiken (time = 0, F, B, F) read true only when the
// computer's cheated command gives them. With a time of 1 the next tick still
// completes it.
func TestStep_AWrittenZeroTimeDropsTheStepsOnTheTickTheyAreDone(t *testing.T) {
	ticks := []TickInput{{Down: true}, {Buttons: map[string]bool{"a": true}}}
	for name, tc := range map[string]struct {
		command  cmd.Command
		defaults cmd.CommandDefaults
		want     bool
	}{
		"a time of 1": {cmd.Command{Time: 1}, cmd.CommandDefaults{Time: 15}, true},
		"no time written: the file's default of 15": {cmd.Command{}, cmd.CommandDefaults{Time: 15}, true},
		"a zero written":                       {cmd.Command{ZeroTime: true}, cmd.CommandDefaults{Time: 15}, false},
		"a zero written as the file's default": {cmd.Command{}, cmd.CommandDefaults{ZeroTime: true}, false},
		"a time over the default zero":         {cmd.Command{Time: 1}, cmd.CommandDefaults{ZeroTime: true}, true},
	} {
		tc.command.Name, tc.command.Input = "da", "D, a"
		cmds := cmd.CommandFile{Defaults: tc.defaults, Commands: []cmd.Command{tc.command}}
		s := State{}
		seen := false
		for i, in := range ticks {
			var active map[string]bool
			s, active = Step(s, i, match.FacingRight, in, cmds)
			seen = seen || active["da"]
		}
		if seen != tc.want {
			t.Errorf("%s: D then a on the next tick recognized = %v, want %v", name, seen, tc.want)
		}
	}
}

// The commands of a computer ignore the time of the whole command, the steps
// keeping their own (input.go:2694-2696): F on tick 0, B on 2 and F on 3 with
// a time of 2 leaves F, B, F recognized for the computer and dropped at tick 2
// for a player.
func TestStep_ACommandOfAComputerIsNotDroppedByTheTimeOfTheWholeCommand(t *testing.T) {
	ticks := []TickInput{{Right: true}, {}, {Left: true}, {Right: true}}
	for name, tc := range map[string]struct {
		ai   bool
		want bool
	}{"a player": {false, false}, "a computer": {true, true}} {
		cmds := cmd.CommandFile{Defaults: cmd.CommandDefaults{BufferTime: 1}, Commands: []cmd.Command{{Name: "fbf", Input: "F, B, F", Time: 2}}}
		s := State{}
		seen := false
		for i, in := range ticks {
			var active map[string]bool
			s, active = StepWith(s, i, match.FacingRight, in, cmds, Rules{AI: tc.ai})
			seen = seen || active["fbf"]
		}
		if seen != tc.want {
			t.Errorf("%s: recognized = %v, want %v", name, seen, tc.want)
		}
	}
}

// A tick on which no key has moved for a while skips the commands: the answer is the
// one of looking at each of them, whatever they are, a held release included.
func TestStepWith_NoKeyForTwoTicks_IsTheSameAsLookingAtEveryCommand(t *testing.T) {
	cmds := cmd.CommandFile{Commands: []cmd.Command{
		{Name: "press", Input: "a"}, {Name: "motion", Input: "~D, DF, F, x", Time: 20, BufferTime: 3},
		{Name: "charge", Input: "~10$B, F, a"}, {Name: "hold", Input: "/$F"}, {Name: "release", Input: "~a"},
		{Name: "strict", Input: "a, >~a"}, {Name: "nothing", Input: ""},
	}}
	heldRelease := cmd.CommandFile{Commands: append([]cmd.Command{{Name: "heldrelease", Input: "/~D"}, {Name: "heldbutton", Input: "/~a"}}, cmds.Commands...)}
	for name, file := range map[string]cmd.CommandFile{"no held release": cmds, "held releases": heldRelease} {
		rng := rand.New(rand.NewSource(3))
		var skipping, looking State
		var in TickInput
		skipped := 0
		for tick := 1; tick <= 4000; tick++ {
			if rng.Intn(6) == 0 {
				in = TickInput{}
				if rng.Intn(3) == 0 {
					in = TickInput{Down: rng.Intn(2) == 0, Right: rng.Intn(2) == 0, Left: rng.Intn(4) == 0, Buttons: map[string]bool{"a": rng.Intn(2) == 0, "x": rng.Intn(3) == 0}}
				}
			}
			var got, want map[string]bool
			if skipping.buf.cur.quiet() && !skipping.buffered {
				skipped++
			}
			skipping, got = StepWith(skipping, tick, match.FacingRight, in, file, Rules{})
			looking.buffered = true
			looking, want = StepWith(looking, tick, match.FacingRight, in, file, Rules{})
			if !maps.Equal(got, want) {
				t.Fatalf("%s: tick %d: commands %v, looking at each %v", name, tick, got, want)
			}
			if !slices.Equal(skipping.progress, looking.progress) || !slices.Equal(skipping.attempts, looking.attempts) {
				t.Fatalf("%s: tick %d: the progress differs", name, tick)
			}
		}
		// A held release is recognized as long as nothing is pressed.
		if name == "no held release" && skipped < 100 {
			t.Errorf("%s: %d quiet ticks of 4000, want more for the test to say something", name, skipped)
		}
	}
}

// Two direction keys in a step are two keys (ReadCommandSymbols, input.go:2145-2330): in "/$F+D" the D, which the
// "/" of the step holds too, has no "$", so it is down alone, never with forward. Dabura's holddiagfwd is written so.
func TestStep_TwoDirectionKeysOfAStepAreNotADiagonal(t *testing.T) {
	cmds := cmd.CommandFile{Commands: []cmd.Command{{Name: "both", Input: "/$F+D", Time: 1}, {Name: "diagonal", Input: "/$DF", Time: 1}, {Name: "loose", Input: "/$F+$D", Time: 1}}}
	var state State
	for tick := 1; tick <= 2; tick++ {
		var active map[string]bool
		state, active = Step(state, tick, match.FacingRight, TickInput{Down: true, Right: true}, cmds)
		if active["both"] || !active["diagonal"] || !active["loose"] {
			t.Errorf("tick %d, down and forward held: %v, want diagonal and loose only", tick, active)
		}
	}
}

// compiler.go:8745-8746: a "buffer.time = 0" written out is a buffer of 1, not the file's default.
func TestStep_AWrittenZeroBufferTimeIsABufferOfOne(t *testing.T) {
	for zero, want := range map[bool]bool{false: true, true: false} {
		cmds := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 5}, Commands: []cmd.Command{{Name: "a", Input: "a", ZeroBufferTime: zero}}}
		s, _ := Step(State{}, 0, match.FacingRight, TickInput{Buttons: map[string]bool{"a": true}}, cmds)
		if _, active := Step(s, 1, match.FacingRight, TickInput{}, cmds); active["a"] != want {
			t.Errorf("zero written %v: active on the tick after %v, want %v", zero, active["a"], want)
		}
	}
}

// A State stepped twice, as a saved one replayed is, gives the same both times: the first result does not write over
// the steps done of the saved one.
func TestStep_ASavedStateReplaysTheSame(t *testing.T) {
	cmds := cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{
		{Name: "xyz", Input: "x, y, z"},
		{Name: "ab", Input: "a, b"},
	}}
	st, _ := Step(State{}, 1, match.FacingRight, btn("x"), cmds)
	saved, _ := Step(st, 2, match.FacingRight, TickInput{}, cmds)
	play := func(second TickInput) map[string]bool {
		s, _ := Step(saved, 3, match.FacingRight, second, cmds)
		s, _ = Step(s, 4, match.FacingRight, TickInput{}, cmds)
		_, active := Step(s, 5, match.FacingRight, btn("z"), cmds)
		return active
	}
	with, without := play(btn("y")), play(TickInput{})
	if !with["xyz"] || without["xyz"] {
		t.Errorf("x, y, z recognised with y %v, and without it from the same saved state %v, want true and false", with["xyz"], without["xyz"])
	}
}
