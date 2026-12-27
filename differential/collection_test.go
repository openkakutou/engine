package differential

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const storeDir = "../testdata/collection"

// collectionWith makes a collection of the files given (path under its root, content).
func collectionWith(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// collectionWithKfm is a collection whose one character is the reference Kung Fu Man.
func collectionWithKfm(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	err := os.CopyFS(filepath.Join(root, "chars", "Series", "Fighter"), os.DirFS(filepath.Join(referenceDir, "chars", "kfm")))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCollectionDir_IsTheOneNamedByTheEnvironment(t *testing.T) {
	t.Setenv(CollectionEnv, "/somewhere")
	if got := CollectionDir(); got != "/somewhere" {
		t.Errorf("%q, want the variable's", got)
	}
	t.Setenv(CollectionEnv, "")
	if got := CollectionDir(); !strings.HasSuffix(got, filepath.Join("workspace", "ikemen-quick-versus")) {
		t.Errorf("%q, want the usual folder", got)
	}
}

// What a fight does not read may change: a picture, a sound. Its states, their names, may not.
func TestCharacterChecksum_IsOfWhatAFightReads(t *testing.T) {
	files := map[string]string{"f/F.def": "def", "f/st/a.cns": "states", "f/F.sff": "pictures"}
	sum := func() string {
		got, err := characterChecksum(filepath.Join(collectionWith(t, files), "f", "F.def"))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := sum()
	files["f/F.sff"] = "other pictures"
	files["f/icon.PNG"] = "a picture"
	if sum() != first {
		t.Error("a picture changes the checksum")
	}
	files["f/st/a.cns"] = "other states"
	if sum() == first {
		t.Error("the states do not change the checksum")
	}
	files["f/st/b.cns"], files["f/st/a.cns"] = "states", ""
	delete(files, "f/st/a.cns")
	if sum() == first {
		t.Error("the name of a file does not change the checksum")
	}
}

func storeMatch(t *testing.T, store, name, p1 string) string {
	t.Helper()
	dir := filepath.Join(store, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, matchFile, strings.Replace(sampleMatchJSON, "chars/kfm/kfm.def", p1, 1))
	writeFile(t, dir, inputsFile, "20 - -\n")
	return dir
}

// recordEngine writes into a match folder the engine's own frames as the trace,
// as a recording that agrees with it, with the checksums and the baseline.
func recordEngine(t *testing.T, dir string) {
	t.Helper()
	m, err := LoadMatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	frames, err := RunEngine(m, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteTraceFile(filepath.Join(dir, traceFile+compressedSuffix), frames); err != nil {
		t.Fatal(err)
	}
	if err := WriteChecksums(dir, m); err != nil {
		t.Fatal(err)
	}
	if err := WriteBaseline(dir, Baseline{IdenticalFrames: len(frames), MatchingFrames: len(frames)}); err != nil {
		t.Fatal(err)
	}
}

// Each match says what came of it, and one that was not played is never counted with those kept.
func TestCheckStore_SaysWhatCameOfEachMatch(t *testing.T) {
	collection := collectionWithKfm(t)
	t.Setenv(CollectionEnv, collection)
	store := t.TempDir()
	const fighter = "Series/Fighter/kfm.def"
	recordEngine(t, storeMatch(t, store, "kept", fighter))
	recordEngine(t, storeMatch(t, store, "broken", "chars/kfm/kfm.def"))
	broken := filepath.Join(store, "broken")
	frames, err := readTraceFile(filepath.Join(broken, traceFile))
	if err != nil {
		t.Fatal(err)
	}
	frames[4].P[1].Life = 12
	if err := WriteTraceFile(filepath.Join(broken, traceFile+compressedSuffix), frames); err != nil {
		t.Fatal(err)
	}
	storeMatch(t, store, "absent", "Series/Nobody/Nobody.def")

	report, err := CheckStore(store, referenceDir, EveryMatch)
	if err != nil {
		t.Fatal(err)
	}
	outcomes := map[string]Outcome{}
	reasons := map[string]string{}
	for _, checked := range report {
		outcomes[checked.Name], reasons[checked.Name] = checked.Outcome, checked.Reason
	}
	want := map[string]Outcome{"kept": OutcomeKept, "broken": OutcomeRegression, "absent": OutcomeMissing}
	if !reflect.DeepEqual(outcomes, want) {
		t.Fatalf("outcomes = %v, want %v (%v)", outcomes, want, reasons)
	}
	if !strings.Contains(reasons["broken"], "first divergence at tick 5, P2 life: ikemen 12, engine 1000") {
		t.Errorf("reason = %q, want the tick and the field", reasons["broken"])
	}
	var printed strings.Builder
	if err := report.Write(&printed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(printed.String(), "3 matches: 2 played (1 as their baseline, 1 of them identical to Ikemen GO on every tick; 1 regressions), 1 NOT played") {
		t.Errorf("printed %q", printed.String())
	}
	if !report.Failed() {
		t.Error("a regression does not fail the check")
	}

	// The character changes in the collection: not a regression of the engine.
	changed := filepath.Join(collection, "chars", "Series", "Fighter", "kfm.cns")
	if err := os.WriteFile(changed, []byte("[Data]\nlife = 5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkMatch(filepath.Join(store, "kept"), referenceDir, EveryMatch); got.Outcome != OutcomeChanged || !strings.Contains(got.Reason, fighter) {
		t.Errorf("after a change of the character: %+v", got)
	}
	if got := checkMatch(filepath.Join(store, "kept"), referenceDir, RepositoryMatches); got.Outcome != OutcomeMissing {
		t.Errorf("a match of the collection is played among the repository's: %+v", got)
	}
}

// A character of the repository that is not there, or a folder without a match, is a mistake: neither may pass for
// a match this machine cannot play.
func TestCheckStore_WhatIsBrokenIsAnError(t *testing.T) {
	store := t.TempDir()
	storeMatch(t, store, "no-character", "chars/kfm/kfm-gone.def")
	if err := os.MkdirAll(filepath.Join(store, "no-match"), 0o755); err != nil {
		t.Fatal(err)
	}
	report, err := CheckStore(store, referenceDir, RepositoryMatches)
	if err != nil {
		t.Fatal(err)
	}
	if len(report) != 2 || report.Count(OutcomeError) != 2 || !report.Failed() {
		t.Fatalf("report = %+v, want two errors", report)
	}
	if !strings.Contains(report[0].Reason, "kfm-gone.def") || !strings.Contains(report[1].Reason, matchFile) {
		t.Errorf("reasons = %q, %q", report[0].Reason, report[1].Reason)
	}
}

func TestReport_AStoreOfMatchesNotPlayedDoesNotFailAndSaysSo(t *testing.T) {
	report := Report{{Name: "m", Outcome: OutcomeMissing, Reason: "x"}}
	if report.Failed() || report.Identical() != 0 || report.Count(OutcomeKept) != 0 {
		t.Errorf("report = %+v counts a match that was not played", report)
	}
}

// Ikemen GO draws one number for the music at the start of each round (v1.0.0, music.go:390-466).
func TestDrawForMusic_TakesOneNumberOfAStageWithAMusic(t *testing.T) {
	seed := int32(1234)
	drawForMusic(Match{}, &seed)
	if seed != 1234 {
		t.Error("a stage without music draws")
	}
	drawForMusic(Match{StageMusic: true}, &seed)
	// 1234 * 16807 mod (2^31 - 1), common.go's Random.
	if seed != 20739838 {
		t.Errorf("seed %d, want 20739838", seed)
	}
}

func TestRoundTimer_IsSixtyTicksASecond(t *testing.T) {
	if got := roundTimer(Match{Time: 4}); got != 240 {
		t.Errorf("%d ticks for 4 seconds, want 240", got)
	}
}

func TestInstallContent_CopiesTheCharacterAndTheStage(t *testing.T) {
	collection := collectionWith(t, map[string]string{
		"chars/Series/Fighter/F.def": "def", "chars/Series/Fighter/sub/a.cns": "states", "stages/Far/Far.def": "stage", "stages/Far/Far.sff": "pictures",
	})
	ikemen := fakeIkemen(t, fakeStage, fakeFightDef)
	m := Match{P1: "Series/Fighter/F.def", P2: "chars/kfm/kfm.def", Stage: "stages/Far/Far.def", Collection: collection}
	for range 2 { // a second match with the same character
		if err := InstallContent(m, ikemen); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"chars/Series/Fighter/sub/a.cns", "stages/Far/Far.sff"} {
		if _, err := os.Stat(filepath.Join(ikemen, name)); err != nil {
			t.Error(err)
		}
	}
	m.Stage = "stages/nowhere.def"
	if err := InstallContent(m, ikemen); err == nil || !strings.Contains(err.Error(), "stages/nowhere.def") {
		t.Errorf("a stage found nowhere: %v", err)
	}
}

// A character of the collection in the folder of one that Ikemen GO already has would never be played.
func TestInstallContent_RefusesAnotherCharacterOfTheSameFolder(t *testing.T) {
	collection := collectionWith(t, map[string]string{"chars/kfm/kfm.def": "the collection's"})
	ikemen := fakeIkemen(t, fakeStage, fakeFightDef)
	there := filepath.Join(ikemen, "chars", "kfm", "kfm.def")
	if err := os.MkdirAll(filepath.Dir(there), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(there, []byte("the repository's"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := InstallContent(Match{P1: "kfm/kfm.def", P2: "chars/kfm/kfm.def", Stage: "stages/stage0.def", Collection: collection}, ikemen)
	if err == nil || !strings.Contains(err.Error(), there) {
		t.Errorf("error = %v, want one naming %s", err, there)
	}
}

func TestRandomMatch_IsAMatchOfThatLengthTheSameForASeed(t *testing.T) {
	var scripts []string
	for _, name := range []string{"a", "b"} {
		dir := filepath.Join(t.TempDir(), name)
		if err := (RandomMatch{Players: []string{"Series/Fighter/F.def", "chars/kfm/kfm.def"}, Seed: 7, Idle: 210, Frames: 1100}).Write(dir); err != nil {
			t.Fatal(err)
		}
		m, err := LoadMatch(dir)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(m.Script); n < 1310 || n > 1330 {
			t.Errorf("%d frames, want about 1310", n)
		}
		if err := (RandomMatch{Players: []string{"x.def", "y.def"}, Seed: 1, Idle: 1, Frames: 1}).Write(dir); err == nil {
			t.Error("a match that is there is written over")
		}
		raw, err := os.ReadFile(filepath.Join(dir, inputsFile))
		if err != nil {
			t.Fatal(err)
		}
		scripts = append(scripts, string(raw))
	}
	if scripts[0] != scripts[1] {
		t.Error("the same seed gives other inputs")
	}
}

func TestRandomMatch_IsATeamMatch(t *testing.T) {
	four := []string{"chars/kfm/kfm.def", "chars/kfm/kfm.def", "chars/kfm/kfm.def", "chars/kfm/kfm.def"}
	dir := filepath.Join(t.TempDir(), "turns")
	if err := (RandomMatch{Players: four, Mode: "turns", Seed: 3, Idle: 210, Frames: 300, Time: 5}).Write(dir); err != nil {
		t.Fatal(err)
	}
	m, err := LoadMatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !m.IsTeam() || m.Time != 5 || len(m.Syncs) != 2 {
		t.Errorf("match = %+v with %d syncs, want a team match of 5 seconds with 2", m.TModes(), len(m.Syncs))
	}
	for name, wrong := range map[string]RandomMatch{"four without a mode": {Players: four}, "two with a mode": {Players: four[:2], Mode: "tag"}, "three": {Players: four[:3], Mode: "tag"}} {
		if err := wrong.Write(filepath.Join(t.TempDir(), "wrong")); err == nil {
			t.Errorf("%s must fail", name)
		}
	}
}

// The matches of the store that play only the repository's characters run everywhere, CI
// included. The others: go run ./cmd/ikemen-trace check testdata/collection.
const repositoryMatches = 24

func TestCollectionStore_TheRepositorysMatchesAreAsRecorded(t *testing.T) {
	report, err := CheckStore(storeDir, referenceDir, RepositoryMatches)
	if err != nil {
		t.Fatal(err)
	}
	for _, checked := range report {
		if checked.Outcome != OutcomeKept && checked.Outcome != OutcomeMissing {
			t.Errorf("%s: %s: %s", checked.Outcome, checked.Name, checked.Reason)
		}
	}
	if got := report.Count(OutcomeKept); got != repositoryMatches {
		t.Errorf("%d matches played, want %d: count again when the store has a match more", got, repositoryMatches)
	}
	t.Logf("%d matches played, %d left out: they need the collection", report.Count(OutcomeKept), report.Count(OutcomeMissing))
}
