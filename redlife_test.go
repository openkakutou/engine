package engine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/statemachine"
)

// A hit takes by default default.lifetoredlifemul (0.75) of its written damage off the
// red life, the guard one of its guard damage; a hyper takes super.lifetoredlifemul;
// redlife writes either value (char.go:1020-1040, 11978-11998, bytecode.go:8576-8580).
func TestNoteRedLife_DefaultsAndWrittenValues(t *testing.T) {
	cases := []struct {
		name    string
		attr    string
		params  map[string]string
		guarded bool
		want    int
	}{
		{"hit of 40: 30", "S, NA", map[string]string{"damage": "40, 8"}, false, 30},
		{"guard of 8: 6", "S, NA", map[string]string{"damage": "40, 8"}, true, 6},
		{"redlife written for the hit", "S, NA", map[string]string{"damage": "40", "redlife": "5, 2"}, false, 5},
		{"redlife written for the guard", "S, NA", map[string]string{"damage": "40, 8", "redlife": "5, 2"}, true, 2},
		{"only the hit value written: the guard keeps its default", "S, NA", map[string]string{"damage": "40, 8", "redlife": "5"}, true, 6},
		{"a loss under 1 counts 1 when the multiplier makes it so", "S, NA", map[string]string{"damage": "1, 0", "redlife": "1"}, false, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var attacker, defender evaluator.Context
			params := combat.ParseHitDef(c.params)
			params.Attr, _ = evaluator.ParseAttr(c.attr, true)
			noteRedLife(&defender, &attacker, &params, c.params, 1, c.guarded, 1000)
			if defender.PendingRedLife != c.want {
				t.Errorf("pending red life %d, want %d", defender.PendingRedLife, c.want)
			}
		})
	}
}

// The attack and defence scale the red life as they scale the damage, a hit cannot take
// more than the life left, and NoRedLifeDamage or no red life bar takes none.
func TestNoteRedLife_ScaledBoundedAndRefused(t *testing.T) {
	written := map[string]string{"damage": "40"}
	params := combat.ParseHitDef(written)
	var attacker, defender evaluator.Context
	noteRedLife(&defender, &attacker, &params, written, 2, false, 1000)
	if defender.PendingRedLife != 60 {
		t.Errorf("scaled by 2: %d, want 60", defender.PendingRedLife)
	}
	defender = evaluator.Context{}
	noteRedLife(&defender, &attacker, &params, written, 1, false, 10)
	if defender.PendingRedLife != 10 {
		t.Errorf("bounded by the life left: %d, want 10", defender.PendingRedLife)
	}
	defender = evaluator.Context{NoRedLife: true}
	noteRedLife(&defender, &attacker, &params, written, 1, false, 1000)
	if defender.PendingRedLife != 0 {
		t.Errorf("red life off: %d, want 0", defender.PendingRedLife)
	}
}

// The damage and the red life of the hits are taken together, when the fighter is in a hit
// state; the red life stays between the life and the life max, and a KO clears it
// (char.go:12610-12623, 9094-9110, 8997).
func TestTakeHitDamage_TakesTheRedLifeToo(t *testing.T) {
	var ctx evaluator.Context
	ctx.MoveType, ctx.Health, ctx.LifeMax, ctx.RedLife = 'H', 1000, 1000, 1000
	ctx.PendingHitDamage, ctx.PendingRedLife = 40, 30
	takeHitDamage(&ctx)
	if ctx.Health != 960 || ctx.RedLife != 970 || ctx.PendingRedLife != 0 {
		t.Errorf("life %d red life %d pending %d, want 960, 970, 0", ctx.Health, ctx.RedLife, ctx.PendingRedLife)
	}
	ctx.PendingHitDamage, ctx.PendingRedLife = 10, 500
	takeHitDamage(&ctx)
	if ctx.RedLife != 950 {
		t.Errorf("red life %d, want 950 (not below the life)", ctx.RedLife)
	}
	ctx.PendingHitDamage = 950
	takeHitDamage(&ctx)
	if ctx.Health != 0 || ctx.RedLife != 0 {
		t.Errorf("KO: life %d red life %d, want 0 and 0", ctx.Health, ctx.RedLife)
	}
}

// RedLifeAdd and RedLifeSet move the red life within the life and the life max; the
// redlife trigger reads it, or the life when the red life is off (bytecode.go:3915,
// 13278-13320; char.go:9005).
func TestRedLifeControllersAndTrigger(t *testing.T) {
	var ctx evaluator.Context
	ctx.Health, ctx.LifeMax, ctx.RedLife = 600, 1000, 800
	run := func(ctrlType string, params map[string]string) {
		t.Helper()
		if _, err := statemachine.ApplyController(cns.Controller{Type: ctrlType, Parameters: params}, &ctx, nil); err != nil {
			t.Fatal(err)
		}
	}
	read := func() float64 {
		t.Helper()
		v, err := evaluator.EvaluateMut("redlife", &ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v.Number
	}
	run("RedLifeAdd", map[string]string{"value": "-50"})
	if got := read(); got != 750 {
		t.Errorf("after RedLifeAdd -50: %v, want 750", got)
	}
	run("RedLifeAdd", map[string]string{"value": "-900", "absolute": "1"})
	if got := read(); got != 600 {
		t.Errorf("RedLifeAdd below the life: %v, want 600", got)
	}
	run("RedLifeSet", map[string]string{"value": "5000"})
	if got := read(); got != 1000 {
		t.Errorf("RedLifeSet above the max: %v, want 1000", got)
	}
	ctx.NoRedLife = true
	if got := read(); got != 600 {
		t.Errorf("red life off: %v, want the life 600", got)
	}
}

// AttackMulSet value = 0 takes no damage and no red life: a multiplier of 0 is not "unset"
// (computeDamage returns 0, char.go:8892). Its damage = x moves the damage only, redlife = x
// the red life only (bytecode.go:11822-11833).
func TestAttackMulSet_ZeroTakesNothingAndDamageLeavesTheRedLifeAlone(t *testing.T) {
	cases := []struct {
		name               string
		params             map[string]string
		wantDamage, wantRL int
	}{
		{"value 0", map[string]string{"value": "0"}, 0, 0},
		{"damage 0 only", map[string]string{"damage": "0"}, 0, 30},
		{"redlife 0 only", map[string]string{"redlife": "0"}, 40, 0},
		{"value 2", map[string]string{"value": "2"}, 80, 60},
	}
	for _, c := range cases {
		var attacker, defender evaluator.Context
		if _, err := statemachine.ApplyController(cns.Controller{Type: "AttackMulSet", Parameters: c.params}, &attacker, nil); err != nil {
			t.Fatal(err)
		}
		written := map[string]string{"damage": "40"}
		params := combat.ParseHitDef(written)
		multiplier := damageMultiplier(&attacker, &defender)
		hit, _ := combat.Damages(combat.DamageParams{Damage: "40", Multiplier: multiplier, ZeroMultiplier: multiplier == 0})
		noteRedLife(&defender, &attacker, &params, written, redLifeMultiplier(&attacker, &defender), false, 1000)
		if hit != c.wantDamage || defender.PendingRedLife != c.wantRL {
			t.Errorf("%s: damage %d red life %d, want %d and %d", c.name, hit, defender.PendingRedLife, c.wantDamage, c.wantRL)
		}
	}
}
