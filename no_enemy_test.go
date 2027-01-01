package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// A fighter with no enemy acts, reads nobody and keeps turning to the last P2 it had (v1.0.0). Its P2 is nobody
// when no player of another teamside than its own, a neutral one apart, is there (isEnemyOf, char.go:5178-5200;
// enemyNear, char.go:14258-14262, p2, char.go:5136-5146). What a trigger reads of nobody is undefined: P2Dist and
// P2BodyDist (rdDistX, char.go:9089-9092; p2BodyDistX, 9125-9128; bytecode.go:2977-2988), the redirections (enemy,
// enemynear, p2: bytecode.go:1978-2012), and an undefined number is read as 0 (ToI, bytecode.go:1107-1112).
// NumEnemy counts the players isEnemyOf accepts (numEnemy, char.go:5674-5684).

// enemyReads are the six things a fighter reads of its enemy, kept in var(0) to var(5).
func enemyReads() []cns.Controller {
	return []cns.Controller{
		recordVar("0", "P2Dist X"),
		recordVar("1", "NumEnemy"),
		recordVar("2", "P2BodyDist X"),
		recordVar("3", "enemy(0), Life"),
		recordVar("4", "enemynear(0), Life"),
		recordVar("5", "P2, Life"),
	}
}

// readsOf are the six reads of a fighter.
func readsOf(rt FighterRuntime) [6]int {
	var reads [6]int
	for i := range reads {
		reads[i] = int(rt.Context.Vars[i])
	}
	return reads
}

// duel is a one-on-one match run with Tick: P1 at x = -10 facing right, P2 at x = 30 facing left, 1000 life each.
type duel struct {
	t     *testing.T
	state match.MatchState
	progs [2]FighterProgram
	rts   [2]FighterRuntime
	in    [2]input.TickInput
	tick  int
	// round is the round's progress the fighters read, none for the fight (RoundState 2).
	round *RoundProgress
}

func newDuel(t *testing.T, p1, p2 map[int]cns.StateDef) *duel {
	t.Helper()
	f1 := match.FighterState{Side: match.SideP1, Facing: match.FacingRight, Position: match.Position{X: -10}, Health: 1000}
	f2 := match.FighterState{Side: match.SideP2, Facing: match.FacingLeft, Position: match.Position{X: 30}, Health: 1000}
	state, err := match.NewMatchState(1, 1000, f1, f2)
	if err != nil {
		t.Fatal(err)
	}
	d := &duel{t: t, state: *state, progs: [2]FighterProgram{FighterProgram{}.WithStates(p1), FighterProgram{}.WithStates(p2)}}
	for side, f := range [2]match.FighterState{f1, f2} {
		rt, err := d.progs[side].NewRuntime(f)
		if err != nil {
			t.Fatal(err)
		}
		d.rts[side] = rt
	}
	return d
}

func (d *duel) step() TickResult {
	d.t.Helper()
	d.tick++
	res, err := Tick(d.state, d.progs, d.rts, d.in, TickConfig{Bounds: testBounds(), Tick: d.tick, ComboWindow: 60, Round: d.round})
	if err != nil {
		d.t.Fatalf("Tick %d: %v", d.tick, err)
	}
	d.state, d.rts = res.State, res.Fighters
	return res
}

func changeSide(side, trigger string) cns.Controller {
	return ctrlWith("ModifyPlayer", trigger, map[string]string{"teamside": side})
}

func idleWith(ctrls ...cns.Controller) map[int]cns.StateDef {
	return map[int]cns.StateDef{0: standing(0, ctrls...)}
}

// P1 is neutral from tick 2 to tick 5 and back on its team at tick 6. P2, whose only possible enemy it is, has none
// meanwhile: it reads nobody and goes on. P1, the neutral one, still has P2 for enemy (isEnemyOf only looks at the
// other's teamside: P2's is not neutral and is not P1's -1).
func TestTick_AFighterLeftNeutralForSeveralTicks_LeavesTheOtherNoEnemyThenHasIt(t *testing.T) {
	p1 := idleWith(append(enemyReads(), changeSide("0", "Time = 1"), changeSide("1", "Time = 5"))...)
	d := newDuel(t, p1, idleWith(enemyReads()...))
	first := d.step()
	normal := readsOf(first.Fighters[match.SideP2])
	if normal[0] != 40 || normal[1] != 1 || normal[2] == 0 || normal[3] != 1000 || normal[4] != 1000 || normal[5] != 1000 {
		t.Fatalf("P2 reads %v with P1 on its team, want 40, 1, a body distance, 1000 three times", normal)
	}
	for tick := 2; tick <= 6; tick++ {
		res := d.step()
		want := [6]int{}
		if tick == 6 {
			want = normal
		}
		if got := readsOf(res.Fighters[match.SideP2]); got != want {
			t.Errorf("tick %d: P2 reads %v, want %v", tick, got, want)
		}
		if tick > 2 && tick < 6 {
			if got := readsOf(res.Fighters[match.SideP1]); got != normal {
				t.Errorf("tick %d: neutral P1 reads %v, want %v (P2 stays its enemy)", tick, got, normal)
			}
		}
	}
}

// Both neutral, or one on the team of the other: nobody has an enemy, the match goes on (isEnemyOf: a neutral
// fighter and a fighter of the same teamside are no enemy, char.go:5184-5186).
func TestTick_FightersWithNoEnemyOnTheField_ActAndReadNobody(t *testing.T) {
	cases := map[string]struct{ p1, p2 []cns.Controller }{
		"both neutral":            {[]cns.Controller{changeSide("0", "Time = 1")}, []cns.Controller{changeSide("0", "Time = 1")}},
		"one on the other's team": {[]cns.Controller{changeSide("2", "Time = 1")}, nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d := newDuel(t, idleWith(append(enemyReads(), c.p1...)...), idleWith(append(enemyReads(), c.p2...)...))
			d.step()
			d.step()
			for tick := 3; tick <= 6; tick++ {
				res := d.step()
				for side := range res.Fighters {
					if got := readsOf(res.Fighters[side]); got != [6]int{} {
						t.Errorf("tick %d: side %d reads %v, want nobody", tick, side, got)
					}
				}
			}
		})
	}
}

// withTagRule adds to states what data/tag.zss's Statedef -4 does in a fight of two (v1.0.0, data/tag.zss:225-236): in RoundState
// 2, a fighter whose P2 is nobody reads `p2, time <= 0 && p2, prevStateNo = p2, const(StateTagWaitingOutside)` as true (each read
// is undefined, which compares as 0, bytecode.go:1099-1112, 1525-1534, 1584-1593) and asserts noautoturn and nofacep2.
// The constant here is data.life, which the undefined P2 does not give either.
func withTagRule(states map[int]cns.StateDef) map[int]cns.StateDef {
	rule := cns.Controller{Type: "AssertSpecial", Triggers: []string{"RoundState = 2 && !IsHelper && (P2, Time) <= 0 && (P2, PrevStateNo) = (P2, Const(data.life))"},
		Parameters: map[string]string{"flag": "noautoturn", "flag2": "nofacep2"}}
	states[-4] = cns.StateDef{Number: -4, Controllers: []cns.Controller{rule}}
	return states
}

// A fighter with no enemy turns to the last P2 it had (shouldFaceP2, char.go:6534-6545: p2EnemyBackup), even
// though it is neutral now: P1 goes behind P2, which turns to it, in any round state. With the Statedef -4 of tag.zss, which
// v1.0.0 loads for every character, it does not in RoundState 2 (the recording probe-side, ticks 251-258, against 221-229).
func TestTick_AFighterWithNoEnemy_TurnsToTheLastP2ItHad(t *testing.T) {
	cases := []struct {
		name  string
		state int
		tag   bool
		want  match.Facing
	}{
		{"round state 2", 2, false, match.FacingRight},
		{"round state 3", 3, false, match.FacingRight},
		{"round state 2 with tag.zss", 2, true, match.FacingLeft},
		{"round state 3 with tag.zss", 3, true, match.FacingRight},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p1 := idleWith(changeSide("0", "Time = 1"), ctrlWith("PosSet", "Time = 2", map[string]string{"x": "60"}))
			p2 := idleWith()
			if c.tag {
				withTagRule(p1)
				withTagRule(p2)
			}
			d := newDuel(t, p1, p2)
			d.round = &RoundProgress{State: c.state}
			for range 4 {
				d.step()
			}
			if got := d.state.Fighters[match.SideP2].Facing; got != c.want {
				t.Errorf("P2 faces %v with P1 behind it, want %v", got, c.want)
			}
		})
	}
}

// A fighter that never had a P2 turns to nobody: p2EnemyBackup is no player (playerID of 0 finds none, system.go:1646-1654).
func TestTick_AFighterThatNeverHadAP2_TurnsToNobody(t *testing.T) {
	d := newDuel(t, idleWith(ctrlWith("PosSet", "Time = 2", map[string]string{"x": "60"})), idleWith())
	d.state.Fighters[match.SideP1].Side = -1
	d.state.Fighters[match.SideP2].Side = match.SideP2
	for range 5 {
		d.step()
	}
	if got := d.state.Fighters[match.SideP1].Facing; got != match.FacingLeft {
		t.Errorf("neutral P1 faces %v, want left: P2 is behind it and it turns to its enemy", got)
	}
	if got := d.state.Fighters[match.SideP2].Facing; got != match.FacingLeft {
		t.Errorf("P2 faces %v, want left: it has no enemy and never had one", got)
	}
}

// A fighter with no enemy steps the command list of every other player with its keys, as every fighter does
// (decision 086; commandUpdate, char.go:13236-13320, 13306-13312): here the list of P1 reads the "a" P2 presses.
func TestTick_AFighterWithNoEnemy_StepsItsCommandsAndThoseOfTheOtherPlayers(t *testing.T) {
	d := newDuel(t, idleWith(changeSide("0", "Time = 0")), idleWith())
	d.progs[match.SideP1].Commands = commandsOf(cmd.Command{Name: "mash", Input: "a"})
	d.progs[match.SideP2].Commands = commandsOf(cmd.Command{Name: "punch", Input: "a"})
	d.step()
	d.in[match.SideP2] = pressing("a")
	d.step()
	ctx := d.rts[match.SideP2].Context
	if !ctx.ActiveCommands["punch"] || !ctx.OtherCommands[match.SideP1]["mash"] {
		t.Errorf("P2 reads its own %v and P1's %v, want punch and mash active", ctx.ActiveCommands, ctx.OtherCommands[match.SideP1])
	}
}

// A helper whose player has no enemy acts, and reads nobody: a helper has its own P2 and stands on the field all the
// same (the turn of a char is not skipped for lack of one, char.go:14076-14090).
func TestTick_AHelperWithNoEnemy_ActsAndReadsNobody(t *testing.T) {
	counter := recordVar("1", "var(1) + 1")
	p1 := idleWith(ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "10, 0"}))
	p1[1000] = standing(1000, counter, recordVar("0", "P2Dist X + 1"))
	d := newDuel(t, p1, idleWith(changeSide("0", "Time = 2")))
	for range 4 {
		d.step()
	}
	helper := d.rts[match.SideP1].Helpers
	if len(helper) != 1 {
		t.Fatalf("P1 has %d helpers, want 1", len(helper))
	}
	vars := helper[0].Context.Vars
	if vars[1] != 4 {
		t.Errorf("the helper ran %d times in 4 ticks, want 4", vars[1])
	}
	if vars[0] != 1 {
		t.Errorf("the helper reads P2Dist X + 1 = %d with no enemy, want 1 (P2Dist X is undefined, read as 0)", vars[0])
	}
}

// In a team match, the fighters of a side whose only enemy becomes neutral have none left: they read nobody and act,
// while the neutral one has both for enemies.
func TestTickTeams_TheOnlyEnemyBecomesNeutral_LeavesTheTeamNoEnemy(t *testing.T) {
	teams := [2]match.Team{{Mode: match.TeamSimul, Size: 2}, {Mode: match.TeamSingle, Size: 1}}
	m := newTeamMatch(t, teams, map[int]teamSlot{
		0: {FighterProgram{}.WithStates(idleWith(enemyReads()...)), at(-100, match.FacingRight)},
		1: {FighterProgram{}.WithStates(idleWith(append(enemyReads(), changeSide("0", "Time = 1"))...)), at(30, match.FacingLeft)},
		2: {FighterProgram{}.WithStates(idleWith(enemyReads()...)), at(-50, match.FacingRight)},
	})
	for tick := 1; tick <= 4; tick++ {
		tickTeams(t, m, tick, noInput)
		if tick < 3 {
			continue
		}
		for _, slot := range []int{0, 2} {
			if got := readsOf(m.Runtimes[slot]); got != [6]int{} {
				t.Errorf("tick %d: slot %d reads %v, want nobody", tick, slot, got)
			}
		}
		if got := readsOf(m.Runtimes[1]); got[1] != 2 || got[3] != 1000 {
			t.Errorf("tick %d: the neutral slot 1 reads %v, want both others as enemies (NumEnemy 2, enemy(0) there)", tick, got)
		}
	}
}

// A fighter that puts the other back on the other team in its turn turns to it one tick after the other does: the recording
// probe-side, ticks 258-260 (P1 puts P2 back in tick 258; P2 turns in 259, P1 in 260). The Statedef -4 of tag.zss reads, in P1's
// turn, a P2 it does not have yet: it asserts noautoturn for the next tick's command update, which precedes the next -4.
func TestTick_AFighterThatPutsTheOtherBackOnItsTeam_TurnsToItATickAfterTheOtherOne(t *testing.T) {
	p1 := withTagRule(idleWith(
		recordVar("1", "(P2, ID)", "Time = 0"),
		ctrlWith("ModifyPlayer", "Time = 1", map[string]string{"redirectid": "var(1)", "teamside": "1"}),
		ctrlWith("PosSet", "Time = 2", map[string]string{"x": "60"}),
		ctrlWith("ModifyPlayer", "Time = 3", map[string]string{"redirectid": "var(1)", "teamside": "2"})))
	d := newDuel(t, p1, withTagRule(idleWith()))
	want := []struct{ p1, p2 match.Facing }{
		{match.FacingRight, match.FacingLeft}, {match.FacingRight, match.FacingLeft}, {match.FacingRight, match.FacingLeft},
		{match.FacingRight, match.FacingLeft}, {match.FacingRight, match.FacingRight}, {match.FacingLeft, match.FacingRight},
	}
	for tick, facings := range want {
		d.step()
		got := [2]match.Facing{d.state.Fighters[match.SideP1].Facing, d.state.Fighters[match.SideP2].Facing}
		if got != [2]match.Facing{facings.p1, facings.p2} {
			t.Errorf("tick %d: facings %v, want %v", tick+1, got, facings)
		}
	}
}

// A helper has the teamside it was made with (h.teamside = c.teamside, v1.0.0, char.go:6896), and its P2 is chosen with it: its
// player going to the other's side leaves the helper its enemy.
func TestTick_AHelperKeepsItsOwnTeamsideForItsP2(t *testing.T) {
	p1 := idleWith(
		ctrlWith("Helper", "Time = 0", map[string]string{"id": "5", "stateno": "1000", "pos": "10, 0"}),
		changeSide("2", "Time = 2"))
	p1[1000] = standing(1000, recordVar("0", "P2Dist X"))
	d := newDuel(t, p1, idleWith())
	for range 6 {
		d.step()
	}
	helpers := d.rts[match.SideP1].Helpers
	if len(helpers) != 1 {
		t.Fatalf("P1 has %d helpers, want 1", len(helpers))
	}
	if got := helpers[0].Context.Vars[0]; got == 0 {
		t.Error("the helper reads no P2 once its player is on the other team, want P2, its enemy by its own teamside")
	}
	if got := d.state.Fighters[match.SideP1].Side; got != match.SideP2 {
		t.Errorf("P1's side = %v, want it on the other team", got)
	}
}

// A change of teamside is seen in the same turn: ModifyPlayer clears the lists of enemies at once, and the next read of P2
// chooses again (enemyNearChanged, v1.0.0, bytecode.go:14639-14648, char.go:14254-14258). The fighter that changes its own
// side reads nobody, or its new enemy, in the controllers that follow.
func TestTick_AFighterThatChangesItsSideReadsItsNewEnemiesInTheSameTurn(t *testing.T) {
	cases := map[string]struct {
		startTogether bool
		wantRead      bool
	}{
		"goes to the side of its enemy": {startTogether: false, wantRead: false},
		"leaves the side of the other":  {startTogether: true, wantRead: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			p1 := idleWith(changeSide("2", "Time = 1"), recordVar("0", "P2Dist X", "Time = 1"))
			d := newDuel(t, p1, idleWith())
			if c.startTogether {
				d.state.Fighters[match.SideP2].Side = match.SideP1
			}
			for range 2 {
				d.step()
			}
			got := d.rts[match.SideP1].Context.Vars[0]
			if c.wantRead && got == 0 {
				t.Error("P1 reads no P2 after going to the other team, want its enemy (P2Dist X read in the same turn)")
			}
			if !c.wantRead && got != 0 {
				t.Errorf("P1 reads P2Dist X = %d after going to the side of P2, want nobody (0)", got)
			}
		})
	}
}

// The P2 of the P2 of a neutral fighter is nobody, not the fighter itself: isEnemyOf refuses a neutral teamside (v1.0.0,
// char.go:5184).
func TestTick_TheP2OfTheP2OfANeutralFighterIsNobody(t *testing.T) {
	d := newDuel(t, idleWith(recordVar("0", "(P2, P2Dist X) + 5")), idleWith())
	d.state.Fighters[match.SideP1].Side = -1
	d.step()
	d.step()
	if got := d.rts[match.SideP1].Context.Vars[0]; got != 5 {
		t.Errorf("(P2, P2Dist X) + 5 read by a neutral fighter = %d, want 5: its P2 has nobody for P2", got)
	}
}

// A fighter with no P2 that shows an animation of its opponent keeps the program it came from: the last P2 it had (the slot
// the animation came from is not kept).
func TestOpponentProgramSlot_WithNoP2IsTheLastOneItHad(t *testing.T) {
	ctx := &evaluator.Context{}
	ctx.Team = evaluator.TeamInfo{Slot: 0, Size: 1}
	if got := opponentProgramSlot(ctx, -1, lastP2{slot: 1, known: true}); got != 1 {
		t.Errorf("program slot with no P2 and a last one in slot 1 = %d, want 1", got)
	}
	if got := opponentProgramSlot(ctx, -1, lastP2{}); got != 0 {
		t.Errorf("program slot with no P2 and none before = %d, want its own, 0", got)
	}
	if got := opponentProgramSlot(ctx, 3, lastP2{slot: 1, known: true}); got != 3 {
		t.Errorf("program slot with a P2 in slot 3 = %d, want 3", got)
	}
}

// withTagRule copies the line of data/tag.zss: the file of the reference folder has it as written there.
func TestWithTagRule_IsTheLineOfTheReferenceTagFile(t *testing.T) {
	file, err := os.ReadFile(filepath.Join(referenceDir, "tag.zss"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"ignoreHitPause if roundState = 2 && !isHelper {",
		"p2, time <= 0 && p2, prevStateNo = p2, const(StateTagWaitingOutside)",
		"assertSpecial{flag: noAutoTurn; flag2: noFaceP2}",
	} {
		if !strings.Contains(string(file), line) {
			t.Errorf("testdata/reference/tag.zss has no %q, which withTagRule copies", line)
		}
	}
}
