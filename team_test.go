package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// teamSlot is what a test puts in one slot of a team match.
type teamSlot struct {
	prog    FighterProgram
	fighter match.FighterState
}

// newTeamMatch builds a team match from the filled slots (the others stay
// absent), listing the fighters member by member for match.NewTeamState.
func newTeamMatch(t *testing.T, teams [2]match.Team, slots map[int]teamSlot) *TeamMatch {
	t.Helper()
	var fighters []match.FighterState
	for slot := 0; slot < match.MaxPlayers; slot++ {
		s, ok := slots[slot]
		if !ok {
			continue
		}
		s.fighter.Side = match.SideOfSlot(slot)
		slots[slot] = s
		fighters = append(fighters, s.fighter)
	}
	state, err := match.NewTeamState(1, 0, teams, fighters...)
	if err != nil {
		t.Fatalf("NewTeamState: %v", err)
	}
	m := &TeamMatch{State: *state}
	for slot, s := range slots {
		rt, err := s.prog.NewRuntime(s.fighter)
		if err != nil {
			t.Fatalf("NewRuntime(slot %d): %v", slot, err)
		}
		m.Programs[slot], m.Runtimes[slot] = s.prog, rt
	}
	return m
}

var simul2v2 = [2]match.Team{{Mode: match.TeamSimul, Size: 2}, {Mode: match.TeamSimul, Size: 2}}

func at(x float64, facing match.Facing) match.FighterState {
	return match.FighterState{Position: match.Position{X: x}, Facing: facing, Health: 1000}
}

// bodyProgram is an idle fighter with a hurt box wide enough to push others
// (Ikemen GO pushes only when the Clsn2 boxes overlap, char.go:14641-14645).
func bodyProgram() FighterProgram {
	return FighterProgram{States: idleStates(), Animations: []air.Animation{{Number: 0, Frames: []air.Frame{pushBody}}}}
}

func tickTeams(t *testing.T, m *TeamMatch, tick int, in *[match.MaxPlayers]input.TickInput) TeamTickResult {
	t.Helper()
	res, err := TickTeams(m, in, TickConfig{Bounds: testBounds(), Tick: tick, ComboWindow: 60})
	if err != nil {
		t.Fatalf("TickTeams tick %d: %v", tick, err)
	}
	return res
}

// p2Slot: Ikemen GO's "p2" is the nearest enemy by distance along the
// facing, an enemy behind counting 30 farther (char.go:15015-15080, 3997).
func TestP2Slot_NearestEnemy_WinsOverAFartherOne(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(50, match.FacingLeft)},
	})
	if got := p2Slot(&m.State, &m.Runtimes, 0); got != 3 {
		t.Errorf("P2 of slot 0 = slot %d, want 3 (50 away, slot 1 is 100 away)", got)
	}
}

func TestP2Slot_EnemyBehind_CountsThirtyFartherThanItsDistance(t *testing.T) {
	tests := []struct {
		name   string
		behind float64
		want   int
	}{
		// 80 behind reads 110, past the 100 in front: the front one wins
		// (without the penalty the one behind, 80, would).
		{"behind within the penalty of the front one", -80, 1},
		// 60 behind reads 90, nearer than the 100 in front.
		{"behind past the penalty", -60, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {bodyProgram(), at(0, match.FacingRight)},
				1: {bodyProgram(), at(100, match.FacingLeft)},
				2: {bodyProgram(), at(-300, match.FacingRight)},
				3: {bodyProgram(), at(tt.behind, match.FacingLeft)},
			})
			if got := p2Slot(&m.State, &m.Runtimes, 0); got != tt.want {
				t.Errorf("P2 of slot 0 = slot %d, want %d", got, tt.want)
			}
		})
	}
}

// An enemy behind counts 30 of the common units farther (nightly 4aa65050, char.go:4319), so 60 for a character of 640
// by 480; 30 with v1.0.0's bugs (char.go:14301). The place of the enemy behind is in the common units.
func TestP2Slot_EnemyBehindACharacterOf640By480_CountsSixtyFarther(t *testing.T) {
	for _, tt := range []struct {
		name   string
		behind float64
		bugs   bool
		want   int
	}{
		{"71 behind: 142 + 60 against 200", -71, false, 1},
		{"69 behind: 138 + 60", -69, false, 3},
		{"71 behind, v1.0.0's bugs: 142 + 30", -71, true, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := newTeamMatch(t, simul2v2, map[int]teamSlot{
				0: {bodyProgram(), at(0, match.FacingRight)},
				1: {bodyProgram(), at(100, match.FacingLeft)},
				2: {bodyProgram(), at(-300, match.FacingRight)},
				3: {bodyProgram(), at(tt.behind, match.FacingLeft)},
			})
			m.Runtimes[0].Context.LocalScl = 0.5
			m.Runtimes[0].Context.Ikemen100Bugs = tt.bugs
			if got := p2Slot(&m.State, &m.Runtimes, 0); got != tt.want {
				t.Errorf("P2 of slot 0 = slot %d, want %d", got, tt.want)
			}
		})
	}
}

func TestP2Slot_NearestEnemyKnockedOut_IsSkipped(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
		2: {bodyProgram(), at(-300, match.FacingRight)},
		3: {bodyProgram(), at(50, match.FacingLeft)},
	})
	// SCF_over_ko: the KO'd fighter has reached state 5150 (char.go:12807).
	m.Runtimes[3].Context.OverKO = true
	if got := p2Slot(&m.State, &m.Runtimes, 0); got != 1 {
		t.Errorf("P2 of slot 0 = slot %d, want 1 (slot 3 is over KO'd)", got)
	}
}

func TestP2Slot_OnlyEnemyKnockedOut_StaysTheP2(t *testing.T) {
	m := newTeamMatch(t, [2]match.Team{{Mode: match.TeamSingle, Size: 1}, {Mode: match.TeamSingle, Size: 1}}, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
	})
	m.Runtimes[1].Context.StateNo = 5150
	if got := p2Slot(&m.State, &m.Runtimes, 0); got != 1 {
		t.Errorf("P2 of slot 0 = slot %d, want 1: a one-on-one fighter keeps its opponent after the KO", got)
	}
}

// Teammates are skipped by the push unless one asks for it (char.go:3921,
// 14570-14574): same-side fighters standing inside each other stay put.
func TestTickTeams_TeammatesInsideEachOther_AreNotPushed(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(400, match.FacingLeft)},
		2: {bodyProgram(), at(10, match.FacingRight)},
		3: {bodyProgram(), at(450, match.FacingLeft)},
	})
	res := tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	if x := res.State.Fighters[0].Position.X; x != 0 {
		t.Errorf("slot 0 X = %v, want 0", x)
	}
	if x := res.State.Fighters[2].Position.X; x != 10 {
		t.Errorf("slot 2 X = %v, want 10", x)
	}
}

// Enemies push each other: the overlap of 12 splits in two 6, as in the
// one-on-one push (TestPushFighters_OverlappingStandingFighters_SplitTheOverlap),
// and the far partners are not touched.
func TestTickTeams_OverlappingEnemies_ArePushedApart(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(20, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {bodyProgram(), at(450, match.FacingLeft)},
	})
	res := tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	if x := res.State.Fighters[0].Position.X; x != -6 {
		t.Errorf("slot 0 X = %v, want -6", x)
	}
	if x := res.State.Fighters[1].Position.X; x != 26 {
		t.Errorf("slot 1 X = %v, want 26", x)
	}
}

// wideHitProgram is hitProgram with a hit box reaching 60 units each way.
func wideHitProgram(extra ...cns.Controller) FighterProgram {
	prog := hitProgram(extra...)
	prog.Animations = []air.Animation{{Number: 0, Frames: []air.Frame{{Time: 100, Clsn1: []air.ClsnBox{{Left: -60, Top: -50, Right: 60, Bottom: 0}}}}}}
	return prog
}

// A HitDef lands on every enemy it touches and on no teammate: no friendly
// fire by default (affectteam 1, char.go:1114-1116). The teammate stands in
// reach, behind the attacker; the enemies are ahead, 10 apart.
func TestTickTeams_HitDef_HitsEveryTouchingEnemyAndNoTeammate(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {wideHitProgram(), at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {hurtProgram(), at(-50, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
	tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	// The damage of the tick-1 hit is taken on tick 2 (char.go:12612-12617).
	res := tickTeams(t, m, 2, &[match.MaxPlayers]input.TickInput{})
	want := map[int]int{0: 1000, 1: 970, 2: 1000, 3: 970}
	for slot, health := range want {
		if got := res.State.Fighters[slot].Health; got != health {
			t.Errorf("slot %d health = %d, want %d", slot, got, health)
		}
	}
}

// A hit enemy becomes the attacker's target even when another enemy is its
// P2: Target* controllers act on it (char.go:10387-10404).
func TestTickTeams_TargetControllers_ActOnTheEnemyHitNotTheP2(t *testing.T) {
	attacker := wideHitProgram(ctrl("TargetLifeAdd", "value", "-5"))
	// Slot 1 is the nearer enemy (P2) but has no hurt box: only slot 3 is hit.
	noBody := FighterProgram{States: idleStates()}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {noBody, at(10, match.FacingLeft)},
		2: {bodyProgram(), at(-400, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
	tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	// Tick 1: slot 3 is hit and becomes the target. Tick 2: the controller's
	// -5 reaches it, and the 30 of the tick-1 hit are taken (char.go:12612-12617).
	res := tickTeams(t, m, 2, &[match.MaxPlayers]input.TickInput{})
	if got := res.State.Fighters[3].Health; got != 965 {
		t.Errorf("slot 3 health = %d, want 965 (-5 and the 30 of the first hit)", got)
	}
	if got := res.State.Fighters[1].Health; got != 1000 {
		t.Errorf("slot 1 health = %d, want 1000: the P2 is not the target", got)
	}
}

// Every fighter reads every player by slot, the Context of each, nil for an empty slot (Context.Players); a tick
// hands none of these links back.
func TestTickTeams_EveryFighterReadsAllPlayersBySlot(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	for viewer := range 4 {
		if m.Runtimes[viewer].Context.Players != nil {
			t.Errorf("slot %d holds its players once the tick is over", viewer)
		}
	}
	linkFighters(&m.Runtimes, []int{0, 1, 2, 3})
	for viewer := range 4 {
		players := m.Runtimes[viewer].Context.Players
		if len(players) != match.MaxPlayers {
			t.Fatalf("slot %d sees %d players, want %d", viewer, len(players), match.MaxPlayers)
		}
		for slot := range match.MaxPlayers {
			want := &m.Runtimes[slot].Context
			if slot >= 4 {
				want = nil
			}
			if players[slot] != want {
				t.Errorf("slot %d sees player %d as %p, want %p", viewer, slot, players[slot], want)
			}
		}
	}
	unlinkFighters(&m.Runtimes)
}

func TestTickTeams_SideWithoutFighter_ReturnsError(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(0, match.FacingRight)},
		1: {bodyProgram(), at(100, match.FacingLeft)},
		2: {bodyProgram(), at(-100, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	m.State.Present = 0b0101
	if _, err := TickTeams(m, &[match.MaxPlayers]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 1}); err == nil {
		t.Fatal("TickTeams with one side empty returned no error")
	}
}

func TestTickTeams_IdleTwoVersusTwo_AllocatesOnlyTheInputStepsOfItsFighters(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	in := &[match.MaxPlayers]input.TickInput{}
	bounds := testBounds() // a host keeps its own from one tick to the next
	tick := 1
	allocs := testing.AllocsPerRun(100, func() {
		if _, err := TickTeams(m, in, TickConfig{Bounds: bounds, Tick: tick, ComboWindow: 60}); err != nil {
			t.Fatal(err)
		}
		tick++
	})
	t.Logf("idle 2v2 TickTeams: %v allocations per tick", allocs)
	if allocs > 4 {
		t.Errorf("idle 2v2 TickTeams allocates %v per tick, want at most 4 (input.Step's command progress slice, one per fighter)", allocs)
	}
}

// powerProgram is an idle fighter that adds add to its power on its first tick
// and copies the Power trigger into var(0) on its second.
func powerProgram(add string) FighterProgram {
	prog := bodyProgram()
	def := prog.States[0]
	def.Controllers = []cns.Controller{
		ctrlWith("PowerAdd", "Time = 0", map[string]string{"value": add}),
		ctrlWith("VarSet", "Time = 1", map[string]string{"var(0)": "Power"}),
	}
	prog.States[0] = def
	return prog
}

func powerMatch(t *testing.T, adds [4]string) *TeamMatch {
	t.Helper()
	return newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {powerProgram(adds[0]), at(-300, match.FacingRight)},
		1: {powerProgram(adds[1]), at(300, match.FacingLeft)},
		2: {powerProgram(adds[2]), at(-200, match.FacingRight)},
		3: {powerProgram(adds[3]), at(200, match.FacingLeft)},
	})
}

// With PowerShare (the default) the team's power lives on its first slot: a
// PowerAdd by P3 lands on P1's power (powerAdd, char.go:9032-9039,
// powerOwner, char.go:5486-5495), and the other side's stays alone.
func TestTickTeams_PowerShare_PowerAddByAPartnerLandsOnTheTeamPower(t *testing.T) {
	m := powerMatch(t, [4]string{"0", "0", "30", "0"})
	res := tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	want := [4]int{30, 0, 30, 0}
	for slot, power := range want {
		if got := res.State.Fighters[slot].Power; got != power {
			t.Errorf("slot %d power = %d, want %d", slot, got, power)
		}
	}
}

// Ikemen GO reads a redirected Power from the live owner (getPower,
// char.go:5825-5827): once P3 adds to the team power, the fighters acting
// after it read P1's new power through partner/enemy redirections.
func TestTickTeams_PowerShare_TheTeamShowsItsNewPowerAtOnce(t *testing.T) {
	m := powerMatch(t, [4]string{"0", "0", "30", "0"})
	tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	m.Link()
	players := m.Runtimes[3].Context.Players
	if len(players) == 0 {
		t.Fatal("P4 does not read the other players")
	}
	if got := players[0].Power; got != 30 {
		t.Errorf("P4 reads P1 power = %d, want 30 (P3's add on the team power)", got)
	}
}

func TestTickTeams_PowerShare_PowerAddsOfTwoMembersInOneTickBothCount(t *testing.T) {
	m := powerMatch(t, [4]string{"50", "0", "30", "0"})
	res := tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	if got := res.State.Fighters[0].Power; got != 80 {
		t.Errorf("P1 power = %d, want 80 (P1's 50 and P3's 30)", got)
	}
	if got := res.State.Fighters[2].Power; got != 80 {
		t.Errorf("P3 power = %d, want 80", got)
	}
}

func TestTickTeams_PowerShare_PowerTriggerOfAPartnerReadsTheTeamPower(t *testing.T) {
	m := powerMatch(t, [4]string{"50", "0", "0", "0"})
	tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	tickTeams(t, m, 2, &[match.MaxPlayers]input.TickInput{})
	if got := m.Runtimes[2].Context.Vars[0]; got != 50 {
		t.Errorf("P3's Power trigger = %d, want 50 (P1's PowerAdd)", got)
	}
}

func TestTickTeams_PowerShareOff_EachMemberKeepsItsOwnPower(t *testing.T) {
	m := powerMatch(t, [4]string{"50", "0", "30", "0"})
	m.State.Options.PowerShare = false
	res := tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{})
	if p1, p3 := res.State.Fighters[0].Power, res.State.Fighters[2].Power; p1 != 50 || p3 != 30 {
		t.Errorf("P1, P3 power = %d, %d, want 50, 30", p1, p3)
	}
}

// noHitPower adds getpower and givepower 0 to a HitDef's parameters: these tests
// follow the poweradd of a state a hit sends the defender to, not the power the
// hit gives by default (damage times lifetopowermul, char.go:1013-1044).
func noHitPower(params map[string]string) map[string]string {
	params["getpower"], params["givepower"] = "0", "0"
	return params
}

// powerAdd of an entered state's StateDef (bytecode.go:5511-5512) lands when a
// HitDef's p2stateno sends the defender there, on the tick after the hit, when
// the state is entered (stateChange2, char.go:6704-6706): the team's power then
// changes as any other power change (powerAdd, char.go:9032-9044). The tests
// below with a hit-phase gain read it after that second tick.
func TestTickTeams_PowerShare_PowerAddOfAHitStateHeaderReachesThePartner(t *testing.T) {
	attacker := timedHitProgram("Time = 0", noHitPower(map[string]string{"p2stateno": "700"}))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got := res.State.Fighters[1].StateNo; got != 700 {
		t.Fatalf("defender state = %d, want 700 (the hit must land and enter p2stateno)", got)
	}
	for _, slot := range []int{1, 3} {
		if got := res.State.Fighters[slot].Power; got != 40 {
			t.Errorf("slot %d power = %d, want 40 shared by the defender's team", slot, got)
		}
		if got := m.Runtimes[slot].Context.Power; got != 40 {
			t.Errorf("slot %d runtime power = %d, want 40", slot, got)
		}
	}
}

// Under PowerShare the team holds one power (powerOwner, char.go:5486-5495),
// so two members gaining power in the same hit phase add both gains.
func TestTickTeams_PowerShare_TwoHitStateHeadersInOneTickAddUp(t *testing.T) {
	attacker := timedHitProgram("Time = 0", noHitPower(map[string]string{"p2stateno": "700"}))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {hurtProgram(), at(40, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	for _, slot := range []int{1, 3} {
		if got := res.State.Fighters[slot].StateNo; got != 700 {
			t.Fatalf("slot %d state = %d, want 700 (both defenders must be hit)", slot, got)
		}
		if got := res.State.Fighters[slot].Power; got != 80 {
			t.Errorf("slot %d power = %d, want 80 (40 + 40 on the team's one power)", slot, got)
		}
	}
}

func TestTickTeams_PlayersReadTheLifeMaxOfEachPlayer(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	m.State.LifeMax = [match.MaxPlayers]int{1200, 800, 600, 700}
	tickTeams(t, m, 1, noInput)
	m.Link()
	for slot, want := range []int{1200, 800, 600, 700} {
		if got := m.Runtimes[0].Context.Players[slot].LifeMax; got != want {
			t.Errorf("slot %d reads LifeMax %d of player %d, want %d", 0, got, slot, want)
		}
	}
}

// withPowerMax gives the runtime of slot the character's [Data] power cap.
func withPowerMax(t *testing.T, m *TeamMatch, slot, max int) {
	t.Helper()
	c, err := evaluator.ParseConstants(strings.NewReader(fmt.Sprintf("[Data]\npower = %d\n", max)))
	if err != nil {
		t.Fatal(err)
	}
	m.Runtimes[slot].Context.Consts = c
}

// withPower starts the fighter of slot with that power.
func withPower(m *TeamMatch, slot, power int) {
	m.State.Fighters[slot].Power = power
	m.Runtimes[slot].Context.Power = power
	m.State.TeamPower[match.SideOfSlot(slot)] = power
}

// wakeProgram is a fighter whose state runs the controllers in order.
func wakeProgram(controllers ...cns.Controller) FighterProgram {
	prog := bodyProgram()
	def := prog.States[0]
	def.Controllers = controllers
	prog.States[0] = def
	return prog
}

func modifyTeamSide(side string) cns.Controller {
	return ctrlWith("ModifyPlayer", "Time = 0", map[string]string{"teamside": side})
}

func powerAddAt(trigger, value string) cns.Controller {
	return ctrlWith("PowerAdd", trigger, map[string]string{"value": value})
}

func powers(m *TeamMatch, res TeamTickResult) [4]int {
	var out [4]int
	for slot := range out {
		out[slot] = res.State.Fighters[slot].Power
	}
	return out
}

// powerOwner (char.go:5486-5495) is the team of the fighter's teamside, and
// the fighter's own root when it is neutral: a neutral fighter keeps its own
// power.
func TestTickTeams_PowerShare_NeutralFighterKeepsItsOwnPower(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {wakeProgram(modifyTeamSide("0"), powerAddAt("Time = 1", "30")), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{0, 0, 30, 0}; got != want {
		t.Errorf("powers = %v, want %v (the neutral P3 gains alone)", got, want)
	}
}

// A fighter moved to the other team feeds that team's power, which lives on
// its first slot (sys.chars[teamside][0]).
func TestTickTeams_PowerShare_FighterMovedToAnotherTeamFeedsThatTeam(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {wakeProgram(modifyTeamSide("2"), powerAddAt("Time = 1", "30")), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{0, 30, 30, 30}; got != want {
		t.Errorf("powers = %v, want %v (P3 now pools with P2 and P4)", got, want)
	}
}

// Members that share their power have the highest cap of the team, whoever adds to it (SetupCharRoundStart, v1.0.0,
// system.go:4231-4244; the match simul-lee-nakoruru-homer-ash, tick 1345: Lee's 1000, Homer's 4000).
func TestTickTeams_PowerShare_ThePowerIsClampedOnTheHighestCapOfTheTeam(t *testing.T) {
	for _, tt := range []struct{ first, last, want int }{{1000, 1500, 1500}, {1500, 1000, 1500}, {1000, 1000, 1000}} {
		m := powerMatch(t, [4]string{"0", "0", "2000", "0"})
		withPowerMax(t, m, 0, tt.first)
		withPowerMax(t, m, 2, tt.last)
		res := tickTeams(t, m, 1, noInput)
		if got, want := powers(m, res), [4]int{tt.want, 0, tt.want, 0}; got != want {
			t.Errorf("caps %d and %d: powers = %v, want %v", tt.first, tt.last, got, want)
		}
	}
}

func hitPowerMatch(t *testing.T, header int, defenders ...int) *TeamMatch {
	t.Helper()
	attacker := timedHitProgram("Time = 0", noHitPower(map[string]string{"p2stateno": "700"}))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: header}
	slots := map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {hurtProgram(), at(40, match.FacingLeft)},
	}
	return newTeamMatch(t, simul2v2, slots)
}

func TestTickTeams_PowerShare_HitPhaseGainIsClampedOnTheTeamsPowerMax(t *testing.T) {
	m := hitPowerMatch(t, 40)
	withPowerMax(t, m, 1, 50)
	withPowerMax(t, m, 3, 50)
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{0, 50, 0, 50}; got != want {
		t.Errorf("powers = %v, want %v (two gains of 40 capped by their team's 50)", got, want)
	}
}

func TestTickTeams_PowerShare_NegativeHitPhasePowerAddStopsAtZero(t *testing.T) {
	m := hitPowerMatch(t, -40)
	withPower(m, 1, 10)
	withPower(m, 3, 10)
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{0, 0, 0, 0}; got != want {
		t.Errorf("powers = %v, want %v (the team's 10 cannot go below 0)", got, want)
	}
}

func TestTickTeams_PowerShareOff_HitPhasePowerAddChangesOnlyTheDefender(t *testing.T) {
	m := hitPowerMatch(t, 40)
	m.State.Options.PowerShare = false
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got := res.State.Fighters[1].StateNo; got != 700 {
		t.Fatalf("defender state = %d, want 700", got)
	}
	// Both defenders are hit by this HitDef, each gains its own 40.
	if got, want := powers(m, res), [4]int{0, 40, 0, 40}; got != want {
		t.Errorf("powers = %v, want %v", got, want)
	}
}

func TestTickTeams_PowerShareOff_HitPhasePowerAddOfOneDefenderLeavesItsPartnerAlone(t *testing.T) {
	m := hitPowerMatch(t, 40)
	m.State.Options.PowerShare = false
	m.State.Fighters[3].Position.X = 900 // out of reach of the hit box
	m.Runtimes[3].Context.Position.X = 900
	tickTeams(t, m, 1, noInput)
	res := tickTeams(t, m, 2, noInput)
	if got, want := powers(m, res), [4]int{0, 40, 0, 0}; got != want {
		t.Errorf("powers = %v, want %v", got, want)
	}
}

func TestTickTeams_PowerShare_NeutralDefenderInTheHitPhaseGainsAlone(t *testing.T) {
	attacker := timedHitProgram("Time = 1", noHitPower(map[string]string{"p2stateno": "700", "affectteam": "B"}))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)},
		3: {hurtProgramWith(modifyTeamSide("0")), at(40, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	res := tickTeams(t, m, 3, noInput)
	if got := res.State.Fighters[3].StateNo; got != 700 {
		t.Fatalf("neutral defender state = %d, want 700 (affectteam B hits it)", got)
	}
	if got, want := powers(m, res), [4]int{0, 40, 0, 40}; got != want {
		t.Errorf("powers = %v, want %v (P2 and the neutral P4 each gain 40 alone)", got, want)
	}
}

func TestTickTeams_PowerShare_FighterMovedToAnotherTeamAddsItsHitPhaseGainToThatTeam(t *testing.T) {
	attacker := timedHitProgram("Time = 1", noHitPower(map[string]string{"p2stateno": "700"}))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {attacker, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {hurtProgramWith(modifyTeamSide("2")), at(30, match.FacingRight)},
		3: {hurtProgram(), at(50, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	res := tickTeams(t, m, 3, noInput)
	for _, slot := range []int{1, 2, 3} {
		if got := res.State.Fighters[slot].StateNo; got != 700 {
			t.Fatalf("slot %d state = %d, want 700", slot, got)
		}
	}
	if got, want := powers(m, res), [4]int{0, 120, 120, 120}; got != want {
		t.Errorf("powers = %v, want %v (three gains of 40 on the team P3 joined)", got, want)
	}
}

// After ModifyPlayer teamside the fighter reads and feeds the power of its new
// team (powerOwner, char.go:5486-5495): P3 joins a team holding 500 and adds 30.
func TestTickTeams_PowerShare_FighterMovedToAnotherTeamReadsAndAddsToThatPool(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {wakeProgram(modifyTeamSide("2"),
			ctrlWith("VarSet", "Time = 1", map[string]string{"var(0)": "Power"}),
			powerAddAt("Time = 2", "30")), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	withPower(m, 1, 500)
	withPower(m, 3, 500)
	withPower(m, 2, 0)
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	if got := m.Runtimes[2].Context.Vars[0]; got != 500 {
		t.Errorf("moved P3's Power trigger = %d, want 500 (its new team's power)", got)
	}
	res := tickTeams(t, m, 3, noInput)
	if got, want := powers(m, res), [4]int{0, 530, 530, 530}; got != want {
		t.Errorf("powers = %v, want %v", got, want)
	}
}

// The base of a hit-phase gain is the pool of the team, not the copy of its
// first slot, which may have left the team: P1 joins team 2, P2 adds 300, then
// P3 alone on team 1 is hit into a state with poweradd 40.
func TestTickTeams_PowerShare_HitPhaseGainOfATeamWhoseFirstSlotLeftStartsFromThePool(t *testing.T) {
	attacker := timedHitProgram("Time = 2", noHitPower(map[string]string{"p2stateno": "700"}), powerAddAt("Time = 1", "300"))
	attacker.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {wakeProgram(modifyTeamSide("2")), at(-400, match.FacingRight)},
		1: {attacker, at(40, match.FacingLeft)},
		2: {hurtProgram(), at(0, match.FacingRight)},
		3: {bodyProgram(), at(400, match.FacingLeft)},
	})
	tickTeams(t, m, 1, noInput)
	tickTeams(t, m, 2, noInput)
	tickTeams(t, m, 3, noInput)
	res := tickTeams(t, m, 4, noInput)
	if got := res.State.Fighters[2].StateNo; got != 700 {
		t.Fatalf("P3 state = %d, want 700 (the hit must land)", got)
	}
	if got, want := powers(m, res), [4]int{300, 300, 40, 300}; got != want {
		t.Errorf("powers = %v, want %v (P3 alone on team 1 gains 40)", got, want)
	}
}

// A team whose members gain 40 and lose 40 in one hit phase still ends with
// the one pool value, 100, in every copy.
func TestTickTeams_PowerShare_HitPhaseGainsThatCancelStillPoolTheTeam(t *testing.T) {
	gain := timedHitProgram("Time = 0", noHitPower(map[string]string{"p2stateno": "700"}))
	gain.States[700] = cns.StateDef{Number: 700, Type: cns.StateTypeStanding, PowerAdd: 40}
	loss := timedHitProgram("Time = 0", noHitPower(map[string]string{"p2stateno": "701"}))
	loss.States[701] = cns.StateDef{Number: 701, Type: cns.StateTypeStanding, PowerAdd: -40}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {gain, at(0, match.FacingRight)},
		1: {hurtProgram(), at(40, match.FacingLeft)},
		2: {loss, at(400, match.FacingRight)},
		3: {hurtProgram(), at(440, match.FacingLeft)},
	})
	withPower(m, 1, 100)
	withPower(m, 3, 100)
	res := tickTeams(t, m, 1, noInput)
	if p2, p4 := res.State.Fighters[1].StateNo, res.State.Fighters[3].StateNo; p2 != 700 || p4 != 701 {
		t.Fatalf("defender states = %d, %d, want 700, 701", p2, p4)
	}
	if got, want := powers(m, res), [4]int{0, 100, 0, 100}; got != want {
		t.Errorf("powers = %v, want %v", got, want)
	}
}

// A helper starts with the match's life max of its player, as newHelper gives
// it h.life, h.lifeMax = c.lifeMax (char.go:7200).
func TestTickTeams_HelperSpawned_StartsWithTheLifeMaxOfItsSpawner(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {spawnerProgram(nil), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	m.State.LifeMax = [match.MaxPlayers]int{1000, 1000, 1400, 1000}
	tickTeams(t, m, 1, noInput)
	if len(m.Runtimes[2].Helpers) != 1 {
		t.Fatalf("helpers = %d, want 1", len(m.Runtimes[2].Helpers))
	}
	h := m.Runtimes[2].Helpers[0].Context
	if h.Health != 1400 || h.LifeMax != 1400 {
		t.Errorf("helper Health, LifeMax = %d, %d, want 1400, 1400", h.Health, h.LifeMax)
	}
}

// A helper has the power max its spawner has, a ModifyPlayer's included (char.go:6901).
func TestTickTeams_HelperSpawned_TakesThePowerMaxOfItsSpawner(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {spawnerProgram(nil), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	m.Runtimes[2].Context.ModifyPowerMax(1200)
	tickTeams(t, m, 1, noInput)
	if len(m.Runtimes[2].Helpers) != 1 {
		t.Fatalf("helpers = %d, want 1", len(m.Runtimes[2].Helpers))
	}
	if got := m.Runtimes[2].Helpers[0].Context.PowerMax(); got != 1200 {
		t.Errorf("helper PowerMax = %d, want 1200", got)
	}
}

// A helper's Win and Lose read its root's slot (char.go:5952-5957, 6597-6602):
// P1's team won, so the helper of P3 wins and the helper of P4 loses.
func TestTickTeams_HelperWinAndLose_FollowTheSlotOfItsRoot(t *testing.T) {
	spawner := func() FighterProgram {
		prog := spawnerProgram(nil)
		def := prog.States[1000]
		def.Controllers = append([]cns.Controller{
			ctrlWith("VarSet", "1", map[string]string{"var(0)": "Win"}),
			ctrlWith("VarSet", "1", map[string]string{"var(1)": "Lose"}),
		}, def.Controllers...)
		prog.States[1000] = def
		return prog
	}
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {bodyProgram(), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {spawner(), at(-200, match.FacingRight)},
		3: {spawner(), at(200, match.FacingLeft)},
	})
	cfg := TickConfig{Bounds: testBounds(), Tick: 1, ComboWindow: 60, Round: &RoundProgress{
		State: 4, Result: round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1},
	}}
	if _, err := TickTeams(m, noInput, cfg); err != nil {
		t.Fatal(err)
	}
	for slot, want := range map[int][2]int{2: {1, 0}, 3: {0, 1}} {
		if len(m.Runtimes[slot].Helpers) != 1 {
			t.Fatalf("slot %d helpers = %d, want 1", slot, len(m.Runtimes[slot].Helpers))
		}
		vars := m.Runtimes[slot].Helpers[0].Context.Vars
		if got := [2]int{vars[0], vars[1]}; got != want {
			t.Errorf("helper of slot %d: Win, Lose = %v, want %v", slot, got, want)
		}
	}
}

// The cap of a team that shares its power holds through a tag change of the tick (SetupCharRoundStart writes it once
// a round, v1.0.0, system.go:4231-4244).
func TestTickTeams_PowerShare_ATagChangeKeepsTheCapOfTheTeam(t *testing.T) {
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {wakeProgram(cns.Controller{Type: "TagIn", TriggerGroups: [][]string{{"Time = 0"}}}), at(-300, match.FacingRight)},
		1: {bodyProgram(), at(300, match.FacingLeft)},
		2: {wakeProgram(powerAddAt("Time = 0", "10")), at(-200, match.FacingRight)},
		3: {bodyProgram(), at(200, match.FacingLeft)},
	})
	withPowerMax(t, m, 0, 3000)
	withPowerMax(t, m, 2, 5000)
	m.State.TeamPower[match.SideP1] = 4500
	res := tickTeams(t, m, 1, noInput)
	if got, want := powers(m, res), [4]int{4510, 0, 4510, 0}; got != want {
		t.Errorf("powers = %v, want %v", got, want)
	}
}

// A host that rolls back plays a kept match again: a write to the variable of an enemy's helper must not reach it.
func TestTickTeams_AWriteToAHelpersVariableLeavesAKeptMatchAsItWas(t *testing.T) {
	maker := orderProgram(nil, ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "5", "stateno": "0"}))
	writer := orderProgram(nil,
		varFrom("1", "Time = 2", "enemy, helper(5), Var(6)"),
		varFrom("2", "Time = 2", "enemy, helper(5), Var(6) := 3"))
	// The writer acts before the helper's player, whose turn renews what the others see of it.
	m := newTeamMatch(t, simul2v2, map[int]teamSlot{
		0: {writer, at(0, match.FacingRight)}, 1: {maker, at(100, match.FacingLeft)},
		2: {bodyProgram(), at(-200, match.FacingRight)}, 3: {bodyProgram(), at(300, match.FacingLeft)},
	})
	var in [match.MaxPlayers]input.TickInput
	tickTeams(t, m, 1, &in)
	tickTeams(t, m, 2, &in)
	kept := *m
	for _, play := range []string{"first", "again"} {
		played := kept
		tickTeams(t, &played, 3, &in)
		if got := played.Runtimes[0].Context.Vars[1]; got != 0 {
			t.Errorf("played %s, the variable before the write = %d, want 0", play, got)
		}
		if got := played.Runtimes[1].Helpers[0].Context.Vars[6]; got != 3 {
			t.Errorf("played %s, the helper's variable = %d, want 3", play, got)
		}
	}
}
