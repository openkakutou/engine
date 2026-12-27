package differential

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Outcome is what came of a match of the store.
type Outcome string

const (
	// OutcomeKept is a match that gives its baseline's figures.
	OutcomeKept Outcome = "kept"
	// OutcomeRegression is one that does not.
	OutcomeRegression Outcome = "REGRESSION"
	// OutcomeMissing is one that was not played: a character is not on this machine.
	OutcomeMissing Outcome = "not played"
	// OutcomeChanged is one that was not played: a character of the collection
	// is no longer the one recorded.
	OutcomeChanged Outcome = "character changed"
	// OutcomeError is one that could not be read or played.
	OutcomeError Outcome = "ERROR"
)

// Checked is a match of the store and what came of it. Reason says why it is
// not kept; Result is set for a match that was played.
type Checked struct {
	Name    string
	Outcome Outcome
	Reason  string
	Result  Result
}

// Report is what came of the matches of a store.
type Report []Checked

// Selection is which matches of a store are played.
type Selection int

const (
	// EveryMatch plays them all.
	EveryMatch Selection = iota
	// RepositoryMatches leaves out those with a character of the collection,
	// even on a machine that has it.
	RepositoryMatches
)

// CheckStore plays the matches of a store and compares each with its trace and
// its baseline. One after the other: the engine is not made to play two
// matches at once in one process.
func CheckStore(storeDir, referenceDir string, selection Selection) (Report, error) {
	entries, err := os.ReadDir(storeDir)
	if err != nil {
		return nil, err
	}
	var report Report
	for _, entry := range entries {
		if entry.IsDir() {
			report = append(report, checkMatch(filepath.Join(storeDir, entry.Name()), referenceDir, selection))
		}
	}
	if len(report) == 0 {
		return nil, fmt.Errorf("%s holds no match", storeDir)
	}
	return report, nil
}

func checkMatch(dir, referenceDir string, selection Selection) (checked Checked) {
	checked = Checked{Name: filepath.Base(dir)}
	defer func() {
		cause := recover()
		if cause != nil {
			checked = checked.failed(fmt.Errorf("the engine panicked: %v", cause))
		}
	}()
	m, err := LoadMatch(dir)
	if err != nil {
		return checked.failed(err)
	}
	if selection == RepositoryMatches && len(m.CollectionCharacters()) > 0 {
		checked.Outcome, checked.Reason = OutcomeMissing, m.CollectionCharacters()[0]+" is a character of the collection, left out here"
		return checked
	}
	missing := m.MissingCharacter(referenceDir)
	if missing != "" && inReference(missing) {
		return checked.failed(fmt.Errorf("%s is a character of the repository and is not in %s", missing, referenceDir))
	}
	if missing != "" {
		checked.Outcome, checked.Reason = OutcomeMissing, missing+" is not on this machine"
		return checked
	}
	changed, err := changedCharacter(dir, m)
	if err != nil {
		return checked.failed(err)
	}
	if changed != "" {
		checked.Outcome = OutcomeChanged
		checked.Reason = changed + " is not the character recorded any more: record the match again (docs/differential.md)"
		return checked
	}
	baseline, found, err := ReadBaseline(dir)
	if err != nil {
		return checked.failed(err)
	}
	if !found {
		return checked.failed(fmt.Errorf("%s has no baseline: go run ./cmd/ikemen-trace compare -update-baseline %q", dir, dir))
	}
	trace, err := matchTrace(dir)
	if err != nil {
		return checked.failed(err)
	}
	err = CheckLength(m, trace)
	if err != nil {
		return checked.failed(err)
	}
	checked.Result, err = CompareMatch(dir, referenceDir)
	if err != nil {
		return checked.failed(err)
	}
	checked.Outcome = OutcomeKept
	err = CheckBaseline(dir, checked.Result, baseline)
	if err != nil {
		checked.Outcome, checked.Reason = OutcomeRegression, checked.Result.String()+"; "+err.Error()
	}
	return checked
}

func (c Checked) failed(err error) Checked {
	c.Outcome, c.Reason = OutcomeError, err.Error()
	return c
}

// Count is how many matches had that outcome.
func (r Report) Count(outcome Outcome) int {
	count := 0
	for _, checked := range r {
		if checked.Outcome == outcome {
			count++
		}
	}
	return count
}

// Identical is how many of the matches played are Ikemen GO's on every tick.
func (r Report) Identical() int {
	count := 0
	for _, checked := range r {
		if checked.Outcome == OutcomeKept && checked.Result.First == nil {
			count++
		}
	}
	return count
}

// Failed reports a match that is no longer what its baseline says, or could
// not be checked for another reason than a character that is not there.
func (r Report) Failed() bool {
	return r.Count(OutcomeRegression)+r.Count(OutcomeChanged)+r.Count(OutcomeError) > 0
}

// Write prints a line for each match that is not kept, and the count of each
// outcome: a match that was not played is never among those kept.
func (r Report) Write(w io.Writer) error {
	for _, checked := range r {
		if checked.Outcome == OutcomeKept {
			continue
		}
		_, err := fmt.Fprintf(w, "%s: %s: %s\n", checked.Outcome, checked.Name, checked.Reason)
		if err != nil {
			return err
		}
	}
	played := r.Count(OutcomeKept) + r.Count(OutcomeRegression)
	_, err := fmt.Fprintf(w, "%d matches: %d played (%d as their baseline, %d of them identical to Ikemen GO on every tick; %d regressions), %d NOT played, %d with a changed character, %d errors\n",
		len(r), played, r.Count(OutcomeKept), r.Identical(), r.Count(OutcomeRegression), r.Count(OutcomeMissing), r.Count(OutcomeChanged), r.Count(OutcomeError))
	return err
}
