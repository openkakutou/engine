package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// roundStartState is the state a fighter enters at a round's start
// (system.go:2595): common1's initialisation, which goes on to the intro.
const roundStartState = 5900

// setRoundProgress gives a fighter the round's state for this tick: 2 (the
// fight) without one.
func setRoundProgress(ctx *evaluator.Context, p *RoundProgress) {
	if p == nil {
		ctx.RoundState, ctx.RoundEnd, ctx.RoundTimerMax, ctx.RoundNoDamage = 2, evaluator.RoundEnd{}, 0, false
		return
	}
	ctx.RoundState, ctx.RoundTimerMax, ctx.RoundNoDamage = p.State, p.TimerMax, p.NoDamage
	ctx.RoundEnd = evaluator.RoundEnd{MatchOver: p.MatchOver}
	switch p.Result.Outcome {
	case round.OutcomeKO:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Winner: p.Result.Winner, KO: true, Perfect: p.Perfect, MatchOver: p.MatchOver}
	case round.OutcomeTimeout:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Winner: p.Result.Winner, Perfect: p.Perfect, MatchOver: p.MatchOver}
	case round.OutcomeDoubleKO:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Draw: true, KO: true, MatchOver: p.MatchOver}
	case round.OutcomeTimeoutDraw:
		ctx.RoundEnd = evaluator.RoundEnd{Decided: true, Draw: true, MatchOver: p.MatchOver}
	}
}

// winnerPerfect is checkPerfect for the winner of a decided round
// (system.go:3555-3564, 3598-3599, 3633-3634): every present member of the
// winning side, on standby or not, is at full life, a neutral one excepted.
// runtimes holds a fighter per slot of state.
func winnerPerfect(result round.RoundResult, state *match.TeamState, runtimes []FighterRuntime) bool {
	if result.Outcome != round.OutcomeKO && result.Outcome != round.OutcomeTimeout {
		return false
	}
	for slot := int(result.Winner); slot < len(runtimes); slot += 2 {
		c := &runtimes[slot].Context
		if state.IsPresent(slot) && state.Fighters[slot].Side >= 0 && state.Fighters[slot].Health < c.MaxLife() {
			return false
		}
	}
	return true
}

// NewRoundRuntime is a fighter's runtime at a round's start, as Ikemen GO
// starts it (system.go:2580-2595): in state 5900 with animation 0 and no
// control, when its character has that state; else as NewRuntime. Its
// Context.FighterState is the fighter's match state for the round.
func (p FighterProgram) NewRoundRuntime(fighter match.FighterState) (FighterRuntime, error) {
	if !p.hasState(roundStartState) {
		return p.NewRuntime(fighter)
	}
	fighter.StateNo = roundStartState
	rt, err := p.NewRuntime(fighter)
	if err != nil {
		return rt, err
	}
	rt.Context.Ctrl = false
	return rt, nil
}

// StartFight is the fight's start (system.go:3353-3368): a living fighter
// gets control and, unless it asserts nointroreset, goes back to state 0. It
// changes the runtimes and the match state alike.
func StartFight(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime) error {
	for i := range runtimes {
		if err := startFighter(programs[i], &runtimes[i], &state.Fighters[i]); err != nil {
			return err
		}
	}
	return nil
}

// startFighter is StartFight for one fighter, whose match state is fs.
func startFighter(program FighterProgram, rt *FighterRuntime, fs *match.FighterState) error {
	if rt.Context.Health <= 0 {
		return nil
	}
	rt.Context.Ctrl = true
	if rt.Context.StateNo != 0 && !rt.Context.Asserted.Has("nointroreset") {
		if err := program.selfState(rt, 0); err != nil {
			return err
		}
	}
	*fs = rt.Context.FighterState
	return nil
}

// ResetPositions puts every living fighter that does not assert nointroreset
// back at its starting place, facing and rest, as the intros end
// (stepRoundState, system.go:3345-3355; posReset, char.go:7743-7758). It changes
// the runtimes and the match state alike.
func ResetPositions(state *match.MatchState, runtimes *[2]FighterRuntime, starts [2]match.FighterState) {
	for i := range runtimes {
		rt := &runtimes[i]
		if rt.Context.Asserted.Has("nointroreset") {
			continue
		}
		placeAtStart(&rt.Context, starts[i])
		state.Fighters[i] = rt.Context.FighterState
	}
}

// placeAtStart is posReset: the start position and facing, no velocity.
func placeAtStart(ctx *evaluator.Context, start match.FighterState) {
	ctx.Position = start.Position
	ctx.InterPos, ctx.HeldPos = start.Position, start.Position // setPosX(x, true), char.go:7773-7775
	ctx.Facing = start.Facing
	ctx.Velocity = match.Velocity{}
}

// SkipIntros is the skip of the characters' intros (runIntroSkip,
// system.go:2770-2788): the pauses and the darkening end (resetGblEffect,
// system.go:2329-2338), and every fighter loses its helpers, projectiles, explods
// and target, goes back to its starting place and facing, at rest, and to
// state 0 without control. It changes the runtimes and the match state alike.
func SkipIntros(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime, starts [2]match.FighterState) error {
	state.PauseTime, state.SuperTime, state.SuperDarken = 0, 0, false
	for i := range runtimes {
		if err := skipFighterIntro(programs[i], &runtimes[i], &state.Fighters[i], starts[i]); err != nil {
			return err
		}
	}
	return nil
}

// skipFighterIntro is what the skip does to one fighter.
func skipFighterIntro(program FighterProgram, rt *FighterRuntime, fs *match.FighterState, start match.FighterState) error {
	rt.Helpers, rt.Projectiles, rt.Explods = nil, nil, nil
	rt.Context.HasTarget = false
	placeAtStart(&rt.Context, start)
	rt.Context.Ctrl = false
	// The number changes now and the state is entered at the start of the
	// fighter's next tick (stateChange2): the recorded Hiryu is still of state
	// type A, its anim still the intro's, on the tick it is in state 0.
	pendStateChange(program, &rt.Context, 0)
	*fs = rt.Context.FighterState
	return nil
}

// anyButton reports a button pressed by either player (IB_anybutton: not a
// direction).
func anyButton(in [2]input.TickInput) bool {
	return anyButtonOf(in[0]) || anyButtonOf(in[1])
}

func anyButtonOf(in input.TickInput) bool {
	for _, down := range in.Buttons {
		if down {
			return true
		}
	}
	return false
}

// EnterPoses sends the fighters to their round-end poses
// (system.go:3510-3536): a living fighter not in a hit pause enters 180 when
// it won, 170 when it lost, 175 on a draw. It changes the runtimes and the
// match state alike.
func EnterPoses(programs [2]FighterProgram, state *match.MatchState, runtimes *[2]FighterRuntime, result round.RoundResult) error {
	for i := range runtimes {
		if err := poseFighter(programs[i], &runtimes[i], &state.Fighters[i], match.Side(i), result); err != nil {
			return err
		}
	}
	return nil
}

// poseFighter is EnterPoses for one fighter of the given side, whose match
// state is fs.
func poseFighter(program FighterProgram, rt *FighterRuntime, fs *match.FighterState, side match.Side, result round.RoundResult) error {
	if rt.Context.Health <= 0 || rt.HitPause > 0 {
		return nil
	}
	pose := 175
	if result.Outcome == round.OutcomeKO || result.Outcome == round.OutcomeTimeout {
		pose = 170
		if result.Winner == side {
			pose = 180
		}
	}
	if err := program.selfState(rt, pose); err != nil {
		return err
	}
	*fs = rt.Context.FighterState
	return nil
}

// Settled reports a fighter at rest for RoundState 4 (system.go:3446-3460):
// over_ko, which a knocked out fighter is once it has reached state 5150, or in
// control, idle and standing.
func Settled(rt *FighterRuntime) bool {
	c := &rt.Context
	if c.OverKO {
		return true
	}
	return c.Ctrl && c.MoveType == 'I' && c.StateType == 'S'
}

// koState is the state a knocked out fighter ends in (SCF_over_ko).
const koState = 5150

// markOverKO sets and clears the over_ko flag as a fighter's update ends: set
// on reaching state 5150, cleared while the fighter has life and the round has
// not ended (char.go:12803-12809).
func markOverKO(ctx *evaluator.Context) {
	if ctx.Health > 0 && ctx.RoundState < roundEndedState {
		ctx.OverKO = false
	}
	if ctx.StateNo == koState {
		ctx.OverKO = true
	}
}

// IntroAsserted reports a fighter, or one of its helpers, asserting intro
// (GSF_intro, a global flag), which holds the round clock in RoundState 1.
func IntroAsserted(rt *FighterRuntime) bool {
	return globalAsserted(rt, "intro")
}

// IntroSkipForbidden reports a fighter, or one of its helpers, asserting
// roundnotskip, which stops the skip of the intros (system.go:2755).
func IntroSkipForbidden(rt *FighterRuntime) bool {
	return globalAsserted(rt, "roundnotskip")
}

func globalAsserted(rt *FighterRuntime, flag string) bool {
	if rt.Context.Asserted.Has(flag) {
		return true
	}
	for i := range rt.Helpers {
		if rt.Helpers[i].Context.Asserted.Has(flag) {
			return true
		}
	}
	return false
}

// selfState enters state number as a ChangeState with no anim or ctrl does,
// the character's own state; a state it lacks leaves it where it is.
func (p FighterProgram) selfState(rt *FighterRuntime, number int) error {
	def, ok := p.stateHeader(number)
	if !ok {
		return nil
	}
	c := &rt.Context
	leaveCustomState(c)
	c.PrevStateNo, c.StateNo = c.StateNo, number
	_, err := enterState(c, def)
	return err
}
