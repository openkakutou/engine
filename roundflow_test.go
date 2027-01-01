package engine

import (
	"github.com/openkakutou/engine/v2/input"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// A win is perfect by checkPerfect (v1.0.0, system.go:3496-3504, 3535-3539, 3575-3579):
// the winning side, every present member of it, on standby or not, at full
// life; only a KO or a timeout win can be perfect.
func TestWinKindOf_PerfectByOutcomeSideAndMembers(t *testing.T) {
	const full = 1000
	cases := []struct {
		name    string
		outcome round.Outcome
		winner  match.Side
		present uint8
		standby uint8
		sides   [match.MaxPlayers]match.Side
		health  [match.MaxPlayers]int
		want    bool
	}{
		{"P1 side KO win, both members full", round.OutcomeKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, full, 0}, true},
		{"P2 side KO win, both members full", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{0, full, 0, full}, true},
		{"P2 side KO win, the second member short", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{0, full, 0, full - 1}, false},
		{"P2 side KO win, the losers' life does not count", round.OutcomeKO, match.SideP2, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{1, full, 1, full}, true},
		{"timeout win, both members full", round.OutcomeTimeout, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 10, full, 10}, true},
		{"timeout win, one member short", round.OutcomeTimeout, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 10, full - 1, 10}, false},
		{"a winning member absent from the field does not count", round.OutcomeKO, match.SideP1, 0b1011, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, 0, 0}, true},
		{"a winning member on standby short of life counts", round.OutcomeKO, match.SideP1, 0b1111, 0b0100, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, 400, 0}, false},
		{"a winning member on standby at full life is perfect", round.OutcomeKO, match.SideP1, 0b1111, 0b0100, [8]match.Side{0, 1, 0, 1}, [8]int{full, 0, full, 0}, true},
		{"a neutral member short of life is left out", round.OutcomeKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, -1, 1}, [8]int{full, 0, 5, 0}, true},
		{"double KO is never perfect", round.OutcomeDoubleKO, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, full, full, full}, false},
		{"timeout draw is never perfect", round.OutcomeTimeoutDraw, match.SideP1, 0b1111, 0, [8]match.Side{0, 1, 0, 1}, [8]int{full, full, full, full}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := match.TeamState{Present: c.present, Standby: c.standby}
			var runtimes [match.MaxPlayers]FighterRuntime
			for slot := range runtimes {
				state.Fighters[slot].Side = c.sides[slot]
				state.Fighters[slot].Health = c.health[slot]
				runtimes[slot].Context.LifeMax = full
			}
			got := winKindOf(round.RoundResult{Outcome: c.outcome, Winner: c.winner}, &state, &runtimes, DefaultClutchThreshold).perfect
			if got != c.want {
				t.Errorf("perfect = %v, want %v", got, c.want)
			}
		})
	}
}

// The poses are entered by a living fighter not in a hit pause
// (`!p[0].hitPause()`, system.go:3535): a fighter in hit shake is posed, one in
// the attacker's hit pause is not (char.go:9510).
func TestPoseFighter_EntersThePoseOfAShakingFighterButNotOfOneInHitPause(t *testing.T) {
	states := map[int]cns.StateDef{
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		180: {Number: 180, Type: cns.StateTypeStanding},
	}
	prog := FighterProgram{States: states}
	cases := []struct {
		name      string
		hitPause  int
		shake     int
		wantState int
	}{
		{"shaking", 0, 5, 180},
		{"in hit pause", 3, 0, 0},
		{"free", 0, 0, 180},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := match.FighterState{Side: match.SideP1, Health: 1000}
			rt, err := newRuntimeFromStates(fs, states)
			if err != nil {
				t.Fatal(err)
			}
			rt.HitPause, rt.Context.GetHit.HitShakeTime = c.hitPause, c.shake
			result := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
			if err := poseFighter(prog, &rt, &fs, match.SideP1, result); err != nil {
				t.Fatal(err)
			}
			if rt.Context.StateNo != c.wantState || fs.StateNo != c.wantState {
				t.Errorf("state %d (match state %d), want %d", rt.Context.StateNo, fs.StateNo, c.wantState)
			}
		})
	}
}

// A fighter held in its opponent's custom state, as Dee Jay is in the state
// 182 of its opponent, is taken to its own pose by the round's end: selfState
// enters it with the fighter's own player number (selfState, char.go:7061-7069), when it next acts.
func TestPoseFighter_AFighterInItsOpponentsStatesEntersItsOwnPose(t *testing.T) {
	states := map[int]cns.StateDef{
		0: {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		// A pose state has an anim of the fighter's own, which moves the animation back (char.go:5490).
		180: {Number: 180, Type: cns.StateTypeStanding, Anim: 180},
	}
	fs := match.FighterState{Side: match.SideP1, Health: 1000}
	rt, err := newRuntimeFromStates(fs, states)
	if err != nil {
		t.Fatal(err)
	}
	rt.Context.InOpponentStates, rt.Context.AnimSource = true, evaluator.AnimSource{Anim: 2}
	result := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	if err := poseFighter(FighterProgram{States: states}, &rt, &fs, match.SideP1, result); err != nil {
		t.Fatal(err)
	}
	if rt.Context.InOpponentStates || rt.Context.StateNo != 180 || !rt.Context.StateEntryPending {
		t.Errorf("in its opponent's states (%v), state %d (waits to be entered: %v), want its own 180, to enter", rt.Context.InOpponentStates, rt.Context.StateNo, rt.Context.StateEntryPending)
	}
	def, _ := FighterProgram{States: states}.stateHeader(180)
	if _, err := enterState(&rt.Context, def); err != nil {
		t.Fatal(err)
	}
	if !rt.Context.AnimIsOwn() {
		t.Error("its own pose shows its opponent's animation")
	}
}

// The start of the fight changes the number of a fighter's state, which it enters when it acts (stateChange1,
// char.go:6561-6702): Andy, in the air at that tick and holding down, stands for a tick before it crouches.
func TestStartFight_AFighterInTheAirDoesNotCrouchInItsFirstTick(t *testing.T) {
	states := map[int]cns.StateDef{
		0:   {Number: 0, Type: cns.StateTypeStanding, Ctrl: true},
		10:  {Number: 10, Type: cns.StateTypeCrouching},
		690: {Number: 690, Type: cns.StateTypeAir},
	}
	prog := FighterProgram{States: states}
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.StateNo, rts[0].Context.StateType = 690, 'A'
	state.Fighters[0].StateNo = 690
	if err := StartFight(progs, state, &rts); err != nil {
		t.Fatal(err)
	}
	s := *state
	var got []int
	for i := 1; i <= 2; i++ {
		res, err := Tick(s, progs, rts, [2]input.TickInput{{Down: true}}, TickConfig{Bounds: testBounds(), Tick: i, ComboWindow: 60})
		if err != nil {
			t.Fatal(err)
		}
		s, rts = res.State, res.Fighters
		got = append(got, res.State.Fighters[0].StateNo)
	}
	if got[0] != 0 || got[1] != 10 {
		t.Errorf("states %v in the first two ticks, want 0 then 10", got)
	}
}

// GSF_intro is a global flag: AssertSpecial intro from a helper holds the round
// clock too (assertSpecial_flag_g, compiler_functions.go:146). Sagat (CVS2)
// asserts it from its groove helper while the selection shows.
func TestIntroAsserted_ByAHelper_HoldsTheRound(t *testing.T) {
	var asserted evaluator.AssertFlags
	if err := asserted.Set("intro", true); err != nil {
		t.Fatal(err)
	}
	rt := &FighterRuntime{Helpers: []Helper{{}}}
	if IntroAsserted(rt) {
		t.Error("intro asserted by nobody")
	}
	rt.Helpers[0].Context.Asserted = asserted
	if !IntroAsserted(rt) {
		t.Error("intro asserted by a helper does not hold the round")
	}
}

// system.go:3446-3460: RoundState 4 waits for a player that is not over_ko
// (SCF_over_ko, set once it has reached state 5150, char.go:12807-12809), in
// control, idle and standing. A knocked out fighter still falling or lying down
// in a hit state is waited for (Dark Phoenix against Kung Fu Man: RoundState 4
// at tick 909, not 902).
func TestSettled_KnockedOutFighter_IsSettledOnceItHasReachedTheKOState(t *testing.T) {
	var rt FighterRuntime
	rt.Context.StateNo, rt.Context.MoveType, rt.Context.StateType = 5110, 'H', 'L'
	if Settled(&rt) {
		t.Fatal("a fighter with no life, still in 5110, is settled")
	}
	rt.Context.StateNo = 5150
	markOverKO(&rt.Context)
	rt.Context.StateNo = 5160 // over_ko stays set once reached
	if !Settled(&rt) {
		t.Error("a fighter that has reached 5150 is not settled")
	}
}

func TestMarkOverKO_AFighterWithLifeBeforeTheRoundEndsIsNoMoreOverKO(t *testing.T) {
	var ctx evaluator.Context
	ctx.OverKO = true
	ctx.Health, ctx.RoundState = 1000, 2
	markOverKO(&ctx)
	if ctx.OverKO {
		t.Error("an alive fighter in the fight is still over_ko")
	}
	ctx.OverKO, ctx.RoundEnded = true, true
	markOverKO(&ctx)
	if !ctx.OverKO {
		t.Error("the flag was cleared after the round ended (char.go:12804)")
	}
}

// AssertSpecial intro is a flag of the match (sys.specialFlag), set for the tick whoever asserts it: a helper that
// destroys itself in the same tick holds the round for it (B.Jenet's 194: the fight starts a tick later).
func TestTick_AHelperThatIsDestroyedStillAssertedIntroForItsTick(t *testing.T) {
	prog := spawnerProgram(nil)
	st := prog.States[1000]
	st.Controllers = []cns.Controller{ctrlWith("AssertSpecial", "1", map[string]string{"flag": "intro"}), ctrlWith("DestroySelf", "Time = 1", nil)}
	prog.States[1000] = st
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	for i, want := range []bool{true, true, false} {
		if got := IntroAsserted(&all[i].Fighters[0]); got != want {
			t.Errorf("tick %d: intro asserted %v, want %v", i+1, got, want)
		}
	}
}

// roundEndDecision (v1.0.0, system.go:3510-3522, 3548-3552, 3611-3630): a win that is not perfect is a clutch
// one when no winner has more than the threshold of its life; after a KO, a hyper that last hit one of the
// winners' targets makes it a hyper win, else a special a special win.
func TestWinKindOf_ClutchSpecialAndHyper(t *testing.T) {
	const special, hyper = "S, SA", "S, HA"
	p2 := evaluator.TargetRef{Slot: 1}
	for _, c := range []struct {
		name    string
		outcome round.Outcome
		life    int
		attr    string
		targets []evaluator.TargetRef
		want    winKind
	}{
		{"at the threshold", round.OutcomeKO, 100, "S, NA", []evaluator.TargetRef{p2}, winKind{clutch: true}},
		{"above it", round.OutcomeKO, 101, "S, NA", []evaluator.TargetRef{p2}, winKind{}},
		{"a perfect win is no clutch one", round.OutcomeKO, 1000, "S, NA", nil, winKind{perfect: true}},
		{"by a special", round.OutcomeKO, 500, special, []evaluator.TargetRef{p2}, winKind{special: true}},
		{"by a hyper", round.OutcomeKO, 500, hyper, []evaluator.TargetRef{p2}, winKind{hyper: true}},
		{"the loser is no target any more", round.OutcomeKO, 500, hyper, nil, winKind{}},
		{"time over", round.OutcomeTimeout, 90, hyper, []evaluator.TargetRef{p2}, winKind{clutch: true}},
		{"double KO", round.OutcomeDoubleKO, 0, hyper, []evaluator.TargetRef{p2}, winKind{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			state := match.TeamState{Present: 0b11}
			var runtimes [match.MaxPlayers]FighterRuntime
			state.Fighters[0].Health = c.life
			state.Fighters[1].Side = match.SideP2
			state.Fighters[1].KnockedOut = c.outcome != round.OutcomeTimeout
			runtimes[0].Context.LifeMax, runtimes[1].Context.LifeMax = 1000, 1000
			runtimes[0].Context.Targets = c.targets
			runtimes[1].Context.GetHit.Attr, _ = evaluator.ParseAttr(c.attr, true)
			got := winKindOf(round.RoundResult{Outcome: c.outcome, Winner: match.SideP1}, &state, &runtimes, DefaultClutchThreshold)
			if got != c.want {
				t.Errorf("winKindOf = %+v, want %+v", got, c.want)
			}
		})
	}
}

// winKindOf is the kind of the win of result taken in a round of its own.
func winKindOf(result round.RoundResult, state *match.TeamState, runtimes *[match.MaxPlayers]FighterRuntime, threshold int) winKind {
	var rec roundRecord
	rec.decide(result, state, runtimes, threshold)
	return rec.kindOf(result)
}
