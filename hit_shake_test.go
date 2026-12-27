package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func hitShakes(events []evaluator.ControllerEvent) []evaluator.ControllerEvent {
	var shakes []evaluator.ControllerEvent
	for _, e := range events {
		if e.Type == "HitEnvShake" {
			shakes = append(shakes, e)
		}
	}
	return shakes
}

// A HitDef that lands with an envshake.time shakes the screen (v1.0.0, char.go:11677-11690), its decay 1
// whatever it writes; none without a time.
func TestHit_EnvShakeOfTheHitDefIsReported(t *testing.T) {
	s := newHitScenario(t, func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "envshake.time", "10 + 5")
		setHitDefParam(a, "envshake.ampl", "-7")
		setHitDefParam(a, "envshake.freq", "120")
		setHitDefParam(a, "envshake.decay", "3")
	})
	shakes := hitShakes(s.step().Events[match.SideP1])
	if len(shakes) != 1 {
		t.Fatalf("%d shakes, want 1", len(shakes))
	}
	for name, want := range map[string]float64{"time": 15, "ampl": -7, "freq": 120, "mul": 1, "decay": 1} {
		if got := shakes[0].Param(name).Values; len(got) != 1 || got[0] != want {
			t.Errorf("%s %v, want %v", name, got, want)
		}
	}
	if phase := shakes[0].Param("phase").Values; len(phase) != 0 {
		t.Errorf("phase %v, want none: the frequency gives it", phase)
	}

	plain := newHitScenario(t, nil)
	if shakes := hitShakes(plain.step().Events[match.SideP1]); len(shakes) != 0 {
		t.Errorf("%d shakes without envshake.time, want none", len(shakes))
	}
}

// Neither a guarded hit nor one a HitOverride catches shakes the screen: the block is under
// Abs(hitResult) == 1, a guard being 2 (v1.0.0, char.go:11637-11690, 11606-11609).
func TestHit_EnvShakeOfAGuardedOrCaughtHit(t *testing.T) {
	shaking := func(a, d map[int]cns.StateDef) {
		setHitDefParam(a, "envshake.time", "15")
		setHitDefParam(a, "guardflag", "MA")
	}
	caught := newHitScenario(t, shaking)
	caught.runtimes[match.SideP2].Context.HitOverrides[0] = evaluator.HitOverride{Attr: -1, Time: 5, StateNo: -1, KeepState: true}
	if n := len(hitShakes(caught.step().Events[match.SideP1])); n != 0 {
		t.Errorf("caught by a HitOverride: %d shakes, want none", n)
	}

	guarded := newHitScenario(t, shaking)
	guarded.runtimes[match.SideP2].Context.StateNo = 130
	guarded.programs[match.SideP2].States[130] = cns.StateDef{Number: 130, Type: cns.StateTypeStanding}
	guarded.state.Fighters[match.SideP2].StateNo = 130
	guarded.runtimes[match.SideP2].Context.Ctrl = true
	guarded.in[match.SideP2].Right = true
	res := guarded.step()
	if !guarded.ctx(match.SideP2).GetHit.Guarded {
		t.Fatal("the hit was not guarded")
	}
	if n := len(hitShakes(res.Events[match.SideP1])); n != 0 {
		t.Errorf("guarded: %d shakes, want none", n)
	}
}

// The amplitude is a whole number of the common space, the default one too (char.go:11682).
func TestShakeScreen_AmplitudeIsInTheCommonSpace(t *testing.T) {
	player, striker := &evaluator.Context{}, &evaluator.Context{}
	striker.LocalScl = 0.25
	shakeScreen(player, striker, combat.EnvShake{Time: 5, Ampl: -30, HasPhase: true, Phase: 45})
	e := player.Events[0]
	if got := e.Param("ampl").Values[0]; got != -7 {
		t.Errorf("ampl %v, want -7 (-30 / 4, cut)", got)
	}
	if got := e.Param("phase").Values[0]; got != 45 {
		t.Errorf("phase %v, want 45", got)
	}
}
