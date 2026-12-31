package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// A HitDef is read with the version of what runs when its controller does: the owner of the state, or the fighter itself
// in a negative state (stWgi, v1.0.0, char.go:3679-3685; hitDef.Run, bytecode.go:7997; finalizeParams, char.go:831-1010).
// It fills what the HitDef leaves out then, and the hit finds it done: guard.hittime and guard.slidetime from
// ground.hittime or ground.slidetime (char.go:880-885) and the distance of the corner push from ground.velocity or from
// 1.3 times guard.velocity (char.go:919-925).
//
// The HitDef of these scenarios is guarded: ground.hittime 12 and ground.slidetime 7 give a guard slide of 12 ticks with
// the defaults of an Ikemen GO version and 7 with those of a MUGEN one, and ground.velocity -5 and guard.velocity -6 a
// corner push of -5 and of -7.8.
const (
	slideOfIkemenGO, slideOfMUGEN = 12, 7
	pushOfIkemenGO, pushOfMUGEN   = -5.0, -7.8
)

func versionHitDef(trigger string) cns.Controller {
	return ctrlWith("HitDef", trigger, map[string]string{
		"attr": "S, NA", "damage": "30", "guardflag": "MA", "ground.hittime": "12", "ground.slidetime": "7",
		"ground.velocity": "-5", "guard.velocity": "-6",
	})
}

// versionAttacker is a fighter with a wide hit box, whose states are given, of the version ikemen says.
func versionAttacker(ikemen bool, states ...cns.StateDef) FighterProgram {
	byNumber := map[int]cns.StateDef{}
	for _, def := range states {
		byNumber[def.Number] = def
	}
	box := []air.ClsnBox{{Left: -60, Top: -50, Right: 60, Bottom: 0}}
	prog := FighterProgram{States: byNumber, Animations: []air.Animation{{Number: 0, Frames: []air.Frame{{Time: -1, Clsn1: box}}}}}
	if ikemen {
		prog.IkemenVersion = [3]uint16{1, 0, 0}
	}
	return prog
}

// versionDefender is a fighter with a hurt box and the states of the guard, of the version ikemen says, plus the states given.
func versionDefender(ikemen bool, states ...cns.StateDef) FighterProgram {
	prog := hurtProgram()
	prog.States[130] = standing(130)
	for _, def := range states {
		prog.States[def.Number] = def
	}
	if ikemen {
		prog.IkemenVersion = [3]uint16{1, 0, 0}
	}
	return prog
}

func attackState(number int, ctrls ...cns.Controller) cns.StateDef {
	return cns.StateDef{Number: number, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: ctrls}
}

// versionMatch starts a match of the two programs, P2 at x apart from P1.
func versionMatch(t *testing.T, progs [2]FighterProgram, x float64) (*match.MatchState, [2]FighterProgram, [2]FighterRuntime) {
	t.Helper()
	state, _, rts := projMatch(t, FighterProgram{States: map[int]cns.StateDef{0: standing(0)}}, x)
	for side, prog := range progs {
		fighter := state.Fighters[side]
		rt, err := prog.NewRuntime(fighter)
		if err != nil {
			t.Fatal(err)
		}
		rts[side] = rt
	}
	return state, progs, rts
}

// guarding has the defender guard as the tick begins, as hitInOneTick does.
func guarding(rt *FighterRuntime) {
	rt.Context.StateNo, rt.Context.Guarding = 130, true
}

// versionTick plays one tick of the match from where the test left it, and returns what the hit left on both fighters.
func versionTick(t *testing.T, state *match.MatchState, progs [2]FighterProgram, rts [2]FighterRuntime, tick int) TickResult {
	t.Helper()
	state.Fighters[match.SideP1], state.Fighters[match.SideP2] = rts[0].Context.FighterState, rts[1].Context.FighterState
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func checkVersionOfHit(t *testing.T, res TickResult, slide int, push float64) {
	t.Helper()
	got := res.Fighters[match.SideP2].Context.GetHit
	if !got.Guarded || got.SlideTime != slide {
		t.Errorf("the guard slides %d ticks (guarded %v), want %d", got.SlideTime, got.Guarded, slide)
	}
	if off := res.Fighters[match.SideP1].Context.CornerVelOff; !approx(off, push) {
		t.Errorf("the corner push is %v, want %v", off, push)
	}
}

// The attacker leaves the state of an Ikemen GO character that armed its HitDef before the hit lands: the HitDef keeps the
// version it had when its controller ran.
func TestTick_AHitDefArmedInAnIkemenGOStateKeepsItsVersionWhenTheAttackerLeavesTheState(t *testing.T) {
	owner := versionDefender(true, attackState(900, versionHitDef("1"), ctrlWith("SelfState", "1", map[string]string{"value": "200"})))
	own := versionAttacker(false, standing(0), cns.StateDef{Number: 200, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, HitDefPersist: true})
	state, progs, rts := versionMatch(t, [2]FighterProgram{own, owner}, 20)
	takeStatesOf(&rts[0].Context, owner, 1)
	rts[0].Context.StateNo, rts[0].Context.MoveType = 900, 'A'
	guarding(&rts[1])
	checkVersionOfHit(t, versionTick(t, state, progs, rts, 1), slideOfIkemenGO, pushOfIkemenGO)
}

// A negative state arms the HitDef of a fighter that runs the states of another character: it is read with the version
// of the fighter itself.
func TestTick_AHitDefArmedByANegativeStateFromACustomStateIsReadWithTheFightersOwnVersion(t *testing.T) {
	owner := versionDefender(true, attackState(900))
	own := versionAttacker(false, standing(0), cns.StateDef{Number: -2, Type: cns.StateTypeStanding, Controllers: []cns.Controller{versionHitDef("StateNo = 900")}})
	state, progs, rts := versionMatch(t, [2]FighterProgram{own, owner}, 20)
	takeStatesOf(&rts[0].Context, owner, 1)
	rts[0].Context.StateNo, rts[0].Context.MoveType = 900, 'A'
	guarding(&rts[1])
	checkVersionOfHit(t, versionTick(t, state, progs, rts, 1), slideOfMUGEN, pushOfMUGEN)
}

// A projectile keeps the version of the state that threw it, whatever its thrower runs when it lands.
func TestTick_AProjectileKeepsTheVersionOfTheStateThatThrewIt(t *testing.T) {
	params := map[string]string{
		"guardflag": "MA", "ground.hittime": "12", "ground.slidetime": "7", "ground.velocity": "-5", "guard.velocity": "-6",
		"velocity": "40, 0", "offset": "20, 0",
	}
	thrower := casterProgram(params)
	thrower.IkemenVersion = [3]uint16{1, 0, 0}
	state, progs, rts := versionMatch(t, [2]FighterProgram{thrower, versionDefender(false)}, 100)
	res := versionTick(t, state, progs, rts, 1)
	state, rts = &res.State, res.Fighters
	takeStatesOf(&rts[0].Context, progs[1], 1)
	for tick := 2; tick <= 6 && !res.Fighters[match.SideP2].Context.GetHit.Active; tick++ {
		guarding(&rts[1])
		res = versionTick(t, state, progs, rts, tick)
		state, rts = &res.State, res.Fighters
	}
	got := res.Fighters[match.SideP2].Context.GetHit
	if !got.Guarded || got.SlideTime != slideOfIkemenGO {
		t.Errorf("the guard of the projectile slides %d ticks (guarded %v), want %d", got.SlideTime, got.Guarded, slideOfIkemenGO)
	}
}

// The distance of the corner push is multiplied each tick by the friction of the fighter hit for an attacker that runs an
// Ikemen GO character's states and by 0.7 for a MUGEN one's, as the push is made, in the turn (posUpdate,
// v1.0.0, char.go:9746-9761): not as the HitDef was read, nor as the hit landed.
func TestTick_TheCornerPushMultiplierIsThatOfTheVersionThePusherRunsWhenItPushes(t *testing.T) {
	owner := versionDefender(true, attackState(900, versionHitDef("Time = 0")))
	own := versionAttacker(false, standing(0))
	state, progs, rts := versionMatch(t, [2]FighterProgram{own, owner}, 20)
	takeStatesOf(&rts[0].Context, owner, 1)
	rts[0].Context.StateNo, rts[0].Context.MoveType = 900, 'A'
	res := versionTick(t, state, progs, rts, 1)
	state, rts = &res.State, res.Fighters
	cfg := TickConfig{Bounds: testBounds(), Screen: [2]float64{-300, 5}, Tick: 2, ComboWindow: 60}
	res, err := Tick(*state, progs, rts, [2]input.TickInput{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// movement.stand.friction of an Ikemen GO character that writes none: 0.85 (v1.0.0, char.go:501).
	if got := res.Fighters[match.SideP1].Context.CornerMul; !approx(got, 0.85) {
		t.Errorf("the push is multiplied by %v in an Ikemen GO character's states, want its friction 0.85", got)
	}
}
