package match

import "fmt"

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
	// RandSeed, PauseTime, SuperTime and SuperDarken are the match-wide
	// values MatchState carries.
	RandSeed    int32 `json:"randSeed"`
	PauseTime   int   `json:"pauseTime"`
	SuperTime   int   `json:"superTime"`
	SuperDarken bool  `json:"superDarken"`
}

// IsPresent reports that slot i holds a fighter.
func (t *TeamState) IsPresent(slot int) bool { return t.Present&(1<<slot) != 0 }

// NewTeamState builds the TeamState of a match from the sides' teams and the
// fighters on the field, listed member by member: each fighter's Side says
// which team it belongs to, and the k-th fighter of a side takes that side's
// member k, so slot 2k+side. Every fighter's Power is forced to 0 as
// NewMatchState does (decision 015).
//
// It returns an error, never a malformed state, if a team's mode or size is
// invalid or a side does not get the fighters its team puts on the field.
func NewTeamState(round, roundTimer int, teams [numSides]Team, fighters ...FighterState) (*TeamState, error) {
	for side, team := range teams {
		if err := team.validate(); err != nil {
			return nil, fmt.Errorf("match: NewTeamState: side %v: %w", Side(side), err)
		}
	}
	ts := TeamState{Round: round, RoundTimer: roundTimer, Teams: teams}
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
		ts.Present |= 1 << slot
	}
	for side, team := range teams {
		if placed[side] != team.onField() {
			return nil, fmt.Errorf("match: NewTeamState: side %v has %d fighters, its team puts %d on the field", Side(side), placed[side], team.onField())
		}
	}
	return &ts, nil
}
