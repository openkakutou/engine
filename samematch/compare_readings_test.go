//go:build comparereadings

package samematch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/openkakutou/engine/v2/evaluator"
)

// This comparison goes away with backlog item 146.

// The matches of the repository are played with every redirected trigger, and every trigger that
// reads another fighter, read twice, through the copies of the fighters and where the fighters
// stand: none changes, and the groups of readings that differ are printed, the largest first.
// The matches are subtests: -run and -skip share them between processes.
func TestReadings_ReferenceMatches_PlayTheSameAndTheDifferencesArePrinted(t *testing.T) {
	ref := readReference(t)
	evaluator.ResetReadings()
	defer func() { printReadings(t) }()
	for _, spec := range Specs() {
		t.Run(spec.Name, func(t *testing.T) {
			if spec.Missing(referenceDir) != "" {
				t.Skip("a character is not on this machine")
			}
			evaluator.CurrentMatch = spec.Name
			begin := time.Now()
			digests, err := Run(spec, referenceDir)
			t.Logf("played in %v", time.Since(begin).Round(time.Second))
			if err != nil {
				t.Fatal(err)
			}
			if tick := firstDifference(ref.Matches[spec.Name], hexOf(digests)); tick != 0 {
				t.Errorf("the comparison changed the match at tick %d", tick)
			}
		})
	}
}

// The computer against itself, Ash and Felicia of the collection, 1,800 ticks each.
func TestReadings_ComputerMatches_TheDifferencesArePrinted(t *testing.T) {
	dir, err := CorpusDir()
	if err != nil {
		t.Fatal(err)
	}
	evaluator.ResetReadings()
	defer func() { printReadings(t) }()
	for _, def := range []string{"King of Fighters/Ash/Ash.def", "Darkstalkers/Felicia/Felicia.def"} {
		path := filepath.Join(dir, def)
		if _, err := os.Stat(path); err != nil {
			t.Logf("%s: not played, not on this machine", def)
			continue
		}
		evaluator.CurrentMatch = strings.TrimSuffix(filepath.Base(def), ".def") + " (computer)"
		m, err := NewComputerMatch(path, referenceDir)
		if err != nil {
			t.Fatal(err)
		}
		for tick := 1; tick <= 1800; tick++ {
			if err := m.Step(); err != nil {
				t.Fatalf("%s tick %d: %v", def, tick, err)
			}
		}
	}
}

func printReadings(t *testing.T) {
	t.Helper()
	if err := evaluator.WriteReadings(os.Stdout); err != nil {
		t.Error(err)
	}
}
