// Package match defines the pure-data model for the live state of a match
// while two characters fight: per-fighter state (position, facing,
// velocity, and which state the fighter is currently in) and match-level
// state (round number, round timer, and which side each fighter occupies).
//
// This is the foundation every later engine package (trigger evaluator,
// state-machine execution, physics, hit detection, damage/combo, round
// flow) reads from and writes to every simulation tick. It carries no
// evaluation, execution, or simulation logic — matching character's
// established pattern of keeping pure-data types separate from the logic
// that operates on them.
package match

import "fmt"

// Side identifies which of the two fighters in a match a FighterState
// belongs to. Its zero value is SideP1, so a zero-value FighterState reads
// as "player 1's fighter" rather than an invalid/unset side.
type Side int

const (
	// SideP1 is the first fighter slot.
	SideP1 Side = iota
	// SideP2 is the second fighter slot.
	SideP2
)

// MaxPlayers is the number of player slots a match can hold: Ikemen GO's
// MaxSimul*2 (src/system.go:31-33). Slot i is player number i+1; its side is
// SideOfSlot(i).
const MaxPlayers = 8

// SideOfSlot is the side of player slot i: even slots are P1's team, odd ones
// P2's (Ikemen GO's teamside, player number i+1 with i&1).
func SideOfSlot(i int) Side { return Side(i & 1) }

// numSides is the number of fighters a MatchState always holds. A fighting
// match is inherently two-sided; this is not expected to change.
const numSides = 2

// Facing is the horizontal direction a fighter faces. Its zero value is
// FacingRight, matching MUGEN/Ikemen's convention that player 1 starts
// facing right.
type Facing int

const (
	// FacingRight is facing toward the positive X direction.
	FacingRight Facing = iota
	// FacingLeft is facing toward the negative X direction.
	FacingLeft
)

// Opposite is the other facing.
func (f Facing) Opposite() Facing { return 1 - f }

// Position is a fighter's 2D location in stage coordinates. Its zero value
// (the origin) is a valid, usable position.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Velocity is a fighter's per-axis rate of movement, in stage units per
// simulation tick. Its zero value (no movement) is valid and usable.
type Velocity struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// FighterState is the live, per-tick state of one fighter during a match.
//
// Its zero value is valid and usable: it reads as SideP1, standing at the
// origin, facing right, motionless, in state 0, with 0 health — later
// engine packages are expected to populate it from real character/round
// data rather than rely on the zero value for gameplay-correct defaults.
type FighterState struct {
	// Side is which of the two match slots this fighter occupies.
	Side Side `json:"side"`
	// Position is the fighter's current location in stage coordinates.
	Position Position `json:"position"`
	// Facing is the direction the fighter currently faces.
	Facing Facing `json:"facing"`
	// Velocity is the fighter's current per-axis movement rate, applied to
	// Position by later physics (engine's physics/movement item).
	Velocity Velocity `json:"velocity"`
	// StateNo identifies the fighter's current state, matching a loaded
	// character's cns.StateDef.Number — later engine packages (evaluator,
	// state machine) resolve this reference against that character's
	// loaded StateDefs; this package never resolves it itself.
	StateNo int `json:"stateNo"`
	// Health is the fighter's remaining health points.
	Health int `json:"health"`
	// KnockedOut is Ikemen GO's KO flag (SCF_ko), what the trigger Alive reads and what decides a round: the
	// engine sets it at the end of a tick on a fighter without life that no pause nor hit pause holds, and that
	// NoKO does not spare (actionFinish, v1.0.0, char.go:5225, 12218-12244). A life put back leaves it: a host
	// that heals a fighter by hand calls engine.FighterProgram.Revive.
	KnockedOut bool `json:"knockedOut,omitempty"`
	// Power is the fighter's power/meter (super gauge) value. Unlike
	// Health, a caller-supplied Power is never trusted as-is: NewMatchState
	// always resets it to 0 regardless of what value is passed in; a round
	// after the first keeps the power of the round before, which
	// round.ResetRound sets on top (Ikemen GO resets it in round 1 only).
	Power int `json:"power"`
}

// MatchState is the live state of a match between two fighters: the round
// number, the round timer, and both fighters' FighterState.
//
// Its zero value is valid and usable: Round and RoundTimer read as 0, and
// both fighter slots read as their own zero-value FighterState — reading
// either never panics, even before NewMatchState populates it.
type MatchState struct {
	// Round is the current round number (1-indexed in normal play; 0 in
	// the zero value, before a round has started).
	Round int `json:"round"`
	// RoundTimer is the round's remaining time, in simulation ticks.
	RoundTimer int `json:"roundTimer"`
	// Fighters holds both fighters' state, indexed by Side (Fighters[SideP1],
	// Fighters[SideP2]) — use Fighter for side-keyed access instead of
	// indexing directly.
	Fighters [numSides]FighterState `json:"fighters"`
	// RandSeed is the state of the match's random generator, shared by both
	// fighters and read by the Random trigger (Ikemen GO draws from one
	// global seed). Two matches started from the same seed and fed the same
	// inputs play out identically. Zero is a valid seed.
	RandSeed int32 `json:"randSeed"`
	// PauseTime and SuperTime are the ticks left of a Pause and a SuperPause
	// (Ikemen GO sys.pausetime, sys.supertime): every fighter without move
	// time stands frozen; SuperDarken darkens the screen during a SuperPause.
	PauseTime   int  `json:"pauseTime"`
	SuperTime   int  `json:"superTime"`
	SuperDarken bool `json:"superDarken"`
	// SuperBrightness is how bright the SuperPause that darkens leaves the screen, 0 to 1.
	SuperBrightness float64 `json:"superBrightness"`
	// HelpersMade counts the helpers made, whoever made them: the order of their
	// creation, which gives their player id in Ikemen GO (char.go:7187, 14057) and orders
	// the chars of one priority in a tick. It goes on from a round to the next, but when a
	// member joins a Turns side (initPlayerID, v1.0.0, script.go:3089, system.go:2162-2213).
	HelpersMade int `json:"helpersMade"`
	// Score is, per side, the points of the round (sys.scorePoints, v1.0.0, system.go:120), and ScoreBefore
	// those of the rounds before and of what came before the match, which a host may set (sys.scoreStart, sys.scoreRounds).
	Score       [numSides]float32 `json:"score"`
	ScoreBefore [numSides]float32 `json:"scoreBefore"`
	// BGPalFX is the last BGPalFX, for PalFXVar(bg.time).
	BGPalFX BGPalFX `json:"bgPalFX"`
	// SpecialFlags are the AssertSpecial flags of the whole match asserted so far this tick (sys.specialFlag, v1.0.0,
	// system.go:2857-2864), an evaluator.AssertFlags.
	SpecialFlags [2]uint64 `json:"specialFlags"`
	// PauseEndCmdBufTime and SuperEndCmdBufTime are the last ticks of a Pause
	// and a SuperPause in which the commands of the fighters it holds are
	// buffered through it (the endcmdbuftime of the controller, Ikemen GO
	// sys.pauseendcmdbuftime and sys.superendcmdbuftime).
	PauseEndCmdBufTime int `json:"pauseEndCmdBufTime"`
	SuperEndCmdBufTime int `json:"superEndCmdBufTime"`
}

// NewMatchState builds a MatchState for the given round and round timer
// from exactly two fighters, one per Side, placing each into its matching
// slot in the returned MatchState's Fighters regardless of argument order.
//
// It returns a descriptive error, rather than a malformed or
// panic-inducing MatchState, if fighters does not contain exactly two
// elements or if both elements declare the same Side.
//
// Every returned fighter's Power is forced to 0, regardless of what value
// the given FighterState carried: a match starts with an empty power/meter,
// and so does round 1 (round.ResetRound calls this constructor, then gives a
// later round the power it was supplied, as Ikemen GO keeps it after round 1).
// Health is not treated this way: it is passed through unchanged, since a
// fresh round's starting health is the caller's decision, not this package's.
// See .vibe/decisions/015, superseded for later rounds by the round-9 decision.
func NewMatchState(round, roundTimer int, fighters ...FighterState) (*MatchState, error) {
	if len(fighters) != numSides {
		return nil, fmt.Errorf("match: NewMatchState requires exactly %d fighters, got %d", numSides, len(fighters))
	}

	var ms MatchState
	ms.Round = round
	ms.RoundTimer = roundTimer

	var seen [numSides]bool
	for _, f := range fighters {
		if f.Side < SideP1 || f.Side > SideP2 {
			return nil, fmt.Errorf("match: NewMatchState received a fighter with invalid Side %v", f.Side)
		}
		if seen[f.Side] {
			return nil, fmt.Errorf("match: NewMatchState received two fighters for the same Side %v", f.Side)
		}
		seen[f.Side] = true
		f.Power = 0
		ms.Fighters[f.Side] = f
	}

	return &ms, nil
}

// Fighter returns the FighterState for the given Side. On a MatchState
// that was never populated by NewMatchState for that side (including a
// zero-value MatchState), it returns that slot's zero-value FighterState
// rather than panicking.
func (m *MatchState) Fighter(side Side) FighterState {
	return m.Fighters[side]
}
