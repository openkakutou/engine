package differential

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeTracedMatch makes a match folder whose trace is the frames given.
func writeTracedMatch(t *testing.T, store, name, matchJSON string, frames []Frame) {
	t.Helper()
	dir := filepath.Join(store, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "match.json", matchJSON)
	writeFile(t, dir, "inputs.txt", "10 - -\n")
	if err := WriteTraceFile(filepath.Join(dir, traceFile), frames); err != nil {
		t.Fatal(err)
	}
}

func fightFrame(roundState int, p1, p2 Fighter) Frame {
	return Frame{RoundState: roundState, P: []Fighter{p1, p2}}
}

// Two matches of Kung Fu Man: the first enters 200 and 1000 and guards, the second enters 200,
// which touches, and ends in a KO followed by another round.
func TestMeasureCoverage_CountsAttacksAndSituations(t *testing.T) {
	store := t.TempDir()
	stands := Fighter{StateNo: 0, StateType: "S", MoveType: "I", Life: 1000}
	at := func(state int) Fighter { return Fighter{StateNo: state, StateType: "S", MoveType: "A", Life: 1000} }
	touching := at(200)
	touching.MoveContact = 1
	writeTracedMatch(t, store, "one", sampleMatchJSON, []Frame{
		fightFrame(2, stands, stands), fightFrame(2, at(200), stands), fightFrame(2, at(1000), Fighter{StateNo: 150, StateType: "S", MoveType: "H", Life: 1000}),
	})
	writeTracedMatch(t, store, "two", sampleMatchJSON, []Frame{
		fightFrame(2, stands, stands), fightFrame(2, touching, Fighter{StateNo: 5000, StateType: "S", MoveType: "H", Life: 0}),
		fightFrame(3, touching, Fighter{StateNo: 5030, StateType: "A", MoveType: "H", Life: 0}), fightFrame(0, stands, stands),
	})
	coverage, err := MeasureCoverage([]string{store}, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	kfm := coverage.Characters["chars/kfm/kfm.def"]
	if kfm == nil {
		t.Fatalf("characters = %v, want kfm among them", coverage.Characters)
	}
	count := kfm.Count(Usual)
	if count.Entered != 2 || count.Touched != 1 || count.Attacks != 37 {
		t.Errorf("kfm = %+v, want 2 entered and 1 touching of 37", count)
	}
	for _, situation := range []string{"KO", "several rounds", "standing fighter hit", "attack guarded", "guarded standing"} {
		if len(coverage.Situations[situation]) != 1 {
			t.Errorf("%s: %v, want one match", situation, coverage.Situations[situation])
		}
	}
	for _, situation := range []string{"time over", "simul", "computer player", "helper"} {
		if len(coverage.Situations[situation]) != 0 {
			t.Errorf("%s: %v, want none", situation, coverage.Situations[situation])
		}
	}
	added := coverage.Added("one")
	want := []string{"chars/kfm/kfm.def: attack 1000 entered", "situation: attack guarded", "situation: guarded standing"}
	if !slices.Equal(added, want) {
		t.Errorf("one adds %q, want %q", added, want)
	}
	var report strings.Builder
	if err := coverage.Write(&report); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.String(), "2 matches, 2 characters, 1 with no attack entered") {
		t.Errorf("report:\n%s", report.String())
	}
}

func TestMeasureCoverage_FailsWithoutAMatchOrACharacter(t *testing.T) {
	_, err := MeasureCoverage([]string{t.TempDir()}, referenceDir)
	if err == nil {
		t.Error("a folder without a match must fail")
	}
	store := t.TempDir()
	writeTracedMatch(t, store, "one", strings.Replace(sampleMatchJSON, "chars/kfm/kfm.def", "chars/nobody/nobody.def", 1), []Frame{{Tick: 1}})
	_, err = MeasureCoverage([]string{store}, referenceDir)
	if err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("error = %v, want one naming the character", err)
	}
}
