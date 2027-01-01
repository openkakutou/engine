package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// manyChangesRuns is how many times state 200 changes to itself in the tick
// the tests below play: far under MaxLoop, far above what a tick normally
// does (Felicia's search helper reaches MaxLoop every tick).
const manyChangesRuns = 1000

// manyChangesStates is a state 0 sending the fighter to state 200 in the
// first tick, and a state 200 that changes to itself until it has run
// manyChangesRuns times. Every run adds 1 to var(0), adds var(0) to var(1)
// and records a PlaySnd on every 250th run; four more controllers never
// trigger, as most of a real search state's do.
func manyChangesStates() map[int]cns.StateDef {
	return map[int]cns.StateDef{
		0: standing(0, changeTo("200", "1")),
		200: standing(200,
			countRuns(),
			recordVar("1", "var(1) + var(0)"),
			cns.Controller{Type: "PlaySnd", Triggers: []string{"var(0) % 250 = 0"}, Parameters: map[string]string{"value": "5, 7"}},
			recordVar("2", "99", "Time = 99"),
			recordVar("3", "99", "var(0) < 0"),
			recordVar("4", "99", "StateNo = 0"),
			recordVar("5", "99", "Time > 5", "var(0) > 0"),
			changeTo("200", "var(0) < 1000"),
		),
	}
}

// manyChangesTick runs a tick on a copy of rt, which it returns as the tick left it.
func manyChangesTick(prog FighterProgram, rt FighterRuntime) (FighterRuntime, fighterTickOutput, error) {
	out, err := tickFighterAgainst(fighterPrograms{own: prog, opp: prog}, &rt, &evaluator.Context{}, input.TickInput{}, 1, [2]float64{}, evaluator.Camera{}, 1, 0)
	return rt, out, err
}

func TestTick_ThousandChangeStatesInOneTick_RunsEachNewStateAndKeepsItsEffects(t *testing.T) {
	prog := reentryProgram(manyChangesStates())
	rt, err := prog.NewRuntime(match.FighterState{Side: match.SideP1, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	ran, _, err := manyChangesTick(prog, rt)
	if err != nil {
		t.Fatal(err)
	}
	ctx := ran.Context
	if ctx.Vars[0] != manyChangesRuns {
		t.Errorf("var(0) = %d, want %d (one run of state 200 per change)", ctx.Vars[0], manyChangesRuns)
	}
	// 1 + 2 + ... + 1000, each run adding its own number.
	if ctx.Vars[1] != 500500 {
		t.Errorf("var(1) = %d, want 500500 (the runs went in order)", ctx.Vars[1])
	}
	if ctx.Vars[2] != 0 || ctx.Vars[3] != 0 || ctx.Vars[4] != 0 || ctx.Vars[5] != 0 {
		t.Errorf("var(2..5) = %d, %d, %d, %d, want 0 (their triggers never hold)", ctx.Vars[2], ctx.Vars[3], ctx.Vars[4], ctx.Vars[5])
	}
	if ctx.StateNo != 200 || ctx.PrevStateNo != 200 || ctx.Time != 1 {
		t.Errorf("StateNo, PrevStateNo, Time = %d, %d, %d, want 200, 200, 1", ctx.StateNo, ctx.PrevStateNo, ctx.Time)
	}
	want := []evaluator.SoundEvent{{Group: 5, Sample: 7}, {Group: 5, Sample: 7}, {Group: 5, Sample: 7}, {Group: 5, Sample: 7}}
	if len(ctx.AskedSounds) != len(want) {
		t.Fatalf("%d sounds, want %d (the 250th, 500th, 750th and 1000th runs)", len(ctx.AskedSounds), len(want))
	}
	for i, s := range ctx.AskedSounds {
		if s.Group != want[i].Group || s.Sample != want[i].Sample {
			t.Errorf("sound %d = %d,%d, want %d,%d", i, s.Group, s.Sample, want[i].Group, want[i].Sample)
		}
	}
}

// A tick that changes state a thousand times used to allocate about three
// times per run (backlog item 108) besides copying the whole Context several
// times per run and per applied controller. Nothing is allocated per run now.
func TestTick_ThousandChangeStatesInOneTick_DoesNotAllocatePerRun(t *testing.T) {
	prog := reentryProgram(manyChangesStates())
	rt, err := prog.NewRuntime(match.FighterState{Side: match.SideP1, Health: 1000})
	if err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(20, func() {
		if _, _, err := manyChangesTick(prog, rt); err != nil {
			t.Fatal(err)
		}
	})
	if allocs > 100 {
		t.Errorf("%v allocations for %d runs, want at most 100 (about one per run was the cost)", allocs, manyChangesRuns)
	}
}

func BenchmarkTick_ThousandChangeStatesInOneTick(b *testing.B) {
	prog := reentryProgram(manyChangesStates())
	rt, err := prog.NewRuntime(match.FighterState{Side: match.SideP1, Health: 1000})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := manyChangesTick(prog, rt); err != nil {
			b.Fatal(err)
		}
	}
}
