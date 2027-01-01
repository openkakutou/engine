package engine

import (
	"strconv"
	"testing"

	"github.com/openkakutou/character/cns"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// The default power of a hit is the damage times a constant of the attacker,
// in float32 and truncated (char.go:1013-1047): normal attacks use
// default.attack.lifetopowermul 0.7 and default.gethit.lifetopowermul 0.6; a
// hyper (attr H) the super.* ones, 0 and 0.6; a guarded hit gives half.
func TestNoteHitPower_DefaultsFromTheConstantsOfTheAttacker(t *testing.T) {
	cases := []struct {
		name         string
		attr         string
		damage       int
		guarded      bool
		wantAttacker int
		wantDefender int
	}{
		{"normal hit of 23: 16.1 and 13.8", "S, NA", 23, false, 16, 13},
		{"normal guard of 23: half of 16 and of 13", "S, NA", 23, true, 8, 6},
		{"hyper of 100: attacker 0, defender 60", "S, HA", 100, false, 0, 60},
		{"hyper guarded: defender half of 60", "S, HA", 100, true, 0, 30},
		{"hyper throw takes the super constants", "S, HT", 100, false, 0, 60},
		{"hyper projectile takes the super constants", "S, HP", 100, false, 0, 60},
		{"special is not a hyper", "S, SA", 100, false, 70, 60},
		{"no damage gives no power", "S, NA", 0, false, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var attacker evaluator.Context
			var hit FighterRuntime
			defender := &hit.Context
			params := filledParams(map[string]string{"damage": strconv.Itoa(c.damage)}, c.attr, &attacker)
			noteHitPower(&attacker, hitGetter{rt: &hit}, &params, c.guarded)
			if attacker.PendingHitPower != c.wantAttacker || defender.PendingHitPower != c.wantDefender {
				t.Errorf("attacker %d defender %d, want %d and %d", attacker.PendingHitPower, defender.PendingHitPower, c.wantAttacker, c.wantDefender)
			}
		})
	}
}

// A written getpower replaces only its own default: the defender's givepower
// stays the damage's, and the guard value of a written pair is its own.
func TestNoteHitPower_WrittenValuesReplaceOnlyTheirDefault(t *testing.T) {
	var attacker evaluator.Context
	params := filledParams(map[string]string{"getpower": "30, 4", "damage": "23"}, "S, NA", &attacker)
	var hit FighterRuntime
	defender := &hit.Context
	noteHitPower(&attacker, hitGetter{rt: &hit}, &params, true)
	if attacker.PendingHitPower != 4 || defender.PendingHitPower != 6 {
		t.Errorf("attacker %d defender %d, want 4 (written guard value) and 6 (default half of 13)", attacker.PendingHitPower, defender.PendingHitPower)
	}
}

// Several hits in a tick add up (an attacker with two targets, a defender hit
// twice).
func TestNoteHitPower_HitsOfOneTickAddUp(t *testing.T) {
	var attacker evaluator.Context
	var hit FighterRuntime
	defender := &hit.Context
	params := filledParams(map[string]string{"getpower": "10", "givepower": "5"}, "S, NA", &attacker)
	noteHitPower(&attacker, hitGetter{rt: &hit}, &params, false)
	noteHitPower(&attacker, hitGetter{rt: &hit}, &params, false)
	if attacker.PendingHitPower != 20 || defender.PendingHitPower != 10 {
		t.Errorf("attacker %d defender %d, want 20 and 10", attacker.PendingHitPower, defender.PendingHitPower)
	}
}

func TestTakeHitPower_AddsWithinZeroAndTheMaxAndClearsTheHitPower(t *testing.T) {
	cases := []struct {
		name       string
		power, hit int
		want       int
	}{
		{"plain add", 100, 16, 116},
		{"stops at the max", 2995, 16, 3000},
		{"stops at 0", 4, -16, 0},
		{"nothing to add leaves the power, even over the max", 3100, 0, 3100},
	}
	for _, c := range cases {
		var ctx evaluator.Context
		ctx.Power, ctx.PendingHitPower = c.power, c.hit
		takeHitPower(&ctx)
		if ctx.Power != c.want || ctx.PendingHitPower != 0 {
			t.Errorf("%s: power %d hit power %d, want %d and 0", c.name, ctx.Power, ctx.PendingHitPower, c.want)
		}
	}
}

// The damage is taken only by a fighter in a hit state (char.go:12612-12617:
// moveType H); one that left it loses nothing, and the damage is forgotten.
func TestTakeHitDamage_OnlyInAHitStateAndNeverBelowZero(t *testing.T) {
	cases := []struct {
		name     string
		moveType byte
		life     int
		damage   int
		want     int
	}{
		{"in a hit state", 'H', 1000, 23, 977},
		{"not in a hit state", 'I', 1000, 23, 1000},
		{"more than the life left", 'H', 10, 23, 0},
	}
	for _, c := range cases {
		var ctx evaluator.Context
		ctx.MoveType, ctx.Health, ctx.PendingHitDamage = c.moveType, c.life, c.damage
		takeHitDamage(&ctx)
		if ctx.Health != c.want || ctx.PendingHitDamage != 0 {
			t.Errorf("%s: life %d pending %d, want %d and 0", c.name, ctx.Health, ctx.PendingHitDamage, c.want)
		}
	}
}

// char.go:12610-12617: the damage the hit left in ghv.damage is taken off the
// life once and then cleared, so GetHitVar(damage) reads 0 from the next tick on;
// Ash XIII's -2 state takes it off again each tick it reads more than 0.
func TestTakeHitDamage_ClearsTheDamageGetHitVarReads(t *testing.T) {
	ctx := evaluator.Context{MoveType: 'H', PendingHitDamage: 12}
	ctx.Health = 976
	ctx.GetHit.Damage = 12
	takeHitDamage(&ctx)
	if ctx.Health != 964 {
		t.Errorf("health = %d, want 964", ctx.Health)
	}
	if ctx.GetHit.Damage != 0 {
		t.Errorf("GetHitVar(damage) = %d after the damage was taken, want 0", ctx.GetHit.Damage)
	}
}

// A fighter in a hit state that asks for a Pause loses its move time at once, as no pause runs yet
// (Char.update cancels it, char.go:12945-12948): the pause of the next tick holds it. Flash's
// time-stop, scan of round 14, p03.
func TestCancelRequestedMoveTime_AFighterInAHitStateIsHeldByItsOwnPause(t *testing.T) {
	for _, c := range []struct {
		name      string
		moveType  byte
		pauseTime int
		want      int
	}{
		{"hit state, no pause running", 'H', 0, 0},
		{"hit state, a pause running", 'H', 1, 1},
		{"attacking", 'A', 0, 1},
	} {
		rt := FighterRuntime{}
		rt.Context.MoveType = c.moveType
		rt.Context.Pause = evaluator.PauseRequest{Set: true, Time: 1, MoveTime: 1}
		state := &match.TeamState{}
		state.PauseTime = c.pauseTime
		cancelRequestedMoveTime(state, &rt)
		if rt.Context.Pause.MoveTime != c.want {
			t.Errorf("%s: move time %d, want %d", c.name, rt.Context.Pause.MoveTime, c.want)
		}
	}
}

// Through Tick: a fighter in a hit state that asks for a Pause with a move time is held by it from the
// next tick, one in an attack keeps its move time (Char.update, char.go:9394, 12945-12948).
func TestTick_APauseAskedFromAHitStateHoldsItsOwnFighter(t *testing.T) {
	for _, c := range []struct {
		moveType byte
		want     int
	}{{'H', 0}, {'A', 1}} {
		prog := FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, MoveType: cns.MoveType(string(rune(c.moveType))), Ctrl: true, Controllers: []cns.Controller{
			ctrlWith("Pause", "Time = 0", map[string]string{"time": "1", "movetime": "1"}),
		}}}}
		state, progs, rts := projMatch(t, prog, 900)
		rts[0].Context.MoveType = c.moveType
		res, _ := runProj(t, state, progs, rts, 1)
		if got := res.Fighters[match.SideP1].PauseMoveTime; got != c.want {
			t.Errorf("move type %c: PauseMoveTime %d, want %d", c.moveType, got, c.want)
		}
		if res.State.PauseTime != 1 {
			t.Errorf("move type %c: PauseTime %d, want 1", c.moveType, res.State.PauseTime)
		}
	}
}

// What MoveHitVar reads of the hit of a helper is the helper's, not its player's (match fight-kage-brakk, tick 3400).
func TestStrike_TheSparkIsOfWhoHits(t *testing.T) {
	var runtimes [match.MaxPlayers]FighterRuntime
	var sounds [match.MaxPlayers][]evaluator.SoundEvent
	helper := FighterRuntime{}
	helper.Context.Position.X = 100
	hitDef := cns.Controller{Type: "HitDef", Parameters: map[string]string{"attr": "S, NA", "damage": "10", "sparkxy": "-10, -60", "getpower": "5"}}
	getter := hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &runtimes[1]}
	strike(&runtimes, 0, getter, hitDef, resolveParams(hitDef, &helper.Context, helper.Context.RunsIkemenStates()), &helper.Context, false, comboClock{tick: 1, window: 60}, &sounds)
	if got := helper.Context.MoveHit; got.Spark[1] != -60 || got.Power != 5 {
		t.Errorf("the helper's: %+v, want a spark at -60 and a power of 5", got)
	}
	if got := runtimes[0].Context.MoveHit; got != (evaluator.MoveHit{}) {
		t.Errorf("its player's: %+v, want nothing", got)
	}
}
