package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/differential"
)

const (
	matches   = "../../testdata/differential"
	reference = "../../testdata/reference"
	fixture   = "../../testdata/differential/fixtures/ikemen-stdout-kfm.txt"
)

// copyMatch copies a committed match folder (without baseline.json) to a
// temp folder.
func copyMatch(t *testing.T, name string) string {
	t.Helper()
	dst := t.TempDir()
	for _, file := range []string{"match.json", "inputs.txt", "ikemen.jsonl"} {
		raw, err := os.ReadFile(filepath.Join(matches, name, file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, file), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func runCmd(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

func TestReplay_WritesTheReplayAndPrintsItsFrameCount(t *testing.T) {
	out := filepath.Join(t.TempDir(), "m.replay")
	printed, err := runCmd("replay", "-match", filepath.Join(matches, "kfm-mirror"), "-out", out)
	if err != nil {
		t.Fatal(err)
	}
	m, err := differential.LoadMatch(filepath.Join(matches, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	// 8+2+4+37 header, 8+4+4 sync, then 8 controllers of 8 bytes a frame.
	info, err := os.Stat(out)
	if err != nil || info.Size() != int64(67+64*len(m.Script)) {
		t.Errorf("replay size = %v (%v), want %d", info, err, 67+64*len(m.Script))
	}
	if strings.TrimSpace(printed) != "1015" {
		t.Errorf("printed %q, want the frame count 1015", printed)
	}
}

func TestExtract_WritesTheTraceOfTheRealStdout(t *testing.T) {
	out := filepath.Join(t.TempDir(), "ikemen.jsonl")
	if _, err := runCmd("extract", "-in", fixture, "-out", out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(raw, []byte("\n")); n != 504 {
		t.Errorf("trace has %d lines, want 504", n)
	}
}

func TestExtract_RefusesATraceShorterThanItsScript(t *testing.T) {
	out := filepath.Join(t.TempDir(), "ikemen.jsonl")
	_, err := runCmd("extract", "-in", fixture, "-out", out, "-match", copyMatch(t, "kfm-mirror"))
	if err == nil || !strings.Contains(err.Error(), "504") || !strings.Contains(err.Error(), "1015") {
		t.Errorf("error = %v, want one naming 504 and 1015", err)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("the trace was written")
	}
}

func TestCompare_PrintsBothFiguresAndWritesTheBaseline(t *testing.T) {
	dir := copyMatch(t, "kfm-mirror")
	out, err := runCmd("compare", "-ref", reference, "-update-baseline", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "1015 frames identical") {
		t.Errorf("report = %q, want all 1015 frames identical", out)
	}
	got, ok, err := differential.ReadBaseline(dir)
	if err != nil || !ok || got != (differential.Baseline{IdenticalFrames: 1015, MatchingFrames: 1015}) {
		t.Errorf("baseline = %+v, %v, %v, want 1015 and 1015", got, ok, err)
	}
}

func TestCompare_WithoutUpdateLeavesTheBaselineAlone(t *testing.T) {
	dir := copyMatch(t, "kfm-mirror")
	if _, err := runCmd("compare", "-ref", reference, dir); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := differential.ReadBaseline(dir); ok {
		t.Error("a baseline was written without -update-baseline")
	}
}

func TestCompare_RefusesTheBaselineOfAGapUnlessAllowed(t *testing.T) {
	dir := copyMatch(t, "kfm-mirror")
	raw, err := os.ReadFile(filepath.Join(dir, "ikemen.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	other := bytes.Replace(raw, []byte(`"life":1000`), []byte(`"life":999`), 1)
	if bytes.Equal(other, raw) {
		t.Fatal("no life to change in the trace")
	}
	if err := os.WriteFile(filepath.Join(dir, "ikemen.jsonl"), other, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runCmd("compare", "-ref", reference, "-update-baseline", dir)
	if err == nil || !strings.Contains(err.Error(), "-allow-gap") {
		t.Fatalf("error = %v, want a refusal naming -allow-gap", err)
	}
	if _, ok, _ := differential.ReadBaseline(dir); ok {
		t.Error("a baseline was written despite the refusal")
	}
	if _, err := runCmd("compare", "-ref", reference, "-update-baseline", "-allow-gap", dir); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := differential.ReadBaseline(dir); got.MatchingFrames != 1014 {
		t.Errorf("baseline = %+v, want 1014 matching", got)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := map[string][]string{
		"no subcommand":      {},
		"unknown subcommand": {"frobnicate"},
		"replay no flags":    {"replay"},
		"extract no out":     {"extract", "-in", fixture},
		"compare no folder":  {"compare"},
		"check no store":     {"check"},
		"new no match":       {"new", "-p1", "a.def"},
		"install no ikemen":  {"install", "-match", "x"},
		"checksums no out":   {"checksums", "-match", "x"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := runCmd(args...); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func writeIkemen(t *testing.T, overTime string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"stages/stage0.def": "[PlayerInfo]\np1startx = -70\np2startx = 70\nleftbound = -1000\nrightbound = 1000\n[Camera]\nboundleft = -125\nboundright = 125\ntension = 50\nboundhigh = -25\nverticalfollow = .2\n[StageInfo]\nzoffset = 190\n",
		"data/fight.def":    "[Round]\nstart.waittime = 30\nctrl.time = 50\nover.waittime = 45\nover.wintime = 45\nover.time = " + overTime + "\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSetup_PrintsTheValuesTheRecorderNeeds(t *testing.T) {
	out, err := runCmd("setup", "-match", filepath.Join(matches, "kfm_zss-mirror"), "-ikemen", writeIkemen(t, "300"))
	if err != nil {
		t.Fatal(err)
	}
	want := "p1=chars/kfm_zss/kfm_zss.def\np2=chars/kfm_zss/kfm_zss.def\nstage=stages/stage0.def\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestSetup_FailsOnAMismatchAndWithoutFlags(t *testing.T) {
	_, err := runCmd("setup", "-match", filepath.Join(matches, "kfm-mirror"), "-ikemen", writeIkemen(t, "250"))
	if err == nil || !strings.Contains(err.Error(), "over.time") {
		t.Errorf("error = %v, want a mismatch on over.time", err)
	}
	if _, err := runCmd("setup", "-match", filepath.Join(matches, "kfm-mirror")); err == nil {
		t.Error("setup without -ikemen must fail")
	}
}

func TestSetup_TeamMatchPrintsEveryPlayerAndTheTeamModes(t *testing.T) {
	out, err := runCmd("setup", "-match", filepath.Join(matches, "kfm_zss-tag"), "-ikemen", writeIkemen(t, "300"))
	if err != nil {
		t.Fatal(err)
	}
	def := "chars/kfm_zss/kfm_zss.def"
	want := "p1=" + def + "\np2=" + def + "\np3=" + def + "\np4=" + def + "\nstage=stages/stage0.def\ntmode1=3\ntmode2=3\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestSetup_PrintsTheLivesTheRoundsAndTheComputersOfTheMatch(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(matches, "kfm-doubleko")
	inputs, err := os.ReadFile(filepath.Join(source, "inputs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	match, err := os.ReadFile(filepath.Join(source, "match.json"))
	if err != nil {
		t.Fatal(err)
	}
	withMore := strings.Replace(string(match), `"p1life": 23`, `"rounds": 2, "time": 7, "ai": [0, 8], "p1life": 23`, 1)
	if err := os.WriteFile(filepath.Join(dir, "inputs.txt"), inputs, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "match.json"), []byte(withMore), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd("setup", "-match", dir, "-ikemen", writeIkemen(t, "300"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "rounds=2\ntime=7\nlife1=23\nlife2=23\nai2=8\n"; !strings.HasSuffix(out, want) {
		t.Errorf("output = %q, want it to end with %q", out, want)
	}
}

func TestReplay_TeamMatchPutsThePartnersOnTheirOwnControllers(t *testing.T) {
	out := filepath.Join(t.TempDir(), "m.replay")
	if _, err := runCmd("replay", "-match", filepath.Join(matches, "kfm-simul"), "-out", out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	// Script frame 229 holds "R - R -" (P1 and P3 walk): controllers 0 and 2.
	frame := raw[67+64*229:]
	if frame[0] != 8 || frame[8] != 0 || frame[16] != 8 || frame[24] != 0 {
		t.Errorf("controller bits of frame 229 = %d %d %d %d, want 8 0 8 0", frame[0], frame[8], frame[16], frame[24])
	}
}

func TestSetup_PrintsTheLifeAndThePowerOfAMatch(t *testing.T) {
	dir := copyMatch(t, "kfm-mirror")
	file := filepath.Join(dir, "match.json")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	settings := strings.Replace(string(raw), "{", `{"p1lifeMax": 20000, "p2power": 3000, "maxPower": true,`, 1)
	if err := os.WriteFile(file, []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd("setup", "-match", dir, "-ikemen", writeIkemen(t, "300"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"lifemax1=20000\n", "power2=3000\n", "maxpower=1\n"} {
		if !strings.Contains(out, line) {
			t.Errorf("setup printed %q, want %q in it", out, line)
		}
	}
}

func TestCoverage_PrintsWhatTheMatchesShow(t *testing.T) {
	out, err := runCmd("coverage", "-ref", reference, matches)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "chars/kfm/kfm.def") || !strings.Contains(out, "KO: ") {
		t.Errorf("coverage printed:\n%s", out)
	}
	out, err = runCmd("coverage", "-ref", reference, "-adds", "drill-turns", matches)
	if err != nil || !strings.Contains(out, "kfm-drill2.def: attack 9600 touches") {
		t.Errorf("-adds printed %q (%v), want the only match where the attack 9600 of kfm-drill2 lands", out, err)
	}
	out, err = runCmd("coverage", "-ref", reference, "-character", "chars/kfm/kfm.def", matches)
	if err != nil || !strings.Contains(out, "1000: the player") {
		t.Errorf("-character printed %q (%v)", out, err)
	}
}

func TestCoverageAndBuild_FailWithoutTheirArguments(t *testing.T) {
	for _, args := range [][]string{{"coverage"}, {"build", "-name", "x"}, {"coverage", "-ref", reference, "-character", "nobody", matches}} {
		if _, err := runCmd(args...); err == nil {
			t.Errorf("%v must fail", args)
		}
	}
}
