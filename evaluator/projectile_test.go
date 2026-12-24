package evaluator

import "testing"

// char.go:6306: ProjCancelTime is -1 while no projectile was cancelled.
func TestEvaluate_ProjCancelTimeIsMinusOneWithoutCancel(t *testing.T) {
	v, err := Evaluate("ProjCancelTime(1100)", Context{})
	if err != nil || v.Int() != -1 {
		t.Errorf("ProjCancelTime(1100) = %v, %v; want -1", v, err)
	}
}

// InCustomState (Ikemen GO) reads the fighter's being in another player's
// states, also redirected.
func TestEvaluate_InCustomState(t *testing.T) {
	ctx := Context{InOpponentStates: true}
	ctx.P2 = Opponent{Valid: true, InCustomState: false}
	for expr, want := range map[string]bool{"InCustomState": true, "p2,InCustomState": false} {
		v, err := Evaluate(expr, ctx)
		if err != nil || v.Bool() != want {
			t.Errorf("%s = %v, %v; want %v", expr, v, err, want)
		}
	}
}

// An id of 0 or less picks the last contact of any of the player's projectiles
// (projTimeTrigger, char.go:6293-6304: only an id above 0 must be the last
// one's): Sagat's `projhit = 1` is ProjHitTime(0) = 0, and its Tiger Shot has id 6000.
func TestProjHitTime_AnIdOfZeroIsTheLastContactOfAnyProjectile(t *testing.T) {
	ctx := Context{GameTime: 10, ProjContacts: []ProjContact{{ID: 6000, HitTick: 8}, {ID: 7000, Guard: 5}}}
	for expr, want := range map[string]float64{
		"ProjHitTime(0)":     1,
		"ProjContactTime(0)": 1,
		"ProjGuardedTime(0)": -1,
		"ProjHitTime(7000)":  -1,
		"ProjHitTime(6000)":  1,
	} {
		v, err := Evaluate(expr, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Float() != want {
			t.Errorf("%s = %v, want %v", expr, v.Float(), want)
		}
	}
}

// The player keeps one last contact (pcid, pctype, pctime, char.go:6293-6304): the
// id asked must be the last projectile's, and the kind the last contact's. An older
// contact of another projectile is forgotten.
func TestProjHitTime_AnOlderContactOfAnotherProjectileIsForgotten(t *testing.T) {
	ctx := Context{GameTime: 10, ProjContacts: []ProjContact{{ID: 6000, HitTick: 8}, {ID: 7000, Guard: 9}}}
	for expr, want := range map[string]float64{
		"ProjHitTime(6000)":     -1,
		"ProjGuardedTime(7000)": 0,
		"ProjHitTime(7000)":     -1,
		"ProjContactTime(7000)": 0,
		"ProjContactTime(6000)": -1,
	} {
		v, err := Evaluate(expr, ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Float() != want {
			t.Errorf("%s = %v, want %v", expr, v.Float(), want)
		}
	}
}
