package differential

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nightlyDir = "../testdata/nightly-4aa65050"

// Each of the five rules the engine corrects is played, without asking for anything, as the nightly
// 4aa65050 plays it (docs/departures.md). These traces are not the reference's, v1.0.0.
func TestNightly_TheCorrectedRulesArePlayedTickForTick(t *testing.T) {
	entries, err := os.ReadDir(nightlyDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no match in " + nightlyDir)
	}
	for _, entry := range entries {
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join(nightlyDir, entry.Name())
			m, err := LoadMatch(dir)
			if err != nil {
				t.Fatal(err)
			}
			if m.RecordedOn != nightly4aa65050 {
				t.Errorf("recordedOn = %q, want %q", m.RecordedOn, nightly4aa65050)
			}
			commit, err := os.ReadFile(filepath.Join(dir, "ikemen.commit"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(commit), "commit 4aa65050") {
				t.Errorf("ikemen.commit = %q, want the nightly 4aa65050", commit)
			}
			res, err := CompareMatch(dir, referenceDir)
			if err != nil {
				t.Fatal(err)
			}
			if res.First != nil {
				t.Error(res)
			}
		})
	}
}

// Played with v1.0.0's five bugs, none of these matches is the nightly's: each shows its rule.
func TestNightly_V100sRulesPartFromIt(t *testing.T) {
	entries, err := os.ReadDir(nightlyDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		dir := filepath.Join(nightlyDir, entry.Name())
		m, err := LoadMatch(dir)
		if err != nil {
			t.Fatal(err)
		}
		trace, err := readTraceFile(filepath.Join(dir, m.traceName()))
		if err != nil {
			t.Fatal(err)
		}
		m.RecordedOn = ""
		frames, err := RunEngine(m, referenceDir)
		if err != nil {
			t.Fatal(err)
		}
		if Compare(trace, frames).First == nil {
			t.Errorf("%s: v1.0.0's rules play it as the nightly: it shows nothing", entry.Name())
		}
	}
}
