package differential

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The verdicts of roadmap decision 057, written beside each drill match and each match of the corrected rules (docs/mugen-witness.md).
var knownVerdicts = map[string]bool{
	"both agree":            true,
	"a choice of Ikemen GO": true,
	"a bug of v1.0.0":       true,
	"a bug of v1.0.0, corrected in OpenKakutou": true,
	"not known": true,
}

type witnessedMatch struct {
	Played  string
	LeftOut string
	Rules   []struct{ Rule, At, Verdict, Source string }
}

func TestDrillMatches_HaveAVerdictOnEachRule(t *testing.T) {
	corrected := filepath.Join("..", "testdata", "nightly-4aa65050", "*")
	for _, pattern := range []string{filepath.Join(matchesDir, "drill-*"), corrected} {
		folders, err := filepath.Glob(pattern)
		if err != nil || len(folders) == 0 {
			t.Fatalf("no match found in %s: %v", pattern, err)
		}
		for _, folder := range folders {
			t.Run(filepath.Base(folder), func(t *testing.T) { checkVerdicts(t, folder) })
		}
	}
}

func checkVerdicts(t *testing.T, folder string) {
	data, err := os.ReadFile(filepath.Join(folder, "mugen.json"))
	if err != nil {
		t.Fatal(err)
	}
	var match witnessedMatch
	if err := json.Unmarshal(data, &match); err != nil {
		t.Fatal(err)
	}
	if match.Played != "whole" && match.LeftOut == "" {
		t.Errorf("played %q, and no reason says what is left out", match.Played)
	}
	if match.Played != "no" && len(match.Rules) == 0 {
		t.Error("played, and no rule has a verdict")
	}
	for _, rule := range match.Rules {
		if !knownVerdicts[rule.Verdict] {
			t.Errorf("%s: unknown verdict %q", rule.Rule, rule.Verdict)
		}
		if rule.Verdict != "both agree" && rule.Source == "" {
			t.Errorf("%s: a difference without its source", rule.Rule)
		}
	}
}
