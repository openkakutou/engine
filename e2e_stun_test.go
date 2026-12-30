package engine

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// The states of Ikemen GO v1.0.0's data/dizzy.zss and data/guardbreak.zss (common.const).
const (
	stateDizzy             = 6565300
	stateDizzyBirds        = 6565310
	stateGuardBreakHit     = 6565400
	stateGuardBreakRecover = 6565401
)

// stunRound plays kfm against itself, P1 punching once at the second tick of the fight and P2 holding a key, with the
// points of P2 set to 1 before the punch.
func stunRound(t *testing.T, p2 input.TickInput, cfg TickConfig, each func(r *RoundRunner)) {
	t.Helper()
	prog := loadActionReferenceProgram(t, kfmCnsDef)
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -20}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 20}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Bounds, cfg.ComboWindow = testBounds(), 60
	fought := 0
	for tick := 1; tick <= 700; tick++ {
		in := [2]input.TickInput{{}, p2}
		if r.Clock.State() == 2 {
			fought++
		}
		if fought == 10 {
			r.Runtimes[1].Context.DizzyPoints, r.Runtimes[1].Context.GuardPoints = 1, 1
			in[0] = input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		if err := r.Step(in, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if fought >= 10 {
			each(r)
		}
	}
}

func TestE2E_AFighterOutOfDizzyPointsIsDizzyThenRecovers(t *testing.T) {
	var states []int
	birds, longest, dizzyFor := false, 0, 0
	stunRound(t, input.TickInput{}, TickConfig{DizzyPoints: true}, func(r *RoundRunner) {
		ctx := &r.Runtimes[1].Context
		if n := ctx.StateNo; len(states) == 0 || states[len(states)-1] != n {
			states = append(states, n)
		}
		for _, h := range r.Runtimes[1].Helpers {
			birds = birds || h.Context.StateNo == stateDizzyBirds
		}
		if ctx.StateNo == stateDizzy {
			dizzyFor++
		}
		longest = max(longest, dizzyFor)
		if ctx.StateNo == stateDizzy && ctx.HasControl() {
			t.Fatal("a dizzy fighter has the control")
		}
	})
	if !slices.Contains(states, stateDizzy) || !birds {
		t.Fatalf("P2's states %v, birds %v, want the dizzy state and its helper", states, birds)
	}
	if states[len(states)-1] != 0 {
		t.Errorf("P2 ends in state %d, want 0", states[len(states)-1])
	}
	// 180 ticks to recover from, one a tick, for one that presses nothing.
	if longest < 180 || longest > 182 {
		t.Errorf("dizzy for %d ticks, want 180 to 182", longest)
	}
}

// The option is off by default, as in v1.0.0: no hit takes a point.
func TestE2E_WithoutTheOptionNobodyIsDizzy(t *testing.T) {
	stunRound(t, input.TickInput{}, TickConfig{}, func(r *RoundRunner) {
		if ctx := &r.Runtimes[1].Context; ctx.StateNo == stateDizzy || ctx.Dizzy {
			t.Fatal("P2 is dizzy")
		}
	})
}

func TestE2E_AFighterOutOfGuardPointsHasItsGuardBreak(t *testing.T) {
	var states []int
	stunRound(t, input.TickInput{Right: true}, TickConfig{GuardPoints: true}, func(r *RoundRunner) {
		ctx := &r.Runtimes[1].Context
		if n := ctx.StateNo; len(states) == 0 || states[len(states)-1] != n {
			states = append(states, n)
		}
	})
	hit, recover := slices.Index(states, stateGuardBreakHit), slices.Index(states, stateGuardBreakRecover)
	if hit < 0 || recover != hit+1 {
		t.Fatalf("P2's states %v, want %d then %d", states, stateGuardBreakHit, stateGuardBreakRecover)
	}
	if last := states[len(states)-1]; last == stateGuardBreakRecover {
		t.Error("P2 never leaves the broken guard")
	}
}

// Ikemen GO loads dizzy.zss and guardbreak.zss in every mode (v1.0.0, defaultConfig.ini, Common.States): in a team too,
// whoever is dizzy or has its guard broken gets its control back.
func TestE2E_ATeamFighterRecoversFromADizzinessAndABrokenGuard(t *testing.T) {
	loaders := map[string]func(*character.Character, string, ...string) (FighterProgram, []string, error){
		"tag": LoadTagFighterProgram, "turns": LoadTurnsFighterProgram,
	}
	stuns := map[string]func(ctx *evaluator.Context){
		"dizzy":        func(ctx *evaluator.Context) { ctx.Dizzy = true },
		"guard broken": func(ctx *evaluator.Context) { ctx.GuardBreak = true },
	}
	path := filepath.Join(referenceDir, kfmCnsDef)
	for mode, load := range loaders {
		prog, missing, err := load(loadChar(t, path), path, referenceDir)
		if err != nil || len(missing) != 0 {
			t.Fatalf("%s: error %v, files not found: %v", mode, err, missing)
		}
		for name, stun := range stuns {
			t.Run(mode+", "+name, func(t *testing.T) {
				recoversFrom(t, prog, stun)
			})
		}
	}
}

func recoversFrom(t *testing.T, prog FighterProgram, stun func(ctx *evaluator.Context)) {
	t.Helper()
	starts := [2]match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -70}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 70}, Facing: match.FacingLeft, Health: 1000},
	}
	r, err := NewRoundRunner([2]FighterProgram{prog, prog}, starts, 99*60, round.DefaultTimings, 7)
	if err != nil {
		t.Fatal(err)
	}
	cfg := TickConfig{Bounds: testBounds(), ComboWindow: 60}
	p2 := &r.Runtimes[1].Context
	fought := 0
	for tick := 1; tick <= 700; tick++ {
		if r.Clock.State() == 2 {
			fought++
		}
		if fought == 10 {
			stun(p2)
		}
		if err := r.Step([2]input.TickInput{}, cfg); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	if !p2.HasControl() || p2.Dizzy || p2.GuardBreak {
		t.Errorf("P2 in state %d, dizzy %v, guard broken %v: want its control back", p2.StateNo, p2.Dizzy, p2.GuardBreak)
	}
}
