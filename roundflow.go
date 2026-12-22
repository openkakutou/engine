package engine

import (
	"github.com/openkakutou/engine/v2/evaluator"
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
		ctx.RoundState, ctx.RoundEnd, ctx.RoundTimerMax = 2, evaluator.RoundEnd{}, 0
		return
	}
	ctx.RoundState, ctx.RoundTimerMax = p.State, p.TimerMax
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
// knocked out, or in control, idle and standing.
func Settled(rt *FighterRuntime) bool {
	c := &rt.Context
	if c.Health <= 0 {
		return true
	}
	return c.Ctrl && c.MoveType == 'I' && c.StateType == 'S'
}

// IntroAsserted reports a fighter, or one of its helpers, asserting intro
// (GSF_intro, a global flag), which holds the round clock in RoundState 1.
func IntroAsserted(rt *FighterRuntime) bool {
	if rt.Context.Asserted.Has("intro") {
		return true
	}
	for i := range rt.Helpers {
		if rt.Helpers[i].Context.Asserted.Has("intro") {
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
