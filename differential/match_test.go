package differential

import (
	"encoding/json"
	"github.com/openkakutou/engine/v2/round"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const sampleMatchJSON = `{"p1":"chars/kfm/kfm.def","p2":"chars/kfm_zss/kfm_zss.def","seed":1234,
"p1x":-70,"p2x":70,"leftbound":-1000,"rightbound":1000,
"stage":"stages/stage0.def","timings":{"startWaitTime":30,"ctrlTime":50}}`

func TestLoadMatch_ReadsTheConfigAndTheScript(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", sampleMatchJSON)
	writeFile(t, dir, "inputs.txt", "3 R -\n")
	m, err := LoadMatch(dir)
	if err != nil {
		t.Fatalf("LoadMatch: %v", err)
	}
	if m.P1 != "chars/kfm/kfm.def" || m.P2 != "chars/kfm_zss/kfm_zss.def" || m.Seed != 1234 {
		t.Errorf("match = %+v", m)
	}
	if m.P1X != -70 || m.P2X != 70 || m.LeftBound != -1000 || m.RightBound != 1000 {
		t.Errorf("positions and bounds = %+v", m)
	}
	if m.Stage != "stages/stage0.def" {
		t.Errorf("stage = %q", m.Stage)
	}
	if m.Timings.StartWaitTime != 30 || m.Timings.CtrlTime != 50 {
		t.Errorf("timings = %+v", m.Timings)
	}
	if len(m.Script) != 3 {
		t.Errorf("script has %d frames, want 3", len(m.Script))
	}
}

// A match folder names the mode of Ikemen GO it was recorded in; without one it is a quick versus.
func TestLoadMatch_ReadsTheModeTheMatchWasRecordedIn(t *testing.T) {
	for _, c := range []struct{ json, want string }{
		{strings.Replace(sampleMatchJSON, `{"p1"`, `{"mode":"training","p1"`, 1), "training"},
		{sampleMatchJSON, ""},
	} {
		dir := t.TempDir()
		writeFile(t, dir, "match.json", c.json)
		writeFile(t, dir, "inputs.txt", "3 R -\n")
		m, err := LoadMatch(dir)
		if err != nil {
			t.Fatalf("LoadMatch: %v", err)
		}
		if m.Mode != c.want {
			t.Errorf("mode = %q, want %q", m.Mode, c.want)
		}
	}
}

func TestLoadMatch_Errors(t *testing.T) {
	cases := map[string]struct{ matchJSON, inputs, want string }{
		"unknown key":    {`{"p1":"a","p2":"b","bogus":1}`, "1 - -\n", "bogus"},
		"bad json":       {`{`, "1 - -\n", "match.json"},
		"no p2":          {`{"p1":"a","leftbound":-1,"rightbound":1}`, "1 - -\n", "p2"},
		"empty bounds":   {`{"p1":"a","p2":"b","leftbound":5,"rightbound":5}`, "1 - -\n", "bound"},
		"no stage":       {`{"p1":"a","p2":"b","leftbound":-1,"rightbound":1}`, "1 - -\n", "stage"},
		"bad inputs":     {sampleMatchJSON, "1 Q -\n", "inputs.txt"},
		"empty inputs":   {sampleMatchJSON, "# none\n", "no frame"},
		"other nightly":  {strings.Replace(sampleMatchJSON, "{", `{"recordedOn":"nightly",`, 1), "1 - -\n", "recordedOn"},
		"missing inputs": {sampleMatchJSON, "", "inputs.txt"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "match.json", c.matchJSON)
			if name != "missing inputs" {
				writeFile(t, dir, "inputs.txt", c.inputs)
			}
			_, err := LoadMatch(dir)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want one mentioning %q", err, c.want)
			}
		})
	}
	if _, err := LoadMatch(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("a folder without match.json must fail")
	}
}

// The trace of a match recorded on the nightly has its own name, so that none is taken for one of v1.0.0.
func TestCompareMatch_ReadsTheTraceOfTheProgramTheMatchIsRecordedOn(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", strings.Replace(sampleMatchJSON, "{", `{"recordedOn":"nightly-4aa65050",`, 1))
	writeFile(t, dir, "inputs.txt", "5 - -\n")
	writeFile(t, dir, "ikemen.jsonl", "")
	_, err := CompareMatch(dir, referenceDir)
	if err == nil || !strings.Contains(err.Error(), "nightly-4aa65050.jsonl") {
		t.Errorf("error = %v, want one naming nightly-4aa65050.jsonl", err)
	}
}

func TestRoundTimings_ZeroValuesTakeTheNightlyFightDef(t *testing.T) {
	m := Match{Timings: Timings{StartWaitTime: 30, CtrlTime: 50}}
	got := m.Timings.round()
	if got.StartWaitTime != 30 || got.CtrlTime != 50 {
		t.Errorf("given values changed: %+v", got)
	}
	// The nightly's data/fight.def, lines 3043 and 3084-3087: over.waittime 45,
	// over.wintime 45, over.time 300, callfight.time 60.
	if got.OverWaitTime != 45 || got.OverWinTime != 45 || got.OverTime != 300 || got.CallTime != 60 {
		t.Errorf("defaults = %+v, want 45, 45, 300, call 60", got)
	}
}

func TestBaseline_ReadWriteAndAbsence(t *testing.T) {
	dir := t.TempDir()
	if _, ok, err := ReadBaseline(dir); err != nil || ok {
		t.Fatalf("absent baseline: ok=%v err=%v, want not ok and no error", ok, err)
	}
	if err := WriteBaseline(dir, Baseline{IdenticalFrames: 412, MatchingFrames: 530}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(raw)); got != `{"identicalFrames":412,"matchingFrames":530}` {
		t.Errorf("baseline.json = %s", got)
	}
	got, ok, err := ReadBaseline(dir)
	if err != nil || !ok || got != (Baseline{412, 530}) {
		t.Errorf("ReadBaseline = %+v, %v, %v, want 412, 530", got, ok, err)
	}
	writeFile(t, dir, "baseline.json", `{"identicalFrames":"many"}`)
	if _, _, err := ReadBaseline(dir); err == nil {
		t.Error("a malformed baseline must fail")
	}
}

// Every committed match folder has what the gate needs, and the script is as
// long as the recorded trace: Ikemen GO reads one replay frame per frame, which
// is one per tick but for the 86 more of the KO slow motion.
func TestCommittedMatches_AreCompleteAndConsistent(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "testdata", "differential", "*", "match.json"))
	if err != nil || len(dirs) < 2 {
		t.Fatalf("match folders = %v, %v, want at least 2", dirs, err)
	}
	for _, matchFile := range dirs {
		dir := filepath.Dir(matchFile)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			m, err := LoadMatch(dir)
			if err != nil {
				t.Fatal(err)
			}
			// The fight starts at tick 208, 141 for the drill characters, which have no intro; the script must
			// outlast it by a real play (a round ending by KO, whose real program stops at its end, by 400).
			shortest := 208 + 400
			if strings.HasPrefix(filepath.Base(dir), "drill-") {
				shortest = 141 + 100
			}
			if len(m.Script) < shortest {
				t.Errorf("script has %d frames, want at least %d", len(m.Script), shortest)
			}
			trace, err := readTraceFile(filepath.Join(dir, traceFile))
			if err != nil {
				t.Fatal(err)
			}
			wantScript, decided := len(trace), slices.ContainsFunc(trace, func(f Frame) bool { return f.RoundState == 3 })
			if decided && m.Time == 0 {
				wantScript += 86 // the slow motion, which a round that ends on time has not
			}
			// A match the KO ends leaves the rest of its script unread.
			if len(m.Script) < wantScript || !decided && len(m.Script) != wantScript {
				t.Errorf("script has %d frames, want %d for a trace of %d", len(m.Script), wantScript, len(trace))
			}
			if _, ok, err := ReadBaseline(dir); err != nil || !ok {
				t.Errorf("baseline: ok=%v err=%v", ok, err)
			}
		})
	}
}

const teamMatchJSON = `{"p1":"chars/kfm/kfm.def","p2":"chars/kfm/kfm.def","p3":"chars/kfm_zss/kfm_zss.def","p4":"chars/kfm_zss/kfm_zss.def",
"tmode1":"simul","tmode2":"tag","seed":1,"p1x":-70,"p2x":70,"p3x":-95,"p4x":95,"leftbound":-1000,"rightbound":1000,
"stage":"stages/stage0.def"}`

func TestLoadMatch_TeamMatchHasFourPlayersAndTwoTeamModes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", teamMatchJSON)
	writeFile(t, dir, "inputs.txt", "2 R L - -\n")
	m, err := LoadMatch(dir)
	if err != nil {
		t.Fatalf("LoadMatch: %v", err)
	}
	if !m.IsTeam() {
		t.Error("IsTeam = false, want true")
	}
	wantDefs := []string{"chars/kfm/kfm.def", "chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def", "chars/kfm_zss/kfm_zss.def"}
	if got := m.Characters(); !slices.Equal(got, wantDefs) {
		t.Errorf("Characters = %v, want %v", got, wantDefs)
	}
	if got, want := m.StartXs(), []float64{-70, 70, -95, 95}; !slices.Equal(got, want) {
		t.Errorf("StartXs = %v, want %v", got, want)
	}
	if got := m.TModes(); got != [2]string{"simul", "tag"} {
		t.Errorf("TModes = %v, want simul and tag", got)
	}
}

func TestLoadMatch_OneOnOneMatchHasTwoPlayersAndNoTeamMode(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", sampleMatchJSON)
	writeFile(t, dir, "inputs.txt", "1 - -\n")
	m, err := LoadMatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.IsTeam() || len(m.Characters()) != 2 || len(m.StartXs()) != 2 || m.TModes() != [2]string{} {
		t.Errorf("match = %+v, want two players and no team mode", m)
	}
}

func TestLoadMatch_TeamKeysMustComeTogetherWithAKnownMode(t *testing.T) {
	cases := map[string]struct{ edit, want string }{
		"p3 without p4":       {`"p4":"chars/kfm_zss/kfm_zss.def",`, "together"},
		"no mode for a side":  {`"tmode2":"tag",`, "together"},
		"mode without p3, p4": {`"p3":"chars/kfm_zss/kfm_zss.def","p4":"chars/kfm_zss/kfm_zss.def",`, "together"},
		"unknown mode":        {`"tmode1":"simul",`, "ratio"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			raw := strings.Replace(teamMatchJSON, c.edit, "", 1)
			if name == "unknown mode" {
				raw = strings.Replace(teamMatchJSON, c.edit, `"tmode1":"ratio",`, 1)
			}
			dir := t.TempDir()
			writeFile(t, dir, "match.json", raw)
			writeFile(t, dir, "inputs.txt", "1 - -\n")
			_, err := LoadMatch(dir)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want one mentioning %q", err, c.want)
			}
		})
	}
}

func TestRoundTimings_OverHitTimeAndForceWinTimeReachTheRoundClock(t *testing.T) {
	got := Timings{OverHitTime: 25, OverForceWinTime: 120}.round()
	if got.OverHitTime != 25 || got.OverForceWinTime != 120 {
		t.Errorf("timings = %+v, want over.hittime 25 and over.forcewintime 120", got)
	}
}

// A match.json without a slow motion has the nightly's; {"time": 0} says there is none;
// the fade time and the speed left out are Ikemen GO's defaults.
func TestTimings_SlowIsTheNightlysUnlessWrittenAndZeroMeansNone(t *testing.T) {
	for _, c := range []struct {
		json string
		want round.Slow
	}{
		{`{}`, round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}},
		{`{"slow": {"time": 0}}`, round.Slow{Speed: 0.25}},
		{`{"slow": {"time": 40}}`, round.Slow{Time: 40, FadeTime: 30, Speed: 0.25}},
		{`{"slow": {"time": 40, "fadeTime": 50, "speed": 0.5}}`, round.Slow{Time: 40, FadeTime: 40, Speed: 0.5}},
	} {
		var tm Timings
		if err := json.Unmarshal([]byte(c.json), &tm); err != nil {
			t.Fatal(err)
		}
		if got := tm.round().Slow; got != c.want {
			t.Errorf("%s: slow %+v, want %+v", c.json, got, c.want)
		}
	}
}

// A match.json without fadeOutTime has the nightly's 30; {"fadeOutTime": 0} is no fade out.
func TestTimings_FadeOutIsTheNightlysUnlessWrittenAndZeroMeansNone(t *testing.T) {
	for json_, want := range map[string]int{`{}`: 30, `{"fadeOutTime": 0}`: 0, `{"fadeOutTime": 12}`: 12} {
		var tm Timings
		if err := json.Unmarshal([]byte(json_), &tm); err != nil {
			t.Fatal(err)
		}
		if got := tm.round().FadeOut; got != want {
			t.Errorf("%s: fade out %d, want %d", json_, got, want)
		}
	}
}
