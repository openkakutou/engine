package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// Every expected value below is worked out by hand from Ikemen GO's source
// (commit 54d4148a, ~/.cache/ikemen-go-ref/src), the line numbers in each
// test's comment.

// squadPlayer is the root player of slot in a 2v2 Simul match: slot&1 its
// side, named "N<number>", at x, facing right on side P1 and left on side P2.
func squadPlayer(slot int, x float64) Opponent {
	facing := match.FacingRight
	if slot&1 == 1 {
		facing = match.FacingLeft
	}
	return Opponent{
		Valid: true,
		FighterState: match.FighterState{
			Side: match.SideOfSlot(slot), Position: match.Position{X: x}, Facing: facing,
			Health: 1000 + slot, StateNo: 0,
		},
		Name: "N" + string(rune('1'+slot)),
		Team: TeamInfo{Slot: slot, Mode: match.TeamSimul, Size: 2, MemberNo: slot >> 1},
	}
}

// squad is the view slot self has of a 2v2 Simul match whose four players are
// at xs (by slot); its P2 is set by the test when it reads it.
func squad(self int, xs [4]float64) Context {
	players := make([]Opponent, match.MaxPlayers)
	for slot, x := range xs {
		players[slot] = squadPlayer(slot, x)
	}
	return Context{
		FighterState: players[self].FighterState,
		Players:      players,
		Team:         players[self].Team,
		Name:         players[self].Name,
	}
}

// onevone is a one-on-one match as Tick sees it: no Players, the opponent in
// P2; side is the fighter's own.
func onevone(side match.Side) Context {
	ctx := Context{FighterState: match.FighterState{Side: side}, Team: TeamInfo{Slot: int(side), Mode: match.TeamSingle, Size: 1}}
	ctx.P2 = Opponent{Valid: true, FighterState: match.FighterState{Side: 1 - side, Health: 400}, Name: "Foe"}
	return ctx
}

func checkTriggers(t *testing.T, ctx Context, want map[string]float64) {
	t.Helper()
	for expr, w := range want {
		if got := evalFloat(t, expr, ctx); got != w {
			t.Errorf("%s = %v, want %v", expr, got, w)
		}
	}
}

// char.go:6179-6184 NumPartner, 6002-6012 numEnemy, bytecode.go:2722-2736
// teammode and teamside, char.go:6423-6443 teamLeader and teamSize,
// bytecode.go:3883-3884 memberno, 3902-3903 playerno, char.go:6027-6040
// numPlayer.
func TestEval_TeamTriggers_In2v2Simul_ReadTheTeam(t *testing.T) {
	xs := [4]float64{0, 100, -50, 300}
	cases := []struct {
		self int
		want map[string]float64
	}{
		{0, map[string]float64{"numpartner": 1, "numenemy": 2, "teamside": 1, "teamsize": 2, "teamleader": 1, "memberno": 1, "playerno": 1, "numplayer": 4,
			"teammode = simul": 1, "teammode = single": 0, "teammode != simul": 0, "teammode = tag": 0, "standby": 0}},
		{1, map[string]float64{"numpartner": 1, "numenemy": 2, "teamside": 2, "teamsize": 2, "teamleader": 2, "memberno": 1, "playerno": 2}},
		{2, map[string]float64{"numpartner": 1, "teamside": 1, "teamleader": 1, "memberno": 2, "playerno": 3}},
		{3, map[string]float64{"teamside": 2, "teamleader": 2, "memberno": 2, "playerno": 4}},
	}
	for _, tc := range cases {
		checkTriggers(t, squad(tc.self, xs), tc.want)
	}
}

// bytecode.go:2722-2733 teammode on a Turns side, char.go:6423-6443: Turns
// has no partner on the field (NumPartner counts Simul and Tag only,
// char.go:6179-6184), TeamSize is the number of members, and the leader of a
// Single or Turns side is the fighter itself.
func TestEval_TeamTriggers_ByMode(t *testing.T) {
	cases := []struct {
		name string
		team TeamInfo
		side match.Side
		want map[string]float64
	}{
		{"Turns of 3", TeamInfo{Slot: 1, Mode: match.TeamTurns, Size: 3}, 1,
			map[string]float64{"numpartner": 0, "teamsize": 3, "teamleader": 2, "teammode = turns": 1, "teammode = single": 0, "memberno": 1}},
		{"Tag of 3", TeamInfo{Slot: 4, Mode: match.TeamTag, Size: 3, MemberNo: 2}, 0,
			map[string]float64{"numpartner": 2, "teamsize": 3, "teamleader": 1, "teammode = tag": 1, "memberno": 3, "playerno": 5}},
		{"Single", TeamInfo{Slot: 0, Mode: match.TeamSingle, Size: 1}, 0,
			map[string]float64{"numpartner": 0, "teamsize": 1, "teamleader": 1, "teammode = single": 1, "teammode != single": 0}},
		{"zero value reads one-on-one", TeamInfo{}, 0,
			map[string]float64{"numpartner": 0, "teamsize": 1, "teammode = single": 1, "playerno": 1, "memberno": 1}},
		// char.go:6179-6184, bytecode.go:2722-2733, char.go:6423-6443: a
		// neutral player (teamside -1, ModifyPlayer teamside = 0) has no
		// partner, reads single and leads itself.
		{"neutral player in a Simul slot", TeamInfo{Slot: 2, Mode: match.TeamSimul, Size: 2}, -1,
			map[string]float64{"numpartner": 0, "teamside": 0, "teammode = single": 1, "teammode = simul": 0, "teamleader": 3}},
	}
	for _, tc := range cases {
		ctx := Context{Team: tc.team}
		ctx.Side = tc.side
		for expr, w := range tc.want {
			if got := evalFloat(t, expr, ctx); got != w {
				t.Errorf("%s: %s = %v, want %v", tc.name, expr, got, w)
			}
		}
	}
}

// The one-on-one results are Ikemen GO's too: teamside 1 and 2, no partner,
// one enemy, player numbers 1 and 2 (bytecode.go:2735-2736, 3902-3903,
// char.go:6002-6012, 6179-6184, 6027-6040).
func TestEval_TeamTriggers_InOneOnOne_ReadSingle(t *testing.T) {
	checkTriggers(t, onevone(match.SideP1), map[string]float64{
		"numpartner": 0, "numenemy": 1, "teammode = single": 1, "teamside": 1, "teamsize": 1, "teamleader": 1,
		"memberno": 1, "playerno": 1, "numplayer": 2, "standby": 0, "id": 56,
	})
	checkTriggers(t, onevone(match.SideP2), map[string]float64{
		"numpartner": 0, "numenemy": 1, "teamside": 2, "teamleader": 2, "playerno": 2, "numplayer": 2, "id": 57,
		"enemy,playerno": 1, "p2,teamside": 1,
	})
	alone := Context{}
	checkTriggers(t, alone, map[string]float64{"numenemy": 0, "numplayer": 1})
}

// char.go:6027-6040: numPlayer counts every character, helpers included.
func TestEval_NumPlayer_CountsHelpersOfEveryPlayer(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Helpers = []Opponent{{Valid: true, IsHelper: true}, {Valid: true, IsHelper: true}}
	ctx.Players[1].Helpers = []Opponent{{Valid: true, IsHelper: true}}
	if got := evalFloat(t, "numplayer", ctx); got != 7 {
		t.Errorf("numplayer = %v, want 4 players + 3 helpers", got)
	}
	one := onevone(match.SideP1)
	one.Helpers = []Opponent{{Valid: true, IsHelper: true}}
	one.P2.Helpers = []Opponent{{Valid: true, IsHelper: true}, {Valid: true, IsHelper: true}}
	if got := evalFloat(t, "numplayer", one); got != 5 {
		t.Errorf("one-on-one numplayer = %v, want 2 players + 3 helpers", got)
	}
}

// char.go:6002-6012, 5506-5526: the enemies are the roots of another team
// that are not neutral; a knocked out one still counts, a partner never does.
func TestEval_NumEnemy_CountsKnockedOutEnemiesNotPartners(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Players[3].Health, ctx.Players[3].StateNo = 0, 5150
	if got := evalFloat(t, "numenemy", ctx); got != 2 {
		t.Errorf("numenemy with a knocked out enemy = %v, want 2", got)
	}
	ctx.Players[3].Side = -1 // neutral: not an enemy (char.go:5512)
	if got := evalFloat(t, "numenemy", ctx); got != 1 {
		t.Errorf("numenemy with a neutral player = %v, want 1", got)
	}
	// 1v2: a Single fighter against a pair sees both.
	single := squad(1, [4]float64{0, 100, -50, 300})
	single.Players[3].Valid = false
	if got := evalFloat(t, "numenemy", single); got != 2 {
		t.Errorf("numenemy of a lone fighter against two = %v, want 2", got)
	}
}

// system.go:1805-1813 playerNoExist over getCharRoot (1794-1803): the root of
// slot n-1 exists. system.go:1760-1790 playerIndex(Exist): the index runs
// over every character not destroyed. system.go:1752-1758 and 2235-2262:
// player ids go P1, P3, P5, P7, then P2, P4, P6, P8, from 56.
func TestEval_PlayerExistTriggers_In2v2(t *testing.T) {
	ctx := squad(1, [4]float64{0, 100, -50, 300})
	checkTriggers(t, ctx, map[string]float64{
		"playernoexist(1)": 1, "playernoexist(4)": 1, "playernoexist(5)": 0, "playernoexist(0)": 0,
		"playernoexist(-1)": 0, "playernoexist(9)": 0,
		"playerindexexist(0)": 1, "playerindexexist(3)": 1, "playerindexexist(4)": 0, "playerindexexist(-1)": 0,
		"playeridexist(56)": 1, "playeridexist(59)": 1, "playeridexist(60)": 0, "playeridexist(55)": 0,
		"id": 58,
	})
	checkTriggers(t, squad(2, [4]float64{0, 100, -50, 300}), map[string]float64{"id": 57})
	checkTriggers(t, squad(3, [4]float64{0, 100, -50, 300}), map[string]float64{"id": 59})
}

func TestEval_PlayerExistTriggers_InOneOnOne(t *testing.T) {
	ctx := onevone(match.SideP2)
	checkTriggers(t, ctx, map[string]float64{
		"playernoexist(1)": 1, "playernoexist(2)": 1, "playernoexist(3)": 0,
		"playerindexexist(0)": 1, "playerindexexist(1)": 1, "playerindexexist(2)": 0,
		"playeridexist(56)": 1, "playeridexist(57)": 1, "playeridexist(58)": 0,
	})
	ctx.Helpers = []Opponent{{Valid: true, IsHelper: true}}
	checkTriggers(t, ctx, map[string]float64{"playerindexexist(2)": 1, "playerindexexist(3)": 0})
}

// char.go:5384-5411 partner: n is clamped to 0 or more, the n-th root of the
// own player-number side skipping the fighter; not filtered by KO. bytecode.go
// :2314-2320 reads a missing one as undefined.
func TestEval_PartnerRedirection_PicksTheOtherMembersBySlot(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Players[2].StateNo, ctx.Players[2].Health = 5150, 0 // knocked out, still the partner
	checkTriggers(t, ctx, map[string]float64{
		"partner,playerno": 3, "partner(0),playerno": 3, "partner(-4),playerno": 3,
		"partner(1),playerno": 0, "partner(5),playerno": 0,
		"partner,stateno": 5150, "numpartner": 1,
		`partner,name = "N3"`: 1, `p3name = "N3"`: 1, `p3name != "N3"`: 0, `p5name = "N3"`: 0,
	})
	fromP3 := squad(2, [4]float64{0, 100, -50, 300})
	checkTriggers(t, fromP3, map[string]float64{"partner,playerno": 1, "partner(1),playerno": 0})
}

// char.go:5384-5411 with 4 per side: from member 1 (slot 2) partner(0) is
// slot 0, partner(1) is slot 4, partner(2) slot 6; from slot 0, partner(1) is
// slot 2.
func TestEval_PartnerRedirection_In4v4_SkipsTheFighterItself(t *testing.T) {
	ctx := squad(2, [4]float64{0, 100, -50, 300})
	for slot := 4; slot < 8; slot++ {
		ctx.Players[slot] = squadPlayer(slot, float64(slot))
	}
	checkTriggers(t, ctx, map[string]float64{
		"partner(0),playerno": 1, "partner(1),playerno": 5, "partner(2),playerno": 7, "partner(3),playerno": 0,
	})
	first := ctx
	first.Team, first.FighterState = ctx.Players[0].Team, ctx.Players[0].FighterState
	checkTriggers(t, first, map[string]float64{"partner(0),playerno": 3, "partner(1),playerno": 5, "partner(2),playerno": 7})
	checkTriggers(t, first, map[string]float64{`p3name = "N3"`: 1, `p5name = "N5"`: 1, `p7name = "N7"`: 1})
}

// A one-on-one fighter has no partner (partner(0) is slot 2, empty).
func TestEval_PartnerRedirection_InOneOnOne_IsUndefined(t *testing.T) {
	checkTriggers(t, onevone(match.SideP1), map[string]float64{"partner,life": 0, "partner,playerno": 0, `p3name = "x"`: 0, `p5name != "x"`: 1})
}

// char.go:5428-5449 enemy(n): the n-th enemy in player-number order, a
// negative n is none.
func TestEval_EnemyRedirection_WalksTheEnemiesByPlayerNumber(t *testing.T) {
	ctx := squad(1, [4]float64{-100, 100, 60, 300}) // P2 faces left at 100: P3 is 40 away, P1 200
	checkTriggers(t, ctx, map[string]float64{
		"enemy,playerno": 1, "enemy(0),playerno": 1, "enemy(1),playerno": 3, "enemy(2),playerno": 0, "enemy(-1),playerno": 0,
	})
}

// char.go:5451-5462 and 15015-15080 with p2list false, 3973-4040: the enemies
// sorted by their distance along the facing, no penalty behind, dead or
// alive.
func TestEval_EnemyNearRedirection_SortsByDistance(t *testing.T) {
	ctx := squad(1, [4]float64{-100, 100, 60, 300})
	ctx.Players[2].Health, ctx.Players[2].StateNo = 0, 5150 // a knocked out enemy is still near
	checkTriggers(t, ctx, map[string]float64{
		"enemynear,playerno": 3, "enemynear(0),playerno": 3, "enemynear(1),playerno": 1, "enemynear(2),playerno": 0, "enemynear(-1),playerno": 0,
	})
	// Behind counts as far as in front without the 30 penalty: P1 at 20
	// behind is nearer than P3 at 40 ahead.
	behind := squad(0, [4]float64{0, -20, 40, 300}) // slot 1 behind at -20, slot 3 ahead at 300
	behind.Players[3].Position.X = 40
	checkTriggers(t, behind, map[string]float64{"enemynear(0),playerno": 2, "enemynear(1),playerno": 4})
}

// Ties go to the lower player id (char.go:4036-4040): P2 before P4.
func TestEval_EnemyNearRedirection_TiesGoToTheLowerPlayerNumber(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 100})
	checkTriggers(t, ctx, map[string]float64{"enemynear(0),playerno": 2, "enemynear(1),playerno": 4})
}

// char.go:15040-15050 and 3973-4000 with p2list: an enemy behind counts 30
// farther and a knocked out one is left out; bytecode.go:3115-3150 p4name,
// p6name and p8name are the 2nd, 3rd and 4th of that list.
func TestEval_P4Name_IsTheSecondEnemyOfTheP2List(t *testing.T) {
	// P1 at 0 facing right: P2 behind at -20 (50 with the penalty), P4 ahead at 40.
	ctx := squad(0, [4]float64{0, -20, -50, 40})
	checkTriggers(t, ctx, map[string]float64{`p4name = "N2"`: 1, `p4name = "N4"`: 0, `p6name = "N2"`: 0, `p8name != "N2"`: 1})
	// enemyNear without the penalty has P2 first: the two lists differ.
	checkTriggers(t, ctx, map[string]float64{"enemynear(0),playerno": 2})
	ctx.Players[3].StateNo = 5150
	checkTriggers(t, ctx, map[string]float64{`p4name = "N2"`: 0})
}

// system.go:1794-1800 getCharRoot: player(n) is the root of slot n-1, nil if
// there is none; char.go:5496-5503.
func TestEval_PlayerRedirection_ReadsTheRootOfThatNumber(t *testing.T) {
	ctx := squad(2, [4]float64{0, 100, -50, 300})
	ctx.Health = 777 // the fighter itself is read live, not from its snapshot
	checkTriggers(t, ctx, map[string]float64{
		"player(1),playerno": 1, "player(2),playerno": 2, "player(3),life": 777, "player(4),playerno": 4,
		"player(5),life": 0, "player(0),life": 0, "player(-2),life": 0, "player(9),life": 0,
	})
}

// system.go:1732-1749 playerID over the ids of initPlayerID (2235-2262).
func TestEval_PlayerIDRedirection_UsesTheIdsOfTheStartOrder(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	checkTriggers(t, ctx, map[string]float64{
		"playerid(56),playerno": 1, "playerid(57),playerno": 3, "playerid(58),playerno": 2, "playerid(59),playerno": 4,
		"playerid(60),playerno": 0, "playerid(-1),playerno": 0,
	})
}

// system.go:1760-1780 playerIndex: the index-th live character in creation
// order, the players first.
// shortcut under test: the helpers come after the players grouped by player,
// not in their global creation order.
func TestEval_PlayerIndexRedirection_ListsPlayersThenHelpers(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Helpers = []Opponent{{Valid: true, IsHelper: true, Name: "own helper"}}
	ctx.Players[1].Helpers = []Opponent{{Valid: true, IsHelper: true, Name: "foe helper"}}
	checkTriggers(t, ctx, map[string]float64{
		"playerindex(0),playerno": 1, "playerindex(3),playerno": 4, "playerindex(-1),playerno": 0, "playerindex(6),playerno": 0,
		`playerindex(4),name = "own helper"`: 1, `playerindex(5),name = "foe helper"`: 1,
	})
	one := onevone(match.SideP2)
	// One-on-one, P2's seat: the index 0 is the opponent (slot 0), 1 itself.
	one.P2.Team.Slot = 0
	checkTriggers(t, one, map[string]float64{"playerindex(0),playerno": 1, "playerindex(1),playerno": 2, "playerindex(2),life": 0})
}

// A helper redirects from its root's seat: its partners are its root's
// (char.go:5384-5411 reads c.playerNo, a helper's is its root's).
func TestEval_PartnerRedirection_FromAHelper_IsItsRootsPartner(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.IsHelper = true
	checkTriggers(t, ctx, map[string]float64{"partner,playerno": 3, "numpartner": 1, "playerno": 1})
}

// A redirected fighter reads the team triggers with its own place: the
// partner of my partner is me.
func TestEval_RedirectedFighter_ReadsItsOwnTeamPlace(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	checkTriggers(t, ctx, map[string]float64{
		"partner,partner,playerno": 1, "partner,numpartner": 1, "enemy,teamside": 2, "enemy,numenemy": 2, "partner,memberno": 2,
		`enemy,partner,name = "N4"`: 1,
	})
}

func TestEval_TeamTriggersAndRedirections_AllocateNothing(t *testing.T) {
	ctx := squad(2, [4]float64{0, 100, -50, 300})
	ctx.P2 = ctx.Players[1]
	exprs := []string{"numpartner", "numenemy", "numplayer", "teamsize", "playerno", "teammode = simul", "partner,life", "enemy(1),life",
		"enemynear(1),life", "player(2),life", "playerid(59),life", "playerindex(1),life", "playernoexist(3)", "playeridexist(57)"}
	parsed := make([]*Expression, len(exprs))
	for i, expr := range exprs {
		e, err := Parse(expr)
		if err != nil {
			t.Fatalf("Parse(%q): %v", expr, err)
		}
		parsed[i] = e
	}
	allocs := testing.AllocsPerRun(100, func() {
		for _, e := range parsed {
			if _, err := e.EvalMut(&ctx); err != nil {
				t.Fatal(err)
			}
		}
	})
	if allocs != 0 {
		t.Errorf("evaluating the team triggers allocated %v times, want 0", allocs)
	}
}

// char.go:6211-6224 numTarget and 10387-10404 getTarget: the targets are the
// enemies the fighter hit, not the P2; the fighter's target here is the enemy
// of its Targets, which is not its P2 when it hit the farther one.
func TestEval_TargetTriggers_FollowTheTargetSlotNotTheP2(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.P2 = ctx.Players[1]
	ctx.Targets = []TargetRef{{Slot: 3}}
	ctx.Players[3].MoveType = 'H'
	ctx.Players[3].GetHit = GetHit{Active: true, HitID: 4, HitTime: 6}
	checkTriggers(t, ctx, map[string]float64{
		"numtarget": 1, "numtarget(-1)": 1, "numtarget(4)": 1, "numtarget(5)": 0,
		"target,playerno": 4, "target,getHitVar(hittime)": 6, "p2,playerno": 2,
	})
	ctx.Targets = nil
	checkTriggers(t, ctx, map[string]float64{"numtarget": 0, "target,playerno": 0})
	ctx.Players[1].MoveType = 'H' // the P2 is hit, but it is not the target
	checkTriggers(t, ctx, map[string]float64{"numtarget": 0})
}

// The life max of the match (system.go:4342-4398) is what LifeMax reads; the
// character's [Data] life only when the engine gives none.
func TestEval_LifeMax_IsTheMatchesWhenSetElseTheCharactersDataLife(t *testing.T) {
	ctx := Context{}
	if got := evalFloat(t, "lifemax", ctx); got != 1000 {
		t.Errorf("lifemax without a life max = %v, want the default [Data] life 1000", got)
	}
	ctx.LifeMax = 750
	if got := evalFloat(t, "lifemax", ctx); got != 750 {
		t.Errorf("lifemax = %v, want 750", got)
	}
}

func TestEval_StandbyPlayer_ReadsStandbyAndNoCtrlAndIsNoEnemy(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Ctrl = true
	checkTriggers(t, ctx, map[string]float64{"standby": 0, "ctrl": 1, "numenemy": 2})
	ctx.Standby = true
	ctx.Players[1].Standby = true
	checkTriggers(t, ctx, map[string]float64{"standby": 1, "ctrl": 0, "numenemy": 1, "enemy(0),playerno": 4, "enemynear(0),playerno": 4, "p3name = \"N3\"": 1})
}

func TestEval_TeamLeader_FollowsTheSidesLeaderMember(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 300})
	ctx.Team.Leader = 1
	checkTriggers(t, ctx, map[string]float64{"teamleader": 3})
	ctx = squad(1, [4]float64{0, 100, -50, 300})
	ctx.Team.Leader = 1
	checkTriggers(t, ctx, map[string]float64{"teamleader": 4})
}

// char.go:5952-5957, 6597-6602: win() and lose() read the player number's
// side (playerNo&1), not the team ModifyPlayer teamside gave the fighter, and
// are false for a neutral fighter (teamside -1).
func TestEval_WinAndLose_ReadThePlayerNumbersSideAndAreFalseWhenNeutral(t *testing.T) {
	end := RoundEnd{Decided: true, Winner: match.SideP1, KO: true, Perfect: true}
	cases := []struct {
		name string
		side match.Side
		slot int
		want map[string]float64
	}{
		{"P1 moved to team 2 still wins", match.SideP2, 0, map[string]float64{"win": 1, "winko": 1, "winperfect": 1, "lose": 0}},
		{"P2 moved to team 1 still loses", match.SideP1, 1, map[string]float64{"win": 0, "lose": 1, "loseko": 1}},
		{"P1 neutral", -1, 0, map[string]float64{"win": 0, "winko": 0, "winperfect": 0, "lose": 0, "loseko": 0}},
		{"P2 neutral", -1, 1, map[string]float64{"win": 0, "lose": 0, "loseko": 0, "losetime": 0}},
		{"P4 on team 2 loses when P1 wins", match.SideP2, 3, map[string]float64{"win": 0, "lose": 1}},
	}
	for _, c := range cases {
		ctx := Context{RoundEnd: end}
		ctx.Side, ctx.Team.Slot = c.side, c.slot
		for expr, want := range c.want {
			if got := evalFloat(t, expr, ctx); got != want {
				t.Errorf("%s: %s = %v, want %v", c.name, expr, got, want)
			}
		}
	}
}

// system.go:3555-3564, 3598-3599: WinPerfect is the engine's per-team flag,
// not the reader's own life.
func TestEval_WinPerfect_ReadsTheTeamFlagNotTheReadersLife(t *testing.T) {
	ctx := Context{RoundEnd: RoundEnd{Decided: true, Winner: match.SideP1, KO: true}}
	ctx.Health = 1000
	if got := evalFloat(t, "winperfect", ctx); got != 0 {
		t.Errorf("winperfect with a full life but the team not perfect = %v, want 0", got)
	}
	ctx.RoundEnd.Perfect = true
	ctx.Health = 10
	if got := evalFloat(t, "winperfect", ctx); got != 1 {
		t.Errorf("winperfect with the team perfect = %v, want 1", got)
	}
}

// char.go (LifeMax through a redirection reads the redirected player): the
// life max of a P2, an enemy or a partner is its own, not its [Data] life.
func TestEval_LifeMax_ThroughARedirectionIsTheRedirectedPlayersOwn(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 150})
	ctx.LifeMax = 1200
	ctx.Players[1].LifeMax = 800
	ctx.Players[2].LifeMax = 600
	ctx.P2 = ctx.Players[1]
	checkTriggers(t, ctx, map[string]float64{
		"lifemax": 1200, "p2,lifemax": 800, "enemy,lifemax": 800, "partner,lifemax": 600,
	})
}

// bytecode.go:2314-2327, 3107-3114: a name compared through a redirection
// reads the redirected player's name, case-insensitively; a redirection that
// finds no player pushes undefined, which is neither equal nor unequal.
func TestEval_NameComparison_ThroughPartnerAndEnemyRedirections(t *testing.T) {
	ctx := squad(0, [4]float64{0, 100, -50, 150})
	checkTriggers(t, ctx, map[string]float64{
		`partner,Name = "N3"`:      1,
		`partner,Name = "n3"`:      1,
		`partner,Name != "N3"`:     0,
		`partner,Name = "N2"`:      0,
		`partner,Name != "N2"`:     1,
		`"N4" = enemy(1),Name`:     1,
		`enemy(1),Name = "N2"`:     0,
		`enemy(1),Name != "N2"`:    1,
		`enemy,Name = "N2"`:        1,
		`partner(1),Name = "N3"`:   0,
		`partner(1),Name != "N3"`:  0,
		`enemy(2),Name = "N4"`:     0,
		`enemy(2),Name != "N4"`:    0,
		`partner(3),Name != "N3"`:  0,
		`playerid(9999),Name = ""`: 0,
	})
}

// IDBefore: the player ids run P1, P3, P5, P7, then P2, P4, P6, P8
// (initPlayerID, system.go:2235-2262).
func TestIDBefore_OverTheEightSlots_FollowsIkemenPlayerIDs(t *testing.T) {
	ids := []int{0, 2, 4, 6, 1, 3, 5, 7}
	for i, a := range ids {
		for j, b := range ids {
			if got, want := IDBefore(JoinOrder{}, a, b), i < j; got != want {
				t.Errorf("IDBefore(%d, %d) = %v, want %v", a, b, got, want)
			}
		}
	}
}

func TestIDBefore_EqualOrOutOfRangeSlots_NoneComesBeforeAnother(t *testing.T) {
	cases := []struct{ a, b int }{{3, 3}, {0, 0}, {-1, 2}, {8, 0}, {8, 8}, {-1, -1}}
	for _, c := range cases {
		if IDBefore(JoinOrder{}, c.a, c.b) {
			t.Errorf("IDBefore(%d, %d) = true, want false", c.a, c.b)
		}
	}
}

// A slot outside the table has no id: a real slot is before it.
func TestIDBefore_AgainstASlotOutsideTheTable_TheRealSlotComesFirst(t *testing.T) {
	for _, c := range []struct{ a, b int }{{2, -1}, {0, 8}} {
		if !IDBefore(JoinOrder{}, c.a, c.b) {
			t.Errorf("IDBefore(%d, %d) = false, want true", c.a, c.b)
		}
	}
}

// char.go:6376-6382 (v1.0.0): WinClutch, WinSpecial and WinHyper are true for the winner alone.
func TestEval_WinClutchSpecialAndHyper_AreTheWinnersAlone(t *testing.T) {
	for name, end := range map[string]RoundEnd{
		"winclutch":  {Decided: true, Winner: match.SideP1, Clutch: true},
		"winspecial": {Decided: true, Winner: match.SideP1, Special: true},
		"winhyper":   {Decided: true, Winner: match.SideP1, Hyper: true},
	} {
		winner, loser := Context{RoundEnd: end}, Context{RoundEnd: end}
		loser.Team.Slot, loser.Side = 1, match.SideP2
		if evalFloat(t, name, winner) != 1 || evalFloat(t, name, loser) != 0 {
			t.Errorf("%s: winner %v, loser %v, want 1 and 0", name, evalFloat(t, name, winner), evalFloat(t, name, loser))
		}
		if got := evalFloat(t, name, Context{RoundEnd: RoundEnd{Decided: true, Winner: match.SideP1}}); got != 0 {
			t.Errorf("%s of a plain win = %v, want 0", name, got)
		}
	}
}

// A member that joins a Turns side takes an id above every other, whatever its side (v1.0.0, system.go:2163-2212;
// the match drill-turns).
func TestIDBefore_AMemberThatJoinedComesLast(t *testing.T) {
	joined := JoinOrder{0: 1}
	if IDBefore(joined, 0, 1) || !IDBefore(joined, 1, 0) {
		t.Error("the one that joined comes before the one that stayed")
	}
	joined[1] = 2
	if !IDBefore(joined, 0, 1) {
		t.Error("the last to join comes first")
	}
	both := uint8(3)
	for slot, want := range map[int]int{0: firstPlayerID + 2, 1: firstPlayerID + 3} {
		if got := idOf(slot, both, joined); got != want {
			t.Errorf("id of slot %d: %d, want %d", slot, got, want)
		}
		if got, ok := slotOfID(want, both, joined); !ok || got != slot {
			t.Errorf("slot of id %d: %d, %v, want %d", want, got, ok, slot)
		}
	}
}
