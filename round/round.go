// Package round implements round/match flow on top of match.MatchState:
// deciding how a round ends (KO, timeout with a health tiebreak, or a
// double KO), resetting fighters to a fresh starting state for the next
// round, and tracking which side has won how many rounds across a
// best-of-N match. This is the last piece tying engine's per-tick
// packages into a usable match loop -- see the root engine package's Tick
// for how CheckOutcome fits into a full simulation tick, and cmd/wasm for
// how the `game` app drives all of it.
//
// Match-level bookkeeping (rounds won per side, best-of-N) is not carried
// on match.MatchState itself -- that item is already closed, and this
// package follows the same wrap-rather-than-reopen precedent
// evaluator.Context and physics's derived "grounded" state already set
// (see .vibe/decisions/002 and physics's own .vibe/decisions/007):
// Progress is its own type here instead.
package round

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
)

// Outcome describes how a round ended, or that it hasn't yet.
type Outcome int

const (
	// OutcomeNone means the round is still in progress -- neither fighter
	// has been KO'd and the round timer has not expired.
	OutcomeNone Outcome = iota
	// OutcomeKO means one fighter's health reached zero this tick.
	OutcomeKO
	// OutcomeDoubleKO means both fighters' health reached zero on the same
	// tick -- a degenerate but real MUGEN/Ikemen scenario, resolved here
	// as a round with no winner rather than a crash or an arbitrarily
	// picked side.
	OutcomeDoubleKO
	// OutcomeTimeout means the round timer expired with the fighters at
	// unequal health -- the fighter with more health remaining wins.
	OutcomeTimeout
	// OutcomeTimeoutDraw means the round timer expired with both fighters
	// at exactly equal health -- neither wins this round.
	OutcomeTimeoutDraw
)

// RoundResult reports how a round ended. Winner is only meaningful for
// OutcomeKO and OutcomeTimeout -- a zero RoundResult (Outcome: OutcomeNone)
// means the round is still in progress.
type RoundResult struct {
	Outcome Outcome    `json:"outcome"`
	Winner  match.Side `json:"winner"`
}

// DefaultMaxDraws is the draws a match allows (Options.Match.MaxDrawGames, v1.0.0, defaultConfig.ini:43).
const DefaultMaxDraws = 1

// NoWinner is the winner of a match that ends in a draw.
const NoWinner match.Side = -1

// IsDraw reports a round that ended without a winner.
func (r RoundResult) IsDraw() bool {
	return r.Outcome == OutcomeDoubleKO || r.Outcome == OutcomeTimeoutDraw
}

// Winners are the sides that count a win for the round, given the draws of the match before it and those the match
// allows (negative: any number): one the match no longer allows is lost, so won, by both sides (effectiveLoss,
// v1.0.0, system.go:3595-3611).
func (r RoundResult) Winners(draws, maxDraws int) [2]bool {
	switch r.Outcome {
	case OutcomeKO, OutcomeTimeout:
		return [2]bool{r.Winner == match.SideP1, r.Winner == match.SideP2}
	case OutcomeDoubleKO, OutcomeTimeoutDraw:
		tooMany := maxDraws >= 0 && draws >= maxDraws
		return [2]bool{tooMany, tooMany}
	}
	return [2]bool{}
}

// CheckOutcome inspects state for a round-ending condition as of this
// tick: a KO when either or both fighters are knocked out, which the engine
// says of one without life at the end of a tick (match.FighterState.KnockedOut),
// or a timeout when RoundTimer has reached zero, broken by comparing remaining
// health. A KO is checked before a timeout. Returns a zero
// RoundResult when neither condition holds -- the round continues.
//
// A MatchState has no life max: the lives are compared as they are, which is Ikemen GO's result only when the two
// fighters have the same; the engine asks CheckTeamOutcome, which has them.
func CheckOutcome(state *match.MatchState) RoundResult {
	p1 := state.Fighter(match.SideP1)
	p2 := state.Fighter(match.SideP2)
	p1Dead := p1.KnockedOut
	p2Dead := p2.KnockedOut

	switch {
	case p1Dead && p2Dead:
		return RoundResult{Outcome: OutcomeDoubleKO}
	case p1Dead:
		return RoundResult{Outcome: OutcomeKO, Winner: match.SideP2}
	case p2Dead:
		return RoundResult{Outcome: OutcomeKO, Winner: match.SideP1}
	}

	if state.RoundTimer <= 0 {
		switch {
		case p1.Health > p2.Health:
			return RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP1}
		case p2.Health > p1.Health:
			return RoundResult{Outcome: OutcomeTimeout, Winner: match.SideP2}
		default:
			return RoundResult{Outcome: OutcomeTimeoutDraw}
		}
	}

	return RoundResult{}
}

// ResetRound builds a fresh MatchState for the next round: both fighters
// restored to their given starting state/position/health -- supplied by
// the caller, since engine holds no character-loadout data of its own --
// with the round number and timer set for the round about to begin. It is
// a thin, documented wrapper over match.NewMatchState, surfacing that
// constructor's own validation (e.g. two starting fighters declaring the
// same Side) as an error rather than a panic.
//
// Power is reset in round 1 only, as Ikemen GO does (system.go:4425-4435):
// round 1 starts both fighters at 0 whatever the starting fighters hold, a
// later round keeps the Power they hold, which the caller sets to the
// fighters' power at the end of the round before.
func ResetRound(nextRound, roundTimer int, p1Start, p2Start match.FighterState) (*match.MatchState, error) {
	state, err := match.NewMatchState(nextRound, roundTimer, p1Start, p2Start)
	if err != nil {
		return nil, fmt.Errorf("round: ResetRound: %w", err)
	}
	if nextRound > 1 {
		state.Fighters[match.SideP1].Power = p1Start.Power
		state.Fighters[match.SideP2].Power = p2Start.Power
	}
	return state, nil
}

// Progress tracks match-level bookkeeping across rounds -- how many
// rounds each side has won, out of a best-of-N match -- that
// match.MatchState itself does not carry (see the package doc comment).
// Its zero value is not usable directly; build one with NewProgress.
type Progress struct {
	// BestOf is the total number of rounds the match is played to decide
	// a winner; always a positive odd number. A match can still end in a
	// draw, by the draws that both sides win.
	BestOf int `json:"bestOf"`
	// Wins is the number of rounds each side has won so far, indexed by
	// match.Side.
	Wins [2]int `json:"wins"`
	// RoundsPlayed is the total number of rounds recorded so far,
	// including drawn rounds that awarded neither side a win.
	RoundsPlayed int `json:"roundsPlayed"`
	// Draws is the number of drawn rounds won by neither side so far.
	Draws int `json:"draws"`
	// MaxDraws is the number of those the match allows, any if negative.
	MaxDraws int `json:"maxDraws"`
}

// NewProgress builds a fresh Progress for a match played to bestOf rounds.
// It returns a descriptive error, rather than a Progress that could never
// be won outright, if bestOf is not a positive odd number.
func NewProgress(bestOf int) (Progress, error) {
	if bestOf < 1 || bestOf%2 == 0 {
		return Progress{}, fmt.Errorf("round: NewProgress requires a positive odd bestOf, got %d", bestOf)
	}
	return Progress{BestOf: bestOf, MaxDraws: DefaultMaxDraws}, nil
}

// RoundsToWin is the number of round wins either side needs to win the
// match outright.
func (p Progress) RoundsToWin() int {
	return p.BestOf/2 + 1
}

// RecordRoundResult returns p advanced by one more played round: result's
// winner (if any) gains one round win, and RoundsPlayed always advances by
// one. A drawn round (OutcomeDoubleKO or OutcomeTimeoutDraw) awards no
// round win until MaxDraws of them were played, then one to each side
// (RoundResult.Winners) -- p itself is never mutated.
func (p Progress) RecordRoundResult(result RoundResult) Progress {
	out := p
	out.RoundsPlayed++
	winners := result.Winners(p.Draws, p.MaxDraws)
	for side, won := range winners {
		if won {
			out.Wins[side]++
		}
	}
	if result.IsDraw() && winners == [2]bool{} {
		out.Draws++
	}
	return out
}

// MatchOutcome reports whether the match is decided yet: decided is true
// once either side has reached RoundsToWin round wins, and winner is only
// meaningful when decided is true: NoWinner when both sides have (winnerTeam,
// v1.0.0, system.go:1927-1940).
func (p Progress) MatchOutcome() (decided bool, winner match.Side) {
	toWin := p.RoundsToWin()
	if p.Wins[match.SideP1] >= toWin && p.Wins[match.SideP2] >= toWin {
		return true, NoWinner
	}
	if p.Wins[match.SideP1] >= toWin {
		return true, match.SideP1
	}
	if p.Wins[match.SideP2] >= toWin {
		return true, match.SideP2
	}
	return false, 0
}
