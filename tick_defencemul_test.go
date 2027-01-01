package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// char.go:12949-12953: the first acted tick of the bounce (5100) or of the
// lie down from a trip (5070) multiplies the fall defence by
// (fall.defence_up + 100) / 100, unless nofalldefenceup is asserted.
func TestStepFall_ALandingRaisesTheFallDefence(t *testing.T) {
	ctx := evaluator.Context{}
	ctx.MoveType, ctx.StateNo, ctx.Time = 'H', 5100, 1
	stepFall(&ctx)
	if ctx.FallDefenceMul != 1.5 {
		t.Fatalf("fall defence after the first bounce = %v, want 1.5 (fall.defence_up 50)", ctx.FallDefenceMul)
	}
	ctx.StateNo = 5070
	stepFall(&ctx)
	if ctx.FallDefenceMul != 2.25 {
		t.Errorf("fall defence after a second landing = %v, want 2.25", ctx.FallDefenceMul)
	}
	asserted := evaluator.Context{}
	asserted.MoveType, asserted.StateNo, asserted.Time = 'H', 5100, 1
	if err := asserted.Asserted.Set("nofalldefenceup", true); err != nil {
		t.Fatal(err)
	}
	stepFall(&asserted)
	if asserted.FallDefenceMul > 1 {
		t.Errorf("fall defence with nofalldefenceup = %v, want unchanged", asserted.FallDefenceMul)
	}
}

// char.go:12671-12672: out of a hit state, the fall and super defence
// multipliers go back to 1.
func TestStepFall_OutOfAHitTheDefenceMultipliersReset(t *testing.T) {
	ctx := evaluator.Context{FallDefenceMul: 2.25, SuperDefenceMul: 1.5}
	ctx.MoveType = 'I'
	stepFall(&ctx)
	if ctx.FinalDefence() != 1 {
		t.Errorf("final defence after the combo = %v, want 1", ctx.FinalDefence())
	}
}

// superPauseMatch has P1 run a SuperPause on its first tick, with params,
// against a P2 standing in a state of the given move type.
func superPauseMatch(t *testing.T, params map[string]string, moveType cns.MoveType) TickResult {
	t.Helper()
	return superPauseMatchWithSide(t, params, moveType, match.SideP2)
}

// superPauseMatchWithSide is superPauseMatch with the teamside of P2.
func superPauseMatchWithSide(t *testing.T, params map[string]string, moveType cns.MoveType, side match.Side) TickResult {
	t.Helper()
	pauser := counterProgram(ctrlWith("SuperPause", "Time = 0", params))
	state, progs, rts := projMatch(t, pauser, 900)
	progs[1] = FighterProgram{States: map[int]cns.StateDef{0: {Number: 0, Type: cns.StateTypeStanding, MoveType: moveType}},
		Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1}}}}}
	state.Fighters[1].Side = side
	rt2, err := progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	rts[1] = rt2
	_, all := runProj(t, state, progs, rts, 2)
	return all[0]
}

// char.go:9430-9440, 12987-12995: a SuperPause multiplies the defence of an
// opponent already being hit by p2defmul (Const super.targetdefencemul, 1.5,
// by default); one not being hit keeps its defence (issue 3814).
func TestTick_ASuperPauseRaisesTheDefenceOfAnOpponentBeingHit(t *testing.T) {
	defence := func(res TickResult) float64 {
		ctx := res.Fighters[match.SideP2].Context
		return ctx.FinalDefence()
	}
	if got := defence(superPauseMatch(t, map[string]string{"time": "10"}, cns.MoveTypeHit)); got != 1.5 {
		t.Errorf("defence of a hit opponent = %v, want 1.5 (super.targetdefencemul)", got)
	}
	if got := defence(superPauseMatch(t, map[string]string{"time": "10", "p2defmul": "2"}, cns.MoveTypeHit)); got != 2 {
		t.Errorf("defence with p2defmul = 2: %v, want 2", got)
	}
	if got := defence(superPauseMatch(t, map[string]string{"time": "10", "p2defmul": "2"}, cns.MoveTypeIdle)); got != 1 {
		t.Errorf("defence of an opponent not being hit = %v, want 1", got)
	}
}

// char.go:12664-12681: a fighter whose move type is not H has its fall count
// and fall flag cleared and its down recover time put back to the character's
// data.liedown.time. Kung Fu Man getting up (5120, move type I, still of
// state type L) therefore reads 60 again, and a key pressed in it still draws
// the fast recovery's random number, which Aino 2's recorded match shows.
func TestStepFall_AFighterOutOfAHitStateGetsItsLieDownTimeBack(t *testing.T) {
	ctx := evaluator.Context{Consts: evaluator.DefaultConstantsAt(320, 240)}
	ctx.MoveType, ctx.StateNo = 'I', 5120
	ctx.GetHit.DownRecoverTime = 0
	stepFall(&ctx)
	if got := ctx.GetHit.DownRecoverTime; got != 60 {
		t.Errorf("down recover time out of a hit state = %d, want data.liedown.time 60", got)
	}
	ctx.MoveType, ctx.GetHit.DownRecoverTime = 'H', 7
	stepFall(&ctx)
	if got := ctx.GetHit.DownRecoverTime; got != 7 {
		t.Errorf("down recover time in a hit state = %d, want it kept at 7", got)
	}
}

// The bounce of a second fall halves the time to lie down, and a lie-down of 10 ticks or less
// makes the fighter invulnerable (char.go:12955-12967): scan of round 14, p02 and p13, where the
// real program gets up one tick before the engine.
func TestStepFall_TheSecondBounceHalvesTheLieDownTime(t *testing.T) {
	ctx := evaluator.Context{MoveType: 'H'}
	ctx.StateNo, ctx.Time = 5100, 1
	ctx.GetHit.Fall, ctx.GetHit.FallCount, ctx.GetHit.DownRecoverTime = true, 0, 60
	stepFall(&ctx)
	if ctx.GetHit.DownRecoverTime != 60 {
		t.Errorf("first fall: lie-down time %d, want 60", ctx.GetHit.DownRecoverTime)
	}
	ctx.Time = 1
	stepFall(&ctx)
	if ctx.GetHit.DownRecoverTime != 30 || ctx.HitBy[0].Time != 0 {
		t.Errorf("second fall: time %d slot %+v, want 30 and no invulnerability", ctx.GetHit.DownRecoverTime, ctx.HitBy[0])
	}
	ctx.GetHit.DownRecoverTime = 21
	ctx.Time = 1
	stepFall(&ctx)
	if ctx.GetHit.DownRecoverTime != 10 || ctx.HitBy[0].Time != 180 || evaluator.HittableBy(ctx.HitBy, 1) {
		t.Errorf("third fall: time %d slot %+v, want 10 and an invulnerable slot", ctx.GetHit.DownRecoverTime, ctx.HitBy[0])
	}
}

// p2defmul is given to every char whose teamside is not the pauser's, a neutral one too (setSuperPauseTime, v1.0.0,
// char.go:9200-9211: e.teamside != c.teamside), where the enemies are those isEnemyOf accepts.
func TestTick_ASuperPauseRaisesTheDefenceOfANeutralFighterBeingHit(t *testing.T) {
	res := superPauseMatchWithSide(t, map[string]string{"time": "10"}, cns.MoveTypeHit, -1)
	if got := res.Fighters[match.SideP2].Context.FinalDefence(); got != 1.5 {
		t.Errorf("defence of a neutral fighter being hit = %v, want 1.5", got)
	}
	res = superPauseMatchWithSide(t, map[string]string{"time": "10"}, cns.MoveTypeHit, match.SideP1)
	if got := res.Fighters[match.SideP2].Context.FinalDefence(); got != 1 {
		t.Errorf("defence of a fighter of the pauser's team being hit = %v, want 1", got)
	}
}
