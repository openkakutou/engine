package match

import (
	"fmt"
	"math"
)

// TeamMode is how a side's members fight, Ikemen GO's TeamMode
// (src/system.go:208-216).
type TeamMode int

const (
	// TeamSingle is one fighter.
	TeamSingle TeamMode = iota
	// TeamSimul is several fighters on the field together, each stepping
	// every tick.
	TeamSimul
	// TeamTurns is members fighting one after the other.
	TeamTurns
	// TeamTag is several members of which one fights and the others wait.
	TeamTag
)

// MaxTeamSize is the most members a Single, Simul or Tag side has: Ikemen
// GO's MaxSimul (src/system.go:31-33).
const MaxTeamSize = 4

// Team is how one side fights: its mode and its number of members.
type Team struct {
	Mode TeamMode `json:"mode"`
	// Size is the members of the side: one in Single, 1 to MaxTeamSize in
	// Simul and Tag, any number from one in Turns (src/script.go:6891-6906).
	Size int `json:"size"`
}

// onField is the members of the team standing on the field at the start:
// every member but in Turns, where only the first fights.
func (t Team) onField() int {
	if t.Mode == TeamTurns {
		return 1
	}
	return t.Size
}

// alone reports a side of one fighter: Single, or a Simul or Tag team of one,
// which Ikemen GO turns into Single (setTeamMode, script.go:6894-6906).
func (t Team) alone() bool {
	return t.Mode == TeamSingle || (t.Mode != TeamTurns && t.Size == 1)
}

// Effective is the mode the side fights in as the TeamMode trigger reads it:
// Single for a Simul or Tag side of one fighter (setTeamMode,
// script.go:6894-6906), else its own.
func (t Team) Effective() TeamMode {
	if t.alone() {
		return TeamSingle
	}
	return t.Mode
}

func (t Team) validate() error {
	switch t.Mode {
	case TeamSingle:
		if t.Size != 1 {
			return fmt.Errorf("single team has size %d, want 1", t.Size)
		}
	case TeamSimul, TeamTag:
		if t.Size < 1 || t.Size > MaxTeamSize {
			return fmt.Errorf("team of mode %d has size %d, want 1 to %d", t.Mode, t.Size, MaxTeamSize)
		}
	case TeamTurns:
		if t.Size < 1 {
			return fmt.Errorf("turns team has size %d, want at least 1", t.Size)
		}
	default:
		return fmt.Errorf("unknown team mode %d", t.Mode)
	}
	return nil
}

// TeamOptions are the match-wide team options of Ikemen GO's config
// (Options.Team, defaultConfig.ini:64-68).
type TeamOptions struct {
	// LifeShare gives every member of a Simul or Tag side the average life
	// max of its team, and a Turns member its life max divided by the number
	// of members (system.go:4361-4386).
	LifeShare bool `json:"lifeShare"`
	// PowerShare gives a side one power, TeamPower, which every member of the
	// side adds to and reads (powerOwner, char.go:5486-5495).
	PowerShare bool `json:"powerShare"`
	// SingleVsTeamLife is the percentage of its life max a Single side gets
	// when it faces a team (system.go:4352-4358).
	SingleVsTeamLife int `json:"singleVsTeamLife"`
	// TurnsRecoveryBase and TurnsRecoveryBonus are the life, as percentages
	// of its life max, a Turns member that won a round recovers: the base, and
	// a bonus scaled by the share of the round's time left (Options.Turns.
	// Recovery.Base and .Bonus, read by data/system.zss:55-56, v1.0.0).
	TurnsRecoveryBase  float64 `json:"turnsRecoveryBase"`
	TurnsRecoveryBonus float64 `json:"turnsRecoveryBonus"`
}

// DefaultTeamOptions are Ikemen GO's defaults: no life share, power share on,
// a Single side's life unchanged against a team (defaultConfig.ini:64-68), a
// Turns recovery of 0 and 27.5 (defaultConfig.ini:93-95).
func DefaultTeamOptions() TeamOptions {
	return TeamOptions{PowerShare: true, SingleVsTeamLife: 100, TurnsRecoveryBonus: 27.5}
}

// TeamState is the live state of a match with several fighters per side: the
// MatchState of a one-on-one match, generalised to the fixed slot table
// (decision 037). Slot i is player number i+1; its side is SideOfSlot(i) and
// its member number i>>1.
type TeamState struct {
	Round      int `json:"round"`
	RoundTimer int `json:"roundTimer"`
	// Teams is how each side fights, indexed by Side.
	Teams [numSides]Team `json:"teams"`
	// Fighters holds the fighter of each slot; a slot not in Present is a
	// zero value to ignore.
	Fighters [MaxPlayers]FighterState `json:"fighters"`
	// Present has bit i set when slot i holds a fighter.
	Present uint8 `json:"present"`
	// Standby has bit i set when the fighter of slot i waits out of the
	// fight (Ikemen GO's SCF_standby, char.go:29): it still steps, but is
	// nobody's enemy or P2, cannot hit, be hit or be pushed, and reads no
	// ctrl. Only Tag's TagIn and TagOut change it.
	Standby uint8 `json:"standby"`
	// Joined is, for each slot, the place of its fighter among those that joined a Turns side since the match
	// began, from 1; 0 for one that was there from the start: Ikemen GO gives them their ids in that order.
	Joined [MaxPlayers]uint8 `json:"joined,omitzero"`
	// Leader is, per side, the member (slot>>1) leading it, Ikemen GO's
	// sys.teamLeader (system.go:119): the first member until a Tag leader
	// change moves it (changeTagLeader, char.go:6517-6582), and never reset
	// between the rounds of a match (script.go:3149).
	Leader [numSides]int `json:"leader"`
	// MemberNo is each present slot's place in its team, 0 for the first
	// (Ikemen GO's Char.memberNo): the slot's member number until a Tag
	// order change (changeTagOrder, changeTagLeader, char.go:6489-6582).
	// NewTeamState fills it; a hand-built TeamState must.
	MemberNo [MaxPlayers]int `json:"memberNo"`
	// TeamPower is, per side, the power the side's members share under
	// Options.PowerShare: Ikemen GO keeps it on sys.chars[teamside][0]
	// (powerOwner, char.go:5486-5495). Fighters[i].Power mirrors it for the
	// members of the side after every tick; without PowerShare, and for a
	// neutral fighter, Fighters[i].Power alone is the fighter's power.
	TeamPower [numSides]int `json:"teamPower"`
	// Options are the team options; NewTeamState sets Ikemen GO's defaults.
	Options TeamOptions `json:"options"`
	// LifeMax is each present slot's life max as the round starts, which StartLife sets. The one it has now is its
	// fighter's Context.LifeMax, which a ModifyPlayer changes: the engine takes it from here once, and the round-end
	// comparison is given the present ones.
	LifeMax [MaxPlayers]int `json:"lifeMax"`
	// LoseOnKO has bit i set when the knockout of slot i alone ends the round
	// for its side: Ikemen GO's Simul.LoseOnKO for a human-controlled member
	// (aiLevel 0) or Tag.LoseOnKO (system.go:3586-3591). The caller sets it.
	LoseOnKO uint8 `json:"loseOnKO"`
	// RandSeed, PauseTime, SuperTime and SuperDarken are the match-wide
	// values MatchState carries.
	RandSeed    int32 `json:"randSeed"`
	PauseTime   int   `json:"pauseTime"`
	SuperTime   int   `json:"superTime"`
	SuperDarken bool  `json:"superDarken"`
	// SuperBrightness is MatchState's.
	SuperBrightness float64 `json:"superBrightness"`
	// HelpersMade is MatchState's.
	HelpersMade int `json:"helpersMade"`
	// Score and ScoreBefore are MatchState's.
	Score       [numSides]float32 `json:"score"`
	ScoreBefore [numSides]float32 `json:"scoreBefore"`
	// BGPalFX is MatchState's.
	BGPalFX BGPalFX `json:"bgPalFX"`
	// SpecialFlags is MatchState's.
	SpecialFlags [2]uint64 `json:"specialFlags"`
	// PauseEndCmdBufTime and SuperEndCmdBufTime are MatchState's.
	PauseEndCmdBufTime int `json:"pauseEndCmdBufTime"`
	SuperEndCmdBufTime int `json:"superEndCmdBufTime"`
}

// IsPresent reports that slot i holds a fighter.
func (t *TeamState) IsPresent(slot int) bool { return t.Present&(1<<slot) != 0 }

// IsStandby reports that the fighter of slot i waits out of the fight.
func (t *TeamState) IsStandby(slot int) bool { return t.Standby&(1<<slot) != 0 }

// SetStandby puts the fighter of slot i on standby or back in the fight.
func (t *TeamState) SetStandby(slot int, on bool) {
	if on {
		t.Standby |= 1 << slot
		return
	}
	t.Standby &^= 1 << slot
}

// NewTeamState builds the TeamState of a match from the sides' teams and the
// fighters on the field, listed member by member: each fighter's Side says
// which team it belongs to, and the k-th fighter of a side takes that side's
// member k, so slot 2k+side. Every fighter's Power is forced to 0 as
// NewMatchState does (decision 015). The options are the defaults and each
// slot's life max its starting health, at least 1.
//
// It returns an error, never a malformed state, if a team's mode or size is
// invalid or a side does not get the fighters its team puts on the field.
func NewTeamState(round, roundTimer int, teams [numSides]Team, fighters ...FighterState) (*TeamState, error) {
	for side, team := range teams {
		if err := team.validate(); err != nil {
			return nil, fmt.Errorf("match: NewTeamState: side %v: %w", Side(side), err)
		}
	}
	ts := TeamState{Round: round, RoundTimer: roundTimer, Teams: teams, Options: DefaultTeamOptions()}
	var placed [numSides]int
	for _, f := range fighters {
		if f.Side < SideP1 || f.Side > SideP2 {
			return nil, fmt.Errorf("match: NewTeamState: fighter with invalid side %v", f.Side)
		}
		member := placed[f.Side]
		if member >= teams[f.Side].onField() {
			return nil, fmt.Errorf("match: NewTeamState: side %v has more than the %d fighters its team puts on the field", f.Side, teams[f.Side].onField())
		}
		placed[f.Side]++
		slot := member*numSides + int(f.Side)
		f.Power = 0
		ts.Fighters[slot] = f
		ts.MemberNo[slot] = member
		ts.LifeMax[slot] = max(f.Health, 1)
		ts.Present |= 1 << slot
	}
	for side, team := range teams {
		if placed[side] != team.onField() {
			return nil, fmt.Errorf("match: NewTeamState: side %v has %d fighters, its team puts %d on the field", Side(side), placed[side], team.onField())
		}
	}
	return &ts, nil
}

// StartLife sets every present slot's life max from base, the life of its
// character, as Ikemen GO does at a round's start (system.go:4342-4398), and
// fills its health: a Single side facing a team gets SingleVsTeamLife percent;
// with LifeShare a Simul or Tag member gets the average of its team's base
// lives and a Turns member its base life divided by the team size. The result
// is rounded down, at least 1.
func (t *TeamState) StartLife(base [MaxPlayers]int) {
	for slot := 0; slot < MaxPlayers; slot++ {
		if !t.IsPresent(slot) {
			continue
		}
		life := t.lifeMaxOf(slot, base)
		t.LifeMax[slot] = max(1, int(math.Floor(float64(life))))
		t.Fighters[slot].Health = t.LifeMax[slot]
	}
}

func (t *TeamState) lifeMaxOf(slot int, base [MaxPlayers]int) float32 {
	side := SideOfSlot(slot)
	own, other := t.Teams[side], t.Teams[side^1]
	life := float32(base[slot])
	switch {
	case own.alone():
		if !other.alone() {
			life *= float32(t.Options.SingleVsTeamLife) / 100
		}
	case own.Mode == TeamTurns:
		if t.Options.LifeShare {
			life /= float32(own.Size)
		}
	default:
		if t.Options.LifeShare {
			life = t.averageBaseLife(side, base)
		}
	}
	return life
}

func (t *TeamState) averageBaseLife(side Side, base [MaxPlayers]int) float32 {
	var total float32
	members := 0
	for slot := int(side); slot < MaxPlayers; slot += numSides {
		if t.IsPresent(slot) {
			total += float32(base[slot])
			members++
		}
	}
	return total / float32(members)
}
