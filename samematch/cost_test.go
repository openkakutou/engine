package samematch

import (
	"flag"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

var updateCost = flag.Bool(updateCostFlag, false, "write the recorded cost of a tick of the matches this run plays")

const costFile = "testdata/cost.json"

// costRecord is the cost file: per match, what a tick asks of the allocator and how many copies of a fighter it makes.
type costRecord struct {
	Matches map[string]Figures `json:"matches"`
}

func readCostRecord(t *testing.T) costRecord {
	t.Helper()
	return readRecord(t, costFile, costRecord{Matches: map[string]Figures{}})
}

// Not parallel: the counts are the process's, a test running beside would add its own.
func TestMatchCost_RealMatches_StayWithinTheRecordedFigures(t *testing.T) {
	measured := map[string]Figures{}
	for _, spec := range Specs() {
		if spec.Corpus() {
			continue
		}
		figures, err := MeasureCost(spec, referenceDir)
		if err != nil {
			t.Fatalf("%s: %v", spec.Name, err)
		}
		measured[spec.Name] = figures
	}
	if *updateCost {
		writeRecord(t, costFile, costRecord{Matches: measured})
		t.Logf("cost of %d matches written to %s", len(measured), costFile)
		return
	}
	for _, problem := range costProblems(readCostRecord(t).Matches, measured) {
		t.Error(problem)
	}
}

func TestCostProblems_FiguresWithinTheMargin_AreNone(t *testing.T) {
	recorded := map[string]Figures{"a": {BytesPerTick: 10_000, AllocsPerTick: 20}}
	cases := map[string]Figures{
		"the same":      {BytesPerTick: 10_000, AllocsPerTick: 20},
		"cheaper":       {BytesPerTick: 4_000, AllocsPerTick: 8},
		"just inside":   {BytesPerTick: 10_900, AllocsPerTick: 22},
		"nothing asked": {BytesPerTick: 0, AllocsPerTick: 0},
	}
	for name, got := range cases {
		t.Run(name, func(t *testing.T) {
			if problems := costProblems(recorded, map[string]Figures{"a": got}); len(problems) != 0 {
				t.Errorf("got %v", problems)
			}
		})
	}
}

func TestCostProblems_BytesAboveTheMargin_NamesMatchFiguresAndCommand(t *testing.T) {
	recorded := map[string]Figures{"kfm-mirror": {BytesPerTick: 10_000, AllocsPerTick: 20}}
	got := map[string]Figures{"kfm-mirror": {BytesPerTick: 13_000, AllocsPerTick: 20}}
	problems := costProblems(recorded, got)
	if len(problems) != 1 {
		t.Fatalf("got %d problems: %v", len(problems), problems)
	}
	for _, want := range []string{"kfm-mirror", "13000", "10000", "bytes", updateCostCommand} {
		if !strings.Contains(problems[0], want) {
			t.Errorf("the problem %q does not say %q", problems[0], want)
		}
	}
}

func TestCostProblems_AllocationsAboveTheMargin_AreReportedAlone(t *testing.T) {
	recorded := map[string]Figures{"a": {BytesPerTick: 10_000, AllocsPerTick: 20}}
	got := map[string]Figures{"a": {BytesPerTick: 10_000, AllocsPerTick: 30}}
	problems := costProblems(recorded, got)
	if len(problems) != 1 || !strings.Contains(problems[0], "allocations") || strings.Contains(problems[0], "bytes") {
		t.Errorf("got %v", problems)
	}
}

func TestCostProblems_OneMoreCopy_IsReportedAlone(t *testing.T) {
	recorded := map[string]Figures{"a": {BytesPerTick: 10_000, AllocsPerTick: 20, CopiesPerTick: 40}}
	got := map[string]Figures{"a": {BytesPerTick: 10_000, AllocsPerTick: 20, CopiesPerTick: 41}}
	problems := costProblems(recorded, got)
	if len(problems) != 1 || !strings.Contains(problems[0], "41 copies") || !strings.Contains(problems[0], "is 40") {
		t.Errorf("got %v", problems)
	}
	got["a"] = Figures{BytesPerTick: 10_000, AllocsPerTick: 20, CopiesPerTick: 40}
	if problems := costProblems(recorded, got); len(problems) != 0 {
		t.Errorf("as many copies as recorded, got %v", problems)
	}
}

func TestCostProblems_AMatchWithNoRecordedFigure_SaysHowToRecordIt(t *testing.T) {
	problems := costProblems(map[string]Figures{}, map[string]Figures{"new-match": {BytesPerTick: 1, AllocsPerTick: 1}})
	if len(problems) != 1 || !strings.Contains(problems[0], "new-match") || !strings.Contains(problems[0], updateCostCommand) {
		t.Errorf("got %v", problems)
	}
}

func TestCostProblems_ARecordedMatchThatIsGone_IsReported(t *testing.T) {
	problems := costProblems(map[string]Figures{"gone": {BytesPerTick: 1, AllocsPerTick: 1}}, map[string]Figures{})
	if len(problems) != 1 || !strings.Contains(problems[0], "gone") || !strings.Contains(problems[0], updateCostCommand) {
		t.Errorf("got %v", problems)
	}
}

// The meter counts what a step allocates after the warm-up and nothing else.
func TestMeter_CountsTheBytesOfTheTicksAfterTheWarmUp(t *testing.T) {
	var sink [][]byte
	m := &meter{warmup: 2}
	for tick := 1; tick <= 5; tick++ {
		err := m.step(tick, func() error {
			sink = append(sink, make([]byte, 4096))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	_ = sink
	if m.ticks != 3 {
		t.Errorf("ticks = %d, want 3", m.ticks)
	}
	// Three slices of 4096 bytes; the growth of sink is a few hundred bytes more.
	if m.bytes < 3*4096 || m.bytes > 3*4096+1024 {
		t.Errorf("bytes = %d, want about %d", m.bytes, 3*4096)
	}
	if m.mallocs < 3 || m.mallocs > 9 {
		t.Errorf("mallocs = %d, want 3 to 9", m.mallocs)
	}
}

// A copy is counted where the evaluator makes it, in the steps after the warm-up only.
func TestMeter_CountsTheCopiesOfTheTicksAfterTheWarmUp(t *testing.T) {
	m := &meter{warmup: 1}
	for tick := 1; tick <= 3; tick++ {
		err := m.step(tick, func() error {
			(&evaluator.Context{}).Snapshot()
			(&evaluator.Context{}).Snapshot()
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if m.copies != 4 {
		t.Errorf("copies = %d, want 4 (two in each of two ticks)", m.copies)
	}
}

func TestMeter_AMatchThatEndsInTheWarmUp_IsAnErrorNamingIt(t *testing.T) {
	m := &meter{warmup: 100}
	for tick := 1; tick <= 40; tick++ {
		if err := m.step(tick, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	_, err := m.figures("short-match")
	if err == nil || !strings.Contains(err.Error(), "short-match") || !strings.Contains(err.Error(), "100") {
		t.Errorf("error = %v, want one naming the match and the 100 ticks of warm-up", err)
	}
}
