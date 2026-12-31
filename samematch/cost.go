package samematch

import (
	"fmt"
	"maps"
	"runtime"
	"slices"
)

const (
	// costWarmup is the ticks left out of a measure: the first ticks of a match
	// grow the pools and the maps the later ones reuse.
	costWarmup = 100
	// costMarginPercent is what a tick may ask for above the recorded figure
	// before the check fails. Twelve runs of the four matches (six on all cores,
	// six with GOMAXPROCS=2) differed by 1 byte in 3,000 to 14,600 and by no
	// allocation, so the margin is for another Go version or machine, not for noise;
	// it stays under the 3 KB a copy of a fighter would be (+20 % on the largest match).
	costMarginPercent = 10
)

// Figures are what one tick of a match asks of the allocator, the mean of the ticks measured.
// Counts, not times: they do not move with the machine.
type Figures struct {
	BytesPerTick  uint64 `json:"bytes_per_tick"`
	AllocsPerTick uint64 `json:"allocs_per_tick"`
}

// meter adds up what the steps it wraps allocate, after a warm-up. A nil meter
// wraps nothing.
type meter struct {
	warmup  int
	ticks   int
	bytes   uint64
	mallocs uint64
}

// step runs f, the step of tick (from 1). Only f is counted: not the script's
// inputs, not the digest.
func (m *meter) step(tick int, f func() error) error {
	if m == nil || tick <= m.warmup {
		return f()
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	err := f()
	runtime.ReadMemStats(&after)
	m.ticks++
	m.bytes += after.TotalAlloc - before.TotalAlloc
	m.mallocs += after.Mallocs - before.Mallocs
	return err
}

// figures are the means over the ticks measured, an error when the match ended within the warm-up.
func (m *meter) figures(name string) (Figures, error) {
	if m.ticks == 0 {
		return Figures{}, fmt.Errorf("%s: the match ends within the %d ticks of warm-up", name, m.warmup)
	}
	ticks := uint64(m.ticks)
	return Figures{BytesPerTick: m.bytes / ticks, AllocsPerTick: m.mallocs / ticks}, nil
}

// MeasureCost plays the match and returns what a tick asked for after the
// warm-up. It must not run beside another test: the counts are the process's.
func MeasureCost(s Spec, referenceDir string) (Figures, error) {
	m := &meter{warmup: costWarmup}
	if _, err := run(s, referenceDir, 0, m); err != nil {
		return Figures{}, err
	}
	return m.figures(s.Name)
}

const (
	// updateCostFlag is the flag of the test that records the figures.
	updateCostFlag    = "update-samematch-cost"
	updateCostCommand = "go test ./samematch -run TestMatchCost -" + updateCostFlag
)

// costProblems compares the figures measured with the recorded ones, one
// message per problem, in the order of the matches' names.
func costProblems(recorded, measured map[string]Figures) []string {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(measured)) {
		got := measured[name]
		want, ok := recorded[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: no recorded cost: run %s", name, updateCostCommand))
			continue
		}
		if tooHigh(got.BytesPerTick, want.BytesPerTick) {
			problems = append(problems, overMessage(name, "bytes", got.BytesPerTick, want.BytesPerTick, costMarginPercent))
		}
		if tooHigh(got.AllocsPerTick, want.AllocsPerTick) {
			problems = append(problems, overMessage(name, "allocations", got.AllocsPerTick, want.AllocsPerTick, costMarginPercent))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(recorded)) {
		if _, ok := measured[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s: a recorded cost, for a match that is no more: run %s", name, updateCostCommand))
		}
	}
	return problems
}

func tooHigh(got, recorded uint64) bool {
	return got > recorded*(100+costMarginPercent)/100
}

func overMessage(name, what string, got, recorded, marginPercent uint64) string {
	return fmt.Sprintf("%s: a tick asks for %d %s, the recorded figure is %d (margin %d%%); if the change is meant, run %s",
		name, got, what, recorded, marginPercent, updateCostCommand)
}
