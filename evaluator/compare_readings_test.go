//go:build comparereadings

package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// This comparison goes away with backlog item 146.

type fighterID struct{ slot, serial int }

// realFighters is what the tests give as the real fighters, by slot and serial. It returns what
// each reading said it read, as the moment was asked for it.
func realFighters(t *testing.T, real map[fighterID]Opponent) *[]Read {
	t.Helper()
	ResetReadings()
	var asked []Read
	Real.Opponent = func(slot, serial int) (Opponent, bool) {
		o, ok := real[fighterID{slot, serial}]
		return o, ok
	}
	Real.Moment = func(_ *Context, _ *Opponent, reads Read) string {
		asked = append(asked, reads)
		return "test moment"
	}
	t.Cleanup(func() { Real.Opponent, Real.Moment = nil, nil })
	return &asked
}

func playerAt(slot, stateNo int) Opponent {
	return Opponent{Valid: true, FighterState: match.FighterState{StateNo: stateNo}, Team: TeamInfo{Slot: slot}}
}

func readerAt(slot, stateNo int) *Context {
	ctx := &Context{}
	ctx.StateNo = stateNo
	ctx.Team.Slot = slot
	return ctx
}

func readInt(t *testing.T, expr string, ctx *Context) int {
	t.Helper()
	v, err := EvaluateMut(expr, ctx)
	if err != nil {
		t.Fatalf("%q: %v", expr, err)
	}
	return v.Int()
}

func TestReadings_ACopyEqualToTheRealFighter_GivesNoDifference(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	ctx := readerAt(0, 7)
	ctx.P2 = playerAt(1, 200)
	if got := readInt(t, "p2, StateNo", ctx); got != 200 {
		t.Fatalf("p2, StateNo = %d, want 200", got)
	}
	if groups := ReadingGroups(); len(groups) != 0 {
		t.Errorf("groups = %+v, want none", groups)
	}
}

func TestReadings_ACopyRefreshedTooEarly_IsNamedAndCounted(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	ctx := readerAt(0, 7)
	ctx.GameTime = 12
	ctx.P2 = playerAt(1, 20)
	for range 2 {
		if got := readInt(t, "p2, StateNo", ctx); got != 20 {
			t.Fatalf("p2, StateNo = %d, the copy's 20 is what is read", got)
		}
	}
	groups := ReadingGroups()
	if len(groups) != 1 {
		t.Fatalf("groups = %+v, want one", groups)
	}
	g := groups[0]
	if g.Trigger != "stateno" || g.Redirection != "p2" || g.Moment != "test moment" || g.Cause != CauseDiffers {
		t.Errorf("group = %+v, want stateno, p2, test moment, %q", g.ReadingKey, CauseDiffers)
	}
	if g.Count != 2 || g.FirstTick != 12 {
		t.Errorf("count %d, first tick %d, want 2 and 12", g.Count, g.FirstTick)
	}
	if g.Copy.Int() != 20 || g.Direct.Int() != 200 {
		t.Errorf("values copy %v, direct %v, want 20 and 200", g.Copy, g.Direct)
	}
	if g.Fields["FighterState.StateNo"] != 2 {
		t.Errorf("fields = %v, want FighterState.StateNo twice", g.Fields)
	}
}

func TestReadings_ANestedRedirection_NamesEveryStep(t *testing.T) {
	helper := playerAt(1, 0)
	helper.IsHelper, helper.HelperSerial = true, 4
	staleRoot, realRoot := playerAt(1, 20), playerAt(1, 200)
	helper.RootSnap = &staleRoot
	realHelper := helper
	realHelper.RootSnap = &realRoot
	realFighters(t, map[fighterID]Opponent{{1, 0}: realRoot, {1, 4}: realHelper})
	ctx := readerAt(0, 7)
	ctx.P2 = helper
	if got := readInt(t, "p2, root, StateNo", ctx); got != 20 {
		t.Fatalf("p2, root, StateNo = %d, the copy's 20 is what is read", got)
	}
	groups := ReadingGroups()
	if len(groups) != 1 || groups[0].Redirection != "p2>root" || groups[0].Trigger != "stateno" || groups[0].Direct.Int() != 200 {
		t.Errorf("groups = %+v, want one: p2>root, stateno, direct 200", groups)
	}
}

func TestReadings_ARedirectionBackToTheReader_ReadsTheReaderAsItIs(t *testing.T) {
	enemy := playerAt(1, 200)
	enemy.Side = match.SideP2
	realFighters(t, map[fighterID]Opponent{{1, 0}: enemy})
	ctx := readerAt(0, 7)
	ctx.P2 = enemy
	if got := readInt(t, "enemy, enemy, StateNo", ctx); got != 7 {
		t.Fatalf("enemy, enemy, StateNo = %d, want the reader's 7", got)
	}
	if groups := ReadingGroups(); len(groups) != 0 {
		t.Errorf("groups = %+v, want none", groups)
	}
}

func TestReadings_AHelperThatIsNoMoreThere_IsReportedAndStillRead(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{})
	ctx := readerAt(0, 7)
	gone := playerAt(0, 300)
	gone.IsHelper, gone.HelperSerial, gone.HelperID = true, 3, 9
	ctx.Helpers = []Opponent{gone}
	if got := readInt(t, "helper(9), StateNo", ctx); got != 300 {
		t.Fatalf("helper(9), StateNo = %d, the copy's 300 is what is read", got)
	}
	groups := ReadingGroups()
	if len(groups) != 1 || groups[0].Cause != CauseGone || groups[0].Count != 1 {
		t.Fatalf("groups = %+v, want one of cause %q", groups, CauseGone)
	}
	if groups[0].Fields["helper 3 of slot 0"] != 1 {
		t.Errorf("the fighter that is gone is not named: %+v", groups[0].Fields)
	}
}

func TestReadings_ATriggerThatReadsAnotherFighter_IsComparedWithNoRedirection(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	ctx := readerAt(0, 7)
	ctx.GameTime = 12
	ctx.P2 = playerAt(1, 20)
	if got := readInt(t, "P2StateNo", ctx); got != 20 {
		t.Fatalf("P2StateNo = %d, the copy's 20 is what is read", got)
	}
	groups := ReadingGroups()
	if len(groups) != 1 {
		t.Fatalf("groups = %+v, want one", groups)
	}
	g := groups[0]
	if g.Trigger != "p2stateno" || g.Redirection != NoRedirection || g.Cause != CauseDiffers || g.Count != 1 {
		t.Errorf("group = %+v, want p2stateno, %q, %q, once", g, NoRedirection, CauseDiffers)
	}
	if g.Copy.Int() != 20 || g.Direct.Int() != 200 || g.FirstTick != 12 {
		t.Errorf("values copy %v, direct %v, tick %d, want 20, 200, 12", g.Copy, g.Direct, g.FirstTick)
	}
	if g.Fields["FighterState.StateNo"] != 1 {
		t.Errorf("fields = %v, want FighterState.StateNo once", g.Fields)
	}
}

func TestReadings_ATriggerThatReadsOnlyTheFighter_IsNotCompared(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	ctx := readerAt(0, 7)
	ctx.P2 = playerAt(1, 20)
	for _, expr := range []string{"StateNo", "Life", "Ctrl", "StateNo + 1", "Pos X"} {
		readInt(t, expr, ctx)
	}
	if comparer.compared != 0 {
		t.Errorf("%d readings compared, want none", comparer.compared)
	}
}

func TestReadings_ATriggerReadInsideAnotherCompared_IsComparedOnce(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	cases := map[string]string{
		"as the argument of a trigger":    "NumTarget(P2StateNo)",
		"behind a redirection to itself":  "player(1), P2StateNo",
		"as the index of a redirection":   "enemy(P2StateNo), StateNo",
		"in the comparison of a type":     "P2StateType = S",
		"inside an expression":            "P2StateNo + P2StateNo",
		"as the argument of another call": "Abs(P2StateNo)",
	}
	want := map[string]int{"inside an expression": 2}
	for name, expr := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := readerAt(0, 7)
			ctx.P2 = playerAt(1, 20)
			comparer.compared = 0
			if _, err := EvaluateMut(expr, ctx); err != nil {
				t.Fatalf("%q: %v", expr, err)
			}
			if comparer.compared != max(want[name], 1) {
				t.Errorf("%q: %d readings compared, want %d", expr, comparer.compared, max(want[name], 1))
			}
		})
	}
}

func TestReadings_WhatAReadingSaysItReads_TellsItselfFromNoFighterFromSeveral(t *testing.T) {
	asked := realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	cases := []struct {
		expr string
		want Read
	}{
		{"player(1), StateNo", ReadsItself},
		{"helper(5), StateNo", ReadsNone},
		{"p2, StateNo", ReadsTarget},
		{"P2StateNo", ReadsTarget},
		{"NumEnemy", ReadsSeveral},
	}
	for _, tc := range cases {
		*asked = nil
		ctx := readerAt(0, 7)
		ctx.P2 = playerAt(1, 20)
		readInt(t, tc.expr, ctx)
		if len(*asked) != 1 || (*asked)[0] != tc.want {
			t.Errorf("%q: the moment was asked for %v, want [%v]", tc.expr, *asked, tc.want)
		}
	}
}

func TestReadings_Sampling_ComparesOneTriggerReadInNAndTheOthersOnlyWhenAsked(t *testing.T) {
	realFighters(t, map[fighterID]Opponent{{1, 0}: playerAt(1, 200)})
	listed, others := listedReadings, otherReadings
	t.Cleanup(func() { listedReadings, otherReadings = listed, others })
	listedReadings, otherReadings = sampler{every: 3}, sampler{}
	ctx := readerAt(0, 7)
	ctx.P2 = playerAt(1, 20)
	for range 7 {
		readInt(t, "P2StateNo", ctx)
		readInt(t, "StateNo", ctx)
	}
	if comparer.compared != 2 {
		t.Errorf("%d readings compared of 7 of a listed trigger at one in 3, and none of the others, want 2", comparer.compared)
	}
	otherReadings = sampler{every: 2}
	comparer.compared = 0
	for range 4 {
		readInt(t, "StateNo", ctx)
	}
	if comparer.compared != 2 {
		t.Errorf("%d readings compared of 4 of another trigger at one in 2, want 2", comparer.compared)
	}
}
