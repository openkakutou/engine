package evaluator

import "testing"

// The triggers data/functions.zss reads for the lifebar's action messages.
// Ikemen GO: firstAttack is sys.firstAttack[teamside] == playerNo
// (bytecode.go:3735-3736); moveCountered is |mctime| while counterHit holds
// (char.go:5974-5979); hitOverridden is hoverIdx >= 0 (bytecode.go:3757-3758);
// comboCount, receivedDamage, receivedHits and consecutiveWins are counters (char.go:5664-5669,
// bytecode.go:3911-3912, char.go:9139-9144); dizzy and guardBreak are the
// SCF_dizzy and SCF_guardbreak flags (bytecode.go:3727-3728, 3743-3744).

func TestEval_ActionTriggers_ReadWhatTheEngineKeeps(t *testing.T) {
	ctx := Context{
		FirstAttack:     true,
		CounterHit:      true,
		MoveContactTime: 4,
		HitOverridden:   true,
		ComboCount:      5,
		ReceivedDamage:  37,
		ReceivedHits:    3,
		RoundEnd:        RoundEnd{ConsecutiveWins: [2]int{2, 0}},
	}
	for expr, want := range map[string]float64{
		"FirstAttack":       1,
		"MoveCountered":     4,
		"HitOverridden":     1,
		"ComboCount":        5,
		"ReceivedDamage":    37,
		"ReceivedHits":      3,
		"ConsecutiveWins":   2,
		"Dizzy":             0,
		"GuardBreak":        0,
		"MoveCountered = 4": 1,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
	for _, expr := range []string{"FirstAttack", "MoveCountered", "HitOverridden", "ComboCount", "ReceivedDamage", "ReceivedHits", "ConsecutiveWins"} {
		if got := evalFloat(t, expr, Context{MoveContactTime: 4}); got != 0 {
			t.Errorf("%s of a fresh fighter = %v, want 0", expr, got)
		}
	}
}
