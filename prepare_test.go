package engine

import (
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// What v1.0.0 does to every char before any acts (actionPrepare, char.go:11717-11870) is read through Tick: P1 acts first
// and writes in its variables what it reads of P2 (slot 1), which holds forward from the first tick.

var holdsForward = &[match.MaxPlayers]input.TickInput{1: {Left: true}}

// preparedMatch is a 2v2 where P2 (slot 1, facing left) has a walk state, and P1 reads the given triggers of its P2 in
// its variables 0, 1, ... P2 asserts nowalk each tick when flag is true, which its walk does not have to run.
func preparedMatch(t *testing.T, flag bool, reads ...string) *TeamMatch {
	t.Helper()
	m := lifeless(t, "")
	m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
	var controllers []cns.Controller
	for n, read := range reads {
		controllers = append(controllers, ctrlWith("VarSet", "1", map[string]string{"v": string(rune('0' + n)), "value": read}))
	}
	m.Programs[0] = hurtProgramWith(controllers...)
	if flag {
		m.Programs[1] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nojump"}))
	}
	m.Programs[1].States[20] = cns.StateDef{Number: 20, Type: cns.StateTypeStanding, Ctrl: true}
	return m
}

func varsOf(m *TeamMatch, slot, n int) []int {
	vars := make([]int, n)
	for i := range vars {
		vars[i] = int(m.Runtimes[slot].Context.Vars[i])
	}
	return vars
}

// A fighter that has not acted is read in the state its keys have put it in, as its own turn finds it.
func TestTick_AFighterThatHasNotActedIsReadInTheStateOfItsBasicAction(t *testing.T) {
	m := preparedMatch(t, false, "P2StateNo", "P2, PrevStateNo", "P2, Time", "P2, Vel X")
	tickTeams(t, m, 1, holdsForward)
	if got := varsOf(m, 0, 3); got[0] != 20 || got[1] != 0 || got[2] != 0 {
		t.Errorf("P1 read P2 in state %d after %d at time %d, want 20 after 0 at time 0", got[0], got[1], got[2])
	}
	if got := m.State.Fighters[1].StateNo; got != 20 {
		t.Errorf("P2 is in state %d after its turn, want 20", got)
	}
}

// Its flags have started over before anyone acts: those of the tick before are not read, those it asserts in its turn are
// there for the next tick's.
func TestTick_TheFlagsOfAFighterThatHasNotActedHaveStartedOver(t *testing.T) {
	m := preparedMatch(t, true, "P2, IsAsserted(nojump)")
	for tick := 1; tick <= 2; tick++ {
		tickTeams(t, m, tick, noInput)
		if got := varsOf(m, 0, 1)[0]; got != 0 {
			t.Errorf("tick %d: P1 read nojump of P2 as %d before its turn, want 0", tick, got)
		}
		if !m.Runtimes[1].Context.Asserted.Has("nojump") {
			t.Errorf("tick %d: P2 has not nojump after its turn", tick)
		}
	}
}

// A fighter under a Pause keeps its flags and is not moved by its keys.
func TestTick_AFighterUnderAPauseKeepsItsFlagsAndIsNotMoved(t *testing.T) {
	m := preparedMatch(t, true)
	tickTeams(t, m, 1, noInput)
	m.State.PauseTime = 5
	tickTeams(t, m, 2, holdsForward)
	if !m.Runtimes[1].Context.Asserted.Has("nojump") {
		t.Error("P2 under a pause has lost nojump, want the flag it keeps")
	}
	if got := m.State.Fighters[1].StateNo; got != 0 {
		t.Errorf("P2 under a pause is in state %d, want 0", got)
	}
}

// A WinMUGEN character in a hit pause keeps its flags but those that pass (char.go:11848-11861), a MUGEN 1.1 one keeps none.
func TestTick_AFlagIsKeptInAHitPauseByAWinMugenCharacterOnly(t *testing.T) {
	for _, tt := range []struct {
		name    string
		version [2]int
		want    int
	}{{"WinMUGEN", [2]int{0, 5}, 1}, {"MUGEN 1.1", [2]int{1, 1}, 0}} {
		m := preparedMatch(t, false, "P2, IsAsserted(nojump)")
		rt := &m.Runtimes[1]
		rt.Context.MugenVersion, rt.HitPause = tt.version, 3
		rt.Context.Asserted = evaluator.AssertFlagSet("nojump")
		tickTeams(t, m, 1, noInput)
		if got := varsOf(m, 0, 1)[0]; got != tt.want {
			t.Errorf("%s: P1 read nojump of P2 in a hit pause as %d, want %d", tt.name, got, tt.want)
		}
		if got := rt.Context.Asserted.Has("nojump"); got != (tt.want == 1) {
			t.Errorf("%s: P2 has nojump after its turn: %v, want %v", tt.name, got, tt.want == 1)
		}
	}
}

// A partner on standby is not moved by its keys, in a Tag match.
func TestTick_APartnerOnStandbyIsNotMovedByItsKeys(t *testing.T) {
	for _, standby := range []bool{false, true} {
		m := newTeamMatch(t, tag2v2, map[int]teamSlot{
			0: {hurtProgram(), at(0, match.FacingRight)}, 1: {hurtProgram(), at(300, match.FacingLeft)},
			2: {hurtProgram(), at(-100, match.FacingRight)}, 3: {hurtProgram(), at(400, match.FacingLeft)},
		})
		m.Programs[2].States[20] = cns.StateDef{Number: 20, Type: cns.StateTypeStanding, Ctrl: true}
		m.State.SetStandby(2, standby)
		tickTeams(t, m, 1, &[match.MaxPlayers]input.TickInput{2: {Right: true}})
		want := 20
		if standby {
			want = 0
		}
		if got := m.State.Fighters[2].StateNo; got != want {
			t.Errorf("standby %v: the partner is in state %d, want %d", standby, got, want)
		}
	}
}

// A TargetState of the tick finds the target in the state its keys have put it in, which is then its PrevStateNo
// (drill-prepared, tick 574).
func TestTick_ATargetStateFindsTheTargetWhereItsKeysHavePutIt(t *testing.T) {
	m := preparedMatch(t, false)
	m.Programs[0] = hurtProgramWith(ctrlWith("TargetState", "1", map[string]string{"value": "8511"}))
	m.Runtimes[0].Context.Targets = []evaluator.TargetRef{{Slot: 1}}
	m.Runtimes[1].Context.MoveType = 'H'
	tickTeams(t, m, 1, holdsForward)
	ctx := &m.Runtimes[1].Context
	if ctx.StateNo != 8511 || ctx.PrevStateNo != 20 {
		t.Errorf("the target is in state %d after %d, want 8511 after 20", ctx.StateNo, ctx.PrevStateNo)
	}
}

// A flag given to a fighter that has not acted is there for its turn, and the tick's before is not.
func TestTick_AFlagGivenToAFighterThatHasNotActedIsThereForItsTurn(t *testing.T) {
	m := preparedMatch(t, false)
	m.Programs[0] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nojump", "redirectid": "EnemyNear, ID"}))
	m.Programs[1] = hurtProgramWith(ctrlWith("VarSet", "1", map[string]string{"v": "0", "value": "IsAsserted(nojump)"}))
	tickTeams(t, m, 1, noInput)
	if got := varsOf(m, 1, 1)[0]; got != 1 {
		t.Errorf("P2 read its nojump as %d in the turn of the tick it was given in, want 1", got)
	}
}

// A target is read, by the controllers that act on it, with the flags it has before its turn: those given to it in the
// tick, none of the tick before (actionPrepare, v1.0.0, char.go:11859-11860, 8499).
func TestTick_ATargetRedLifeAddReadsTheFlagsOfTheTargetBeforeItsTurn(t *testing.T) {
	for _, tt := range []struct {
		name string
		give bool
		want int
	}{{"of the tick before", false, 400}, {"given in the tick", true, 500}} {
		m := lifeless(t, "")
		m.State.Fighters[1].Health, m.State.Fighters[3].Health = 1000, 1000
		m.Programs[1] = hurtProgramWith(ctrlWith("TargetRedLifeAdd", "1", map[string]string{"value": "-100", "absolute": "1"}))
		m.Programs[2] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noredlifedamage"}))
		m.Runtimes[1].Context.Targets = []evaluator.TargetRef{{Slot: 2}}
		target := &m.Runtimes[2].Context
		target.Asserted, target.LifeMax = evaluator.AssertFlagSet("noredlifedamage"), 1000
		target.Health, target.RedLife, target.MoveType = 300, 500, 'H'
		m.State.Fighters[2].Health = 300
		if tt.give {
			m.Programs[0] = hurtProgramWith(ctrlWith("AssertSpecial", "1", map[string]string{"flag": "noredlifedamage", "redirectid": "Partner, ID"}))
		}
		tickTeams(t, m, 1, noInput)
		if got := m.Runtimes[2].Context.RedLife; got != tt.want {
			t.Errorf("noredlifedamage %s: red life %d, want %d", tt.name, got, tt.want)
		}
	}
}

// A helper with keyctrl walks by the keys of its player, and the player, which acts before it, reads it walking; one
// without keyctrl has no keys of its own.
func TestTick_AHelperWithKeyCtrlIsReadWalkingByAFighterThatActsBeforeIt(t *testing.T) {
	for _, tt := range []struct {
		keyCtrl string
		want    int
	}{{"1", 20}, {"0", 30}} {
		spawn := ctrlWith("Helper", "!NumHelper(5)", map[string]string{"id": "5", "stateno": "30", "pos": "0, 0", "keyctrl": tt.keyCtrl})
		read := ctrlWith("VarSet", "NumHelper(5)", map[string]string{"v": "0", "value": "helper(5), StateNo"})
		m := lifeless(t, "")
		m.Programs[0].States[-2] = standing(-2, spawn, read)
		m.Programs[0].States[20] = standing(20)
		m.Programs[0].States[30] = standing(30)
		forward := &[match.MaxPlayers]input.TickInput{0: {Right: true}}
		for tick := 1; tick <= 3; tick++ {
			tickTeams(t, m, tick, forward)
		}
		if got := varsOf(m, 0, 1)[0]; got != tt.want {
			t.Errorf("keyctrl %s: the player read its helper in state %d, want %d", tt.keyCtrl, got, tt.want)
		}
	}
}

// The command the computer gives a helper with keyctrl reaches it before anyone acts (commandUpdate, char.go:13296-
// 13315, called before actionPrepare, char.go:13376-13387): its player reads it in the same tick. Kyo XIII dashes
// from (Helper(11500), command = "FF").
func TestTick_APlayerReadsAtOnceTheCommandTheComputerGivesItsKeyCtrlHelper(t *testing.T) {
	read := ctrlWith("VarSet", "NumHelper(5)", map[string]string{"var(2)": `helper(5), command = "cheated"`})
	prog := spawnerProgram(map[string]string{"keyctrl": "1"}, read)
	prog.Commands = cmd.CommandFile{Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1}, Commands: []cmd.Command{{Name: "other", Input: "b"}, {Name: "cheated", Input: "a"}}}
	state, progs, rts := projMatch(t, prog, 900)
	rts[0].Context.AILevel = 8
	made, _ := runProj(t, state, progs, rts, 1)
	made.State.RandSeed = cheatSeed
	res, err := Tick(made.State, progs, made.Fighters, [2]input.TickInput{}, TickConfig{Bounds: testBounds(), Tick: 2, ComboWindow: 60})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Fighters[match.SideP1].Context.Vars[2]; got != 1 {
		t.Errorf("the player read its helper's command %d in the tick the computer gave it, want 1", got)
	}
}

// What a hit pause keeps is decided by the version of the fighter itself, also in the states of another character
// (actionPrepare runs at minus 3, where stWgi is the fighter's own, v1.0.0, char.go:11718, 3679-3685, 11850): an attacker
// a ReversalDef's p2stateno sent into the reverser's states keeps its flags when it is a WinMUGEN character, whatever
// the reverser is, and loses them when it is not.
func TestTick_AFlagInAHitPauseFollowsTheVersionOfTheReversedFighterNotOfTheStatesItRuns(t *testing.T) {
	for _, tt := range []struct {
		name     string
		attacker [2]uint16
		reverser [2]uint16
		want     bool
	}{
		{"a WinMUGEN attacker in MUGEN 1.0 states", [2]uint16{0, 5}, [2]uint16{1, 0}, true},
		{"a MUGEN 1.1 attacker in WinMUGEN states", [2]uint16{1, 1}, [2]uint16{0, 5}, false},
	} {
		reverser := reverserWith(map[string]string{"p2stateno": "900"})
		reverser.MugenVersion = tt.reverser
		attacker := withHurtBox(timedHitProgram("Time = 0", nil, ctrlWith("AssertSpecial", "1", map[string]string{"flag": "nojump"})))
		attacker.MugenVersion = tt.attacker
		m := newTeamMatch(t, simul2v2, map[int]teamSlot{
			0: {reverser, at(0, match.FacingRight)}, 1: {attacker, at(20, match.FacingLeft)},
			2: {hurtProgram(), at(-900, match.FacingRight)}, 3: {hurtProgram(), at(900, match.FacingLeft)},
		})
		tickTeams(t, m, 1, noInput)
		ctx := &m.Runtimes[1].Context
		if !ctx.InOpponentStates || m.Runtimes[1].HitPause <= 0 {
			t.Fatalf("%s: the attacker is in the reverser's states %v with a hit pause of %d, the test shows nothing", tt.name, ctx.InOpponentStates, m.Runtimes[1].HitPause)
		}
		tickTeams(t, m, 2, noInput)
		if got := ctx.Asserted.Has("nojump"); got != tt.want {
			t.Errorf("%s: the attacker has nojump after a tick of its hit pause: %v, want %v", tt.name, got, tt.want)
		}
	}
}
