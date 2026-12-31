package samematch

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/round"
)

var update = flag.Bool("update-samematch", false, "write the reference digests of the matches this run plays")

const (
	referenceDir  = "../testdata/reference"
	referenceFile = "testdata/reference.json"
	updateCommand = "go test ./samematch -run TestSameMatch -update-samematch"
)

// reference is the digest of the whole state after every tick of each match,
// 32 bits a tick in hex: enough to name the first tick that differs.
type reference struct {
	Matches map[string]string `json:"matches"`
}

func readReference(t *testing.T) reference {
	t.Helper()
	return readRecord(t, referenceFile, reference{Matches: map[string]string{}})
}

func writeReference(t *testing.T, ref reference) {
	t.Helper()
	writeRecord(t, referenceFile, ref)
}

// readRecord is the JSON file at path, empty when there is none.
func readRecord[T any](t *testing.T, path string, empty T) T {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return empty
	}
	if err != nil {
		t.Fatal(err)
	}
	var record T
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return record
}

func writeRecord(t *testing.T, path string, record any) {
	t.Helper()
	data, err := json.MarshalIndent(record, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func hexOf(digests []uint32) string {
	var b strings.Builder
	for _, d := range digests {
		fmt.Fprintf(&b, "%08x", d)
	}
	return b.String()
}

// firstDifference is the first tick (from 1) at which two digest lists
// differ, 0 when they are the same.
func firstDifference(want, got string) (tick int) {
	n := min(len(want), len(got)) / 8
	for i := 0; i < n; i++ {
		if want[i*8:i*8+8] != got[i*8:i*8+8] {
			return i + 1
		}
	}
	if len(want) != len(got) {
		return n + 1
	}
	return 0
}

// A match played again, after the others, gives the same digests: nothing
// of the run (maps, pointers, earlier matches) reaches them.
func TestSameMatch_ARepeatedMatch_GivesTheSameDigests(t *testing.T) {
	spec := Specs()[3] // the Tag match: the most state in one run
	first, err := Run(spec, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Specs()[0], referenceDir); err != nil {
		t.Fatal(err)
	}
	second, err := Run(spec, referenceDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hexOf(second), hexOf(first); got != want {
		t.Errorf("the second run of %s differs from the first at tick %d", spec.Name, firstDifference(want, got))
	}
}

// The matches are the same tick for tick as the reference's. A changed match
// names the character and the first tick that differs.
func TestSameMatch_RealCharacters_PlayTheSameTickForTick(t *testing.T) {
	ref := readReference(t)
	var played []string
	failed := false
	for _, spec := range Specs() {
		t.Run(spec.Name, func(t *testing.T) {
			if spec.Corpus() && testing.Short() {
				t.Skipf("%s: real characters of the corpus are not played with -short", spec.Name)
			}
			if missing := spec.Missing(referenceDir); missing != "" {
				t.Skipf("%s: character %s is not on this machine (corpus: ~/workspace/ikemen-quick-versus/chars)", spec.Name, missing)
			}
			digests, err := Run(spec, referenceDir)
			if err != nil {
				t.Fatalf("%s: %v", spec.Name, err)
			}
			played = append(played, spec.Name)
			got := hexOf(digests)
			if *update {
				ref.Matches[spec.Name] = got
				return
			}
			want, ok := ref.Matches[spec.Name]
			if !ok {
				failed = true
				t.Fatalf("%s: no reference: run %s", spec.Name, updateCommand)
			}
			if tick := firstDifference(want, got); tick != 0 {
				failed = true
				t.Errorf("%s (%s) is not the same match: first differing tick %d of %d (reference has %d ticks); if the change is meant, run %s",
					spec.Name, strings.Join(spec.Chars, ", "), tick, len(digests), len(want)/8, updateCommand)
			}
		})
	}
	if *update {
		writeReference(t, ref)
		t.Logf("reference of %s written to %s", strings.Join(played, ", "), referenceFile)
		return
	}
	if len(played) == len(Specs()) && !failed {
		// Every match was played: no entry of the reference is left over, and
		// no skip of the digest is dead.
		known := map[string]bool{}
		for _, spec := range Specs() {
			known[spec.Name] = true
		}
		for name := range ref.Matches {
			if !known[name] {
				t.Errorf("the reference holds %s, which is no match any more: run %s", name, updateCommand)
			}
		}
		if unused := UnusedSkips(); len(unused) != 0 {
			t.Errorf("the digest skips %v and no match needed it: remove them from the skip list", unused)
		}
	}
}

// What the digest leaves out is the explicit list, a reason each.
func TestSameMatch_EverySkippedFieldHasAReason(t *testing.T) {
	for _, s := range skips {
		if strings.TrimSpace(s.reason) == "" {
			t.Errorf("%v %s is skipped with no reason", s.typ, s.field)
		}
	}
}

// A field the runtime gains is in the digest without anyone adding it.
func TestDigest_AFieldOfTheRuntime_ChangesTheDigest(t *testing.T) {
	type runtimeLike struct {
		Seen   int
		Nested struct{ Deep []float64 }
		Table  map[string]int
	}
	var a, b runtimeLike
	base := Digest(&a)
	b.Nested.Deep = []float64{0.5}
	if Digest(&b) == base {
		t.Error("a float deep in a nested slice does not change the digest")
	}
	c := runtimeLike{Table: map[string]int{"k": 1}}
	if Digest(&c) == base {
		t.Error("a map entry does not change the digest")
	}
}

func TestDigest_TheOrderOfAMapAndOfEventParameters_DoesNotChangeIt(t *testing.T) {
	type holder struct {
		Table map[int]int
	}
	a := holder{Table: map[int]int{1: 10, 2: 20, 3: 30}}
	b := holder{Table: map[int]int{3: 30, 1: 10, 2: 20}}
	if Digest(&a) != Digest(&b) {
		t.Error("two maps with the same entries digest differently")
	}
}

func TestDigest_AFunctionThatIsNotSkipped_IsRefused(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a function field was hashed without a word")
		}
	}()
	type holder struct{ F func() }
	Digest(&holder{F: func() {}})
}

func TestDigest_TheFunctionsOfTheRunners_AreSkippedByName(t *testing.T) {
	// EndsMatch is set by the caller; it must not stop the digest.
	runner := &engine.RoundRunner{EndsMatch: nil}
	Digest(runner)
	runner.EndsMatch = func(round.RoundResult) bool { return true }
	Digest(runner)
}

// A match taken back a few ticks at each of its ticks, as a rollback does, is the match played straight.
// A round that begins with a dialogue is left out: the runner holds it by a pointer.
func TestSameMatch_AMatchWithRollbacks_IsTheMatchPlayedStraight(t *testing.T) {
	for _, spec := range Specs() {
		switch spec.Name {
		case "kfm-mirror", "felicia", "morrigan", "jojo":
		default:
			continue
		}
		t.Run(spec.Name, func(t *testing.T) {
			if spec.Corpus() && testing.Short() {
				t.Skip("real characters of the corpus are not played with -short")
			}
			if missing := spec.Missing(referenceDir); missing != "" {
				t.Skipf("character %s is not on this machine", missing)
			}
			straight, err := Run(spec, referenceDir)
			if err != nil {
				t.Fatal(err)
			}
			rolled, err := RunWithRollbacks(spec, referenceDir, 3)
			if err != nil {
				t.Fatal(err)
			}
			if tick := firstDifference(hexOf(straight), hexOf(rolled)); tick != 0 {
				t.Errorf("the match with rollbacks differs from tick %d of %d", tick, len(straight))
			}
		})
	}
}
