package engine

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Whose states a hit puts the fighter in: p2stateno gives the attacker's, or the fighter's own with p2getp1state 0, and
// the common get-hit states are the attacker's with p2getp1state 1 (v1.0.0, bytecode.go:7664-7668, char.go:10973-10976,
// 12571-12573). Both characters have the states 5000 and 9400; the attacker is of 320 pixels, the victim of 640.

// statesOfAll gives prog the empty states 5000 and 9400.
func statesOfAll(prog FighterProgram) FighterProgram {
	for _, number := range []int{5000, 9400} {
		prog.States[number] = cns.StateDef{Number: number, Type: cns.StateTypeStanding}
	}
	return prog
}

// hitOnWideVictim plays one tick in which P1's HitDef, with params, meets P2 as prepare left it, and returns P2.
func hitOnWideVictim(t *testing.T, params map[string]string, prepare func(*evaluator.Context)) evaluator.Context {
	t.Helper()
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	attacker := statesOfAll(timedHitProgram("Time = 0", params))
	state, progs, rts := projMatch(t, attacker, 20)
	progs[1] = statesOfAll(hurtProgram())
	progs[1].Constants = wide
	var rtErr error
	rts[1], rtErr = progs[1].NewRuntime(state.Fighters[1])
	if rtErr != nil {
		t.Fatal(rtErr)
	}
	if prepare != nil {
		prepare(&rts[1].Context)
		state.Fighters[1] = rts[1].Context.FighterState
	}
	res, _ := runProj(t, state, progs, rts, 1)
	return res.Fighters[1].Context
}

func TestTick_P2StateNoWithP2GetP1StateZero_PutsTheVictimInItsOwnState(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2stateno": "9400", "p2getp1state": "0"}, nil)
	if c.StateNo != 9400 || c.InOpponentStates || c.Scl() != 0.5 || c.MoveType != 'H' || c.Ctrl {
		t.Errorf("state %d, in the attacker's states %v, space %v, move type %c, ctrl %v, want its own 9400, in its space 0.5, H, no control",
			c.StateNo, c.InOpponentStates, c.Scl(), c.MoveType, c.Ctrl)
	}
}

func TestTick_P2StateNoWithP2GetP1StateZero_LeavesTheCustomStateTheVictimWasIn(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2stateno": "9400", "p2getp1state": "0"}, func(ctx *evaluator.Context) {
		ctx.InOpponentStates, ctx.StateOwner = true, 0
	})
	if c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("in the attacker's states %v, space %v, want its own states, in its space 0.5", c.InOpponentStates, c.Scl())
	}
}

func TestTick_P2StateNoWithP2GetP1StateOne_PutsTheVictimInTheAttackersState(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2stateno": "9400", "p2getp1state": "1"}, nil)
	if c.StateNo != 9400 || !c.InOpponentStates || c.StateOwner != 0 || c.Scl() != 1 {
		t.Errorf("state %d, in the attacker's states %v (owner %d), space %v, want 9400 in the attacker's, slot 0, space 1",
			c.StateNo, c.InOpponentStates, c.StateOwner, c.Scl())
	}
}

func TestTick_P2StateNoAlone_PutsTheVictimInTheAttackersState(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2stateno": "9400"}, nil)
	if c.StateNo != 9400 || !c.InOpponentStates || c.Scl() != 1 {
		t.Errorf("state %d, in the attacker's states %v, space %v, want 9400 in the attacker's, space 1", c.StateNo, c.InOpponentStates, c.Scl())
	}
}

func TestTick_AHitOfTypeNoneWithP2GetP1StateZero_PutsTheVictimInItsOwnState(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2stateno": "9400", "p2getp1state": "0", "ground.type": "None"}, nil)
	if c.StateNo != 9400 || c.InOpponentStates || c.Scl() != 0.5 || c.MoveType != 'H' {
		t.Errorf("state %d, in the attacker's states %v, space %v, move type %c, want its own 9400, in its space 0.5, H", c.StateNo, c.InOpponentStates, c.Scl(), c.MoveType)
	}
}

// Without p2stateno, p2getp1state 1 gives the attacker's common get-hit state, and without it the victim's own.
func TestTick_P2GetP1StateOneWithoutP2StateNo_PutsTheVictimInTheAttackersGetHitState(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2getp1state": "1"}, nil)
	if c.StateNo != 5000 || !c.InOpponentStates || c.StateOwner != 0 || c.Scl() != 1 {
		t.Errorf("state %d, in the attacker's states %v (owner %d), space %v, want 5000 in the attacker's, slot 0, space 1",
			c.StateNo, c.InOpponentStates, c.StateOwner, c.Scl())
	}
}

func TestTick_AHitWithoutP2GetP1State_PutsTheVictimInItsOwnGetHitState(t *testing.T) {
	c := hitOnWideVictim(t, nil, nil)
	if c.StateNo != 5000 || c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("state %d, in the attacker's states %v, space %v, want its own 5000, space 0.5", c.StateNo, c.InOpponentStates, c.Scl())
	}
}

// A guard is not affected by p2getp1state (char.go:12571, 12585-12593).
func TestTick_AGuardedHitWithP2GetP1StateOne_KeepsTheVictimInItsOwnStates(t *testing.T) {
	c := hitOnWideVictim(t, map[string]string{"p2getp1state": "1", "guardflag": "MA"}, func(ctx *evaluator.Context) {
		ctx.StateNo, ctx.Guarding = 130, true
	})
	if !c.GetHit.Guarded || c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("guarded %v, in the attacker's states %v, space %v, want a guard in its own states, space 0.5", c.GetHit.Guarded, c.InOpponentStates, c.Scl())
	}
}

func TestReverse_P2StateNoWithP2GetP1StateZero_PutsTheAttackerInItsOwnState(t *testing.T) {
	c := reversedAttacker(t, map[string]string{"p2stateno": "0", "p2getp1state": "0"}, true, nil)
	if c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("in the reverser's states %v, space %v, want its own states, space 0.5", c.InOpponentStates, c.Scl())
	}
}

func TestTick_AProjectileWithP2GetP1StateZero_PutsTheVictimInItsOwnState(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	state, progs, rts := projMatch(t, statesOfAll(casterProgram(map[string]string{"p2stateno": "9400", "p2getp1state": "0"})), 60)
	progs[1] = statesOfAll(hurtProgram())
	progs[1].Constants = wide
	rts[1], err = progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 20)
	c := res.Fighters[1].Context
	if !c.GetHit.Active || c.StateNo != 9400 || c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("hit %v, state %d, in the attacker's states %v, space %v, want its own 9400, space 0.5", c.GetHit.Active, c.StateNo, c.InOpponentStates, c.Scl())
	}
}

// A state the character that gives it lacks is entered empty, warned, with move type H and no control (stateChange1,
// v1.0.0, char.go:6640-6647, 10976-10981): 7777 is in no character.
func TestTick_P2StateNoOfAStateNoCharacterHas_EntersItEmptyWarnedInTheStatesGiven(t *testing.T) {
	for _, tc := range []struct {
		name           string
		params         map[string]string
		attackersState bool
	}{
		{"p2getp1state 0", map[string]string{"p2stateno": "7777", "p2getp1state": "0"}, false},
		{"p2getp1state 1", map[string]string{"p2stateno": "7777", "p2getp1state": "1"}, true},
		{"of type none, 0", map[string]string{"p2stateno": "7777", "p2getp1state": "0", "ground.type": "None"}, false},
		{"of type none, 1", map[string]string{"p2stateno": "7777", "p2getp1state": "1", "ground.type": "None"}, true},
	} {
		c := hitOnWideVictim(t, tc.params, nil)
		if c.StateNo != 7777 || c.InOpponentStates != tc.attackersState || c.MoveType != 'H' || c.Ctrl || !slices.Contains(c.Warnings, "changed to invalid state 7777 (from state 0)") {
			t.Errorf("%s: state %d, in the attacker's states %v, move type %c, ctrl %v, warnings %q, want an empty 7777 (attacker's %v), H, no control, warned",
				tc.name, c.StateNo, c.InOpponentStates, c.MoveType, c.Ctrl, c.Warnings, tc.attackersState)
		}
	}
}

func TestReverse_P2StateNoOfAStateNoCharacterHas_EntersItEmptyWarned(t *testing.T) {
	for _, value := range []string{"0", "1"} {
		c := reversedAttacker(t, map[string]string{"p2stateno": "7777", "p2getp1state": value}, true, nil)
		if c.StateNo != 7777 || c.MoveType != 'H' || c.Ctrl || !slices.Contains(c.Warnings, "changed to invalid state 7777 (from state 0)") {
			t.Errorf("p2getp1state %s: state %d, move type %c, ctrl %v, warnings %q, want an empty 7777, H, no control, warned", value, c.StateNo, c.MoveType, c.Ctrl, c.Warnings)
		}
	}
}

// The same stateChange1 for p1stateno: the attacker enters a state that is nowhere empty, with no control.
func TestTick_P1StateNoOfAStateNoCharacterHas_SendsTheAttackerIntoItEmpty(t *testing.T) {
	state, progs, rts := projMatch(t, statesOfAll(timedHitProgram("Time = 0", map[string]string{"p1stateno": "7777"})), 20)
	res, _ := runProj(t, state, progs, rts, 1)
	c := res.Fighters[0].Context
	if c.StateNo != 7777 || c.Ctrl {
		t.Errorf("attacker in state %d, ctrl %v, want an empty 7777 with no control", c.StateNo, c.Ctrl)
	}
}

func TestReverse_P1StateNoOfAStateNoCharacterHas_SendsTheReverserIntoItEmpty(t *testing.T) {
	reverser, _ := reversedWithPrepare(t, map[string]string{"p1stateno": "7777"}, false, nil, nil)
	if reverser.StateNo != 7777 || reverser.Ctrl {
		t.Errorf("reverser in state %d, ctrl %v, want an empty 7777 with no control", reverser.StateNo, reverser.Ctrl)
	}
}

// In a trade the p1stateno and the p2stateno that goes with it are not entered, nor the attacker's common get-hit states
// (the nightly 4aa65050, char.go:12105, 12731): P1's hit carries p1stateno and p2getp1state 1, P2 hits P1 as well.
func TestTick_ATradeWithP1StateNo_GivesNoStatesOfTheAttacker(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	attacker := statesOfAll(timedHitProgram("Time = 0", map[string]string{"p1stateno": "9400", "p2getp1state": "1"}))
	victim := statesOfAll(timedHitProgram("Time = 0", nil))
	victim.Constants = wide
	for _, prog := range []FighterProgram{attacker, victim} {
		def := prog.States[0]
		def.MoveType = cns.MoveTypeAttack
		prog.States[0] = def
		for i := range prog.Animations {
			for j := range prog.Animations[i].Frames {
				prog.Animations[i].Frames[j].Clsn2 = prog.Animations[i].Frames[j].Clsn1
			}
		}
	}
	state, progs, rts := projMatch(t, attacker, 20)
	progs[1] = victim
	rts[1], err = victim.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 1)
	c := res.Fighters[1].Context
	if !c.GetHit.Active || c.InOpponentStates || c.Scl() != 0.5 {
		t.Errorf("hit %v, in the attacker's states %v, space %v, want a hit in its own states, space 0.5", c.GetHit.Active, c.InOpponentStates, c.Scl())
	}
}

// P1 runs the state 50 of P2, whose HitDef or Projectile it arms: hd.statePN is P2 (char.go:835-841, 10973-10976,
// 11652), the states that ran it, while the common get-hit states are those of who hits (ghv.playerno, char.go:12571).
func hitFromForeignStates(t *testing.T, typ string, params map[string]string) (thrower, victim evaluator.Context) {
	t.Helper()
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	written := map[string]string{"damage": "30", "attr": "S, NA"}
	ticks, distance := 1, 20.0
	if typ == "Projectile" {
		written = map[string]string{"projanim": "100", "velocity": "4, 0", "attr": "S, SP", "damage": "40", "offset": "20, 0"}
		ticks, distance = 20, 60
	}
	for k, v := range params {
		written[k] = v
	}
	attacker := statesOfAll(timedHitProgram("Time = -5", nil))
	attacker.Animations = append(attacker.Animations, casterProgram(nil).Animations[1])
	state, progs, rts := projMatch(t, attacker, distance)
	host := statesOfAll(hurtProgram())
	host.Constants = wide
	// Only the host has 9600: P1 has 9500 alone.
	host.States[9600] = cns.StateDef{Number: 9600, Type: cns.StateTypeStanding}
	attacker.States[9500] = cns.StateDef{Number: 9500, Type: cns.StateTypeStanding}
	host.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding, MoveType: cns.MoveTypeAttack, Controllers: []cns.Controller{{Type: typ, Triggers: []string{"Time = 0"}, Parameters: written}}}
	progs[0], progs[1] = attacker, host
	rts[1], err = host.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	c := &rts[0].Context
	c.StateNo, c.InOpponentStates, c.StateOwner = 50, true, 1
	state.Fighters[0] = c.FighterState
	res, _ := runProj(t, state, progs, rts, ticks)
	return res.Fighters[0].Context, res.Fighters[1].Context
}

func TestTick_AHitRunInAnotherCharactersStates_GivesThoseStates(t *testing.T) {
	_, victim := hitFromForeignStates(t, "HitDef", map[string]string{"p2stateno": "9400"})
	if victim.StateNo != 9400 || victim.InOpponentStates || victim.Scl() != 0.5 {
		t.Errorf("victim in state %d, in the attacker's states %v, space %v, want its own 9400, space 0.5 (the states that ran the HitDef are its own)", victim.StateNo, victim.InOpponentStates, victim.Scl())
	}
}

func TestTick_AProjectileThrownInAnotherCharactersStates_GivesThoseStates(t *testing.T) {
	_, victim := hitFromForeignStates(t, "Projectile", map[string]string{"p2stateno": "9400"})
	if !victim.GetHit.Active || victim.StateNo != 9400 || victim.InOpponentStates || victim.Scl() != 0.5 {
		t.Errorf("hit %v, victim in state %d, in the attacker's states %v, space %v, want its own 9400, space 0.5", victim.GetHit.Active, victim.StateNo, victim.InOpponentStates, victim.Scl())
	}
}

func TestTick_AP1StateNoOfAHitRunInAnotherCharactersStates_IsEnteredInThoseStates(t *testing.T) {
	thrower, _ := hitFromForeignStates(t, "HitDef", map[string]string{"p1stateno": "9600"})
	if thrower.StateNo != 9600 || !thrower.InOpponentStates || thrower.StateOwner != 1 || thrower.Ctrl {
		t.Errorf("attacker in state %d, in another's states %v (owner %d), ctrl %v, want 9600 of slot 1, no control", thrower.StateNo, thrower.InOpponentStates, thrower.StateOwner, thrower.Ctrl)
	}
}

func TestTick_TheCommonGetHitStatesOfAHitRunInAnotherCharactersStates_AreTheAttackersOwn(t *testing.T) {
	_, victim := hitFromForeignStates(t, "HitDef", map[string]string{"p2getp1state": "1"})
	if victim.StateNo != 5000 || !victim.InOpponentStates || victim.StateOwner != 0 || victim.Scl() != 1 {
		t.Errorf("victim in state %d, in the attacker's states %v (owner %d), space %v, want 5000 of slot 0, space 1", victim.StateNo, victim.InOpponentStates, victim.StateOwner, victim.Scl())
	}
}

// A ReversalDef run in the attacker's own states (slot 1 here) gives the attacker those.
func TestReverse_AReversalDefRunInTheAttackersStates_GivesTheAttackersOwn(t *testing.T) {
	_, attacker := reversedWithPrepare(t, map[string]string{"p2stateno": "0"}, true, nil, func(ctx *evaluator.Context) { ctx.HitDef.Owner = 1 })
	if attacker.InOpponentStates || attacker.Scl() != 0.5 {
		t.Errorf("in the reverser's states %v, space %v, want its own states, space 0.5", attacker.InOpponentStates, attacker.Scl())
	}
}

// The common get-hit state the attacker lacks is entered empty, warned on the attacker's program, not the victim's (which has it).
func TestTick_TheAttackersCommonGetHitStateItLacks_IsWarned(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	attacker := timedHitProgram("Time = 0", map[string]string{"p2getp1state": "1"})
	state, progs, rts := projMatch(t, attacker, 20)
	progs[1] = statesOfAll(hurtProgram())
	progs[1].Constants = wide
	rts[1], err = progs[1].NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 1)
	c := res.Fighters[1].Context
	if !c.InOpponentStates || !slices.Contains(c.Warnings, "changed to invalid state 5000 (from state 0)") {
		t.Errorf("in the attacker's states %v, warnings %q, want its empty 5000, warned", c.InOpponentStates, c.Warnings)
	}
}

// A HitOverride that names no state (stateno -1) leaves the common get-hit change, and the attacker's states with p2getp1state 1.
func TestTick_AHitOverrideOfNoStateWithP2GetP1StateOne_GivesTheAttackersGetHitState(t *testing.T) {
	attr, err := evaluator.ParseAttr("SCA, AA", false)
	if err != nil {
		t.Fatal(err)
	}
	c := hitOnWideVictim(t, map[string]string{"p2getp1state": "1"}, func(ctx *evaluator.Context) {
		ctx.HitOverrides[0] = evaluator.HitOverride{Attr: attr, StateNo: -1, Time: -1}
	})
	if c.StateNo != 5000 || !c.InOpponentStates || c.StateOwner != 0 {
		t.Errorf("state %d, in the attacker's states %v (owner %d), want 5000 of the attacker", c.StateNo, c.InOpponentStates, c.StateOwner)
	}
}

// A fighter an earlier hit of the tick sent into a state takes nothing of the later ones: the first hit's states stay.
func TestTick_TwoHitsInATick_TheFirstOnesStatesStay(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second string
		attackers     bool
	}{
		{"own, then the attacker's", "0", "1", false},
		{"the attacker's, then own", "1", "0", true},
	} {
		wide, err := evaluator.ParseConstantFilesAt(640, 480)
		if err != nil {
			t.Fatal(err)
		}
		state, progs, rts := projMatch(t, statesOfAll(timedHitProgram("Time = -5", nil)), 20)
		progs[1] = statesOfAll(hurtProgram())
		progs[1].Constants = wide
		rts[1], err = progs[1].NewRuntime(state.Fighters[1])
		if err != nil {
			t.Fatal(err)
		}
		var runtimes [match.MaxPlayers]FighterRuntime
		var programs [match.MaxPlayers]FighterProgram
		runtimes[0], runtimes[1], programs[0], programs[1] = rts[0], rts[1], progs[0], progs[1]
		getter := hitGetter{ref: evaluator.TargetRef{Slot: 1}, rt: &runtimes[1]}
		var sounds [match.MaxPlayers][]evaluator.SoundEvent
		team := teamStateOf(*state)
		for _, value := range []string{tc.first, tc.second} {
			hitDef := cns.Controller{Type: "HitDef", Parameters: map[string]string{"attr": "S, NA", "damage": "30", "p2stateno": "9400", "p2getp1state": value}}
			hit, guarded, params := strike(&runtimes, 0, getter, hitDef, resolveParams(hitDef, &runtimes[0].Context, false), &runtimes[0].Context, false, comboClock{tick: 1, window: 60}, &sounds)
			if err := applyHitReaction(&team, &programs, &runtimes, striker{slot: 0, rt: &runtimes[0]}, getter, params, hit, guarded); err != nil {
				t.Fatal(err)
			}
		}
		c := runtimes[1].Context
		if c.StateNo != 9400 || c.InOpponentStates != tc.attackers {
			t.Errorf("%s: state %d, in the attacker's states %v, want 9400 with %v", tc.name, c.StateNo, c.InOpponentStates, tc.attackers)
		}
	}
}

// A state nobody has is entered with nothing of a StateDef: the move type and the contact of the hit stay (stateChange1
// makes it of type U, and its empty StateDef clears nothing, v1.0.0, char.go:6639-6647, bytecode.go:15527-15551).
func TestTick_AttackerInAStateNoCharacterHas_KeepsItsMoveTypeAndContact(t *testing.T) {
	attacker := statesOfAll(timedHitProgram("Time = 0", map[string]string{"p1stateno": "7777", "pausetime": "2, 2"}))
	def := attacker.States[0]
	def.MoveType = cns.MoveTypeAttack
	attacker.States[0] = def
	state, progs, rts := projMatch(t, attacker, 20)
	res, _ := runProj(t, state, progs, rts, 6)
	c := res.Fighters[0].Context
	if c.StateNo != 7777 || c.MoveType != 'A' || c.MoveContactTime < 2 {
		t.Errorf("state %d, move type %c, contact time %d, want 7777, A and a contact that goes on counting", c.StateNo, c.MoveType, c.MoveContactTime)
	}
}

// A projectile takes the states of the code that throws it, not of the states its thrower runs (hd.statePN =
// sys.workingState.playerNo, v1.0.0, char.go:835, bytecode.go:8098-8112).
var projectileParams = map[string]string{"projanim": "100", "velocity": "4, 0", "attr": "S, SP", "damage": "40", "offset": "20, 0", "p2stateno": "9400"}

func throwingProgram() FighterProgram {
	attacker := statesOfAll(timedHitProgram("Time = -5", nil))
	attacker.Animations = append(attacker.Animations, casterProgram(nil).Animations[1])
	return attacker
}

func TestTick_AProjectileThrownByItsThrowersOwnNegativeState_GivesItsThrowersStates(t *testing.T) {
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	attacker := throwingProgram()
	attacker.States[-2] = cns.StateDef{Number: -2, Controllers: []cns.Controller{{Type: "Projectile", Triggers: []string{"Time = 0 && StateNo = 50"}, Parameters: projectileParams}}}
	state, progs, rts := projMatch(t, attacker, 60)
	host := statesOfAll(hurtProgram())
	host.Constants = wide
	host.States[50] = cns.StateDef{Number: 50, Type: cns.StateTypeStanding}
	progs[0], progs[1] = attacker, host
	rts[1], err = host.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	c := &rts[0].Context
	c.StateNo, c.InOpponentStates, c.StateOwner = 50, true, 1
	state.Fighters[0] = c.FighterState
	res, _ := runProj(t, state, progs, rts, 20)
	victim := res.Fighters[1].Context
	if victim.StateNo != 9400 || !victim.InOpponentStates || victim.StateOwner != 0 || victim.Scl() != 1 {
		t.Errorf("victim in state %d, in the attacker's states %v (owner %d), space %v, want 9400 of slot 0, space 1", victim.StateNo, victim.InOpponentStates, victim.StateOwner, victim.Scl())
	}
}

func TestTick_AProjectileThrownByARedirectOfAnotherCharactersState_GivesThatCharactersStates(t *testing.T) {
	params := map[string]string{}
	for k, v := range projectileParams {
		params[k] = v
	}
	params["redirectid"] = "EnemyNear, ID"
	attacker := throwingProgram()
	state, progs, rts := projMatch(t, attacker, 60)
	host := statesOfAll(hurtProgram())
	wide, err := evaluator.ParseConstantFilesAt(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	host.Constants = wide
	def := host.States[0]
	def.Controllers = []cns.Controller{{Type: "Projectile", Triggers: []string{"Time = 0"}, Parameters: params}}
	host.States[0] = def
	progs[1] = host
	rts[1], err = host.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 20)
	victim := res.Fighters[1].Context
	if !victim.GetHit.Active || victim.StateNo != 9400 || victim.InOpponentStates || victim.Scl() != 0.5 {
		t.Errorf("hit %v, victim in state %d, in the attacker's states %v, space %v, want its own 9400, space 0.5", victim.GetHit.Active, victim.StateNo, victim.InOpponentStates, victim.Scl())
	}
}

// A projectile with p1stateno goes through the refusal of a HitDef with one: its thrower was hit this tick (v1.0.0, char.go:10831).
func TestTick_AProjectileWithP1StateNo_MissesWhenItsThrowerWasHitThisTick(t *testing.T) {
	caster := statesOfAll(casterProgram(map[string]string{"p1stateno": "9400", "velocity": "0, 0", "offset": "20, 0"}))
	box := hurtProgram().Animations[0].Frames[0].Clsn2
	caster.Animations[0].Frames[0].Clsn2 = box
	state, progs, rts := projMatch(t, caster, 20)
	foe := statesOfAll(timedHitProgram("Time = 0", nil))
	foe.Animations[0].Frames[0].Clsn2 = box
	progs[1] = foe
	var err error
	rts[1], err = foe.NewRuntime(state.Fighters[1])
	if err != nil {
		t.Fatal(err)
	}
	res, _ := runProj(t, state, progs, rts, 1)
	if thrower := res.Fighters[0].Context; thrower.StateNo == 9400 || res.Fighters[1].Context.GetHit.Active {
		t.Errorf("thrower in state %d, victim hit %v, want the hit of the projectile refused", thrower.StateNo, res.Fighters[1].Context.GetHit.Active)
	}
}
