package evaluator

import (
	"errors"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// Expected values are worked out by hand from Ikemen GO's char.go (commit
// 54d4148a): rdDistX/distX 9200-9330, bodyDistX 9244-9276, p2BodyDistX/Y
// 9354-9374, and the engine's own convention that Position.Y is up where the
// content's Y is down (Pos Y = -Position.Y).

// sizeConsts is a [Size] with distinct ground and air widths so that a test
// can tell which one a body distance used.
func sizeConsts(t *testing.T) *Constants {
	t.Helper()
	c, err := ParseConstants(strings.NewReader("[Size]\nground.front = 20\nground.back = 10\nair.front = 7\nair.back = 5\n"))
	if err != nil {
		t.Fatalf("ParseConstants: %v", err)
	}
	return c
}

// duel is a fighter at selfX facing selfFacing against an opponent at oppX
// facing oppFacing, both standing, with sizeConsts for both.
func duel(t *testing.T, selfX float64, selfFacing match.Facing, oppX float64, oppFacing match.Facing) Context {
	t.Helper()
	c := sizeConsts(t)
	return Context{
		FighterState: match.FighterState{Position: match.Position{X: selfX}, Facing: selfFacing},
		StateType:    'S',
		Consts:       c,
		P2: Opponent{
			Valid:        true,
			FighterState: match.FighterState{Position: match.Position{X: oppX}, Facing: oppFacing},
			StateType:    'S',
			Consts:       c,
		},
	}
}

func TestEval_P2Dist_IsTheOpponentOffsetInTheFightersFacing(t *testing.T) {
	cases := []struct {
		name string
		ctx  Context
		expr string
		want float64
	}{
		{"X, facing right, opponent ahead", duel(t, -70, match.FacingRight, 50, match.FacingLeft), "P2Dist X", 120},
		{"X, facing left, opponent ahead", duel(t, 100, match.FacingLeft, 40, match.FacingRight), "P2Dist X", 60},
		{"X, facing right, opponent behind", duel(t, 10, match.FacingRight, -5, match.FacingRight), "P2Dist X", -15},
		{"X below Ikemen's 0.0001 snap reads 0", duel(t, 0, match.FacingRight, 0.00005, match.FacingLeft), "P2Dist X", 0},
	}
	for _, tc := range cases {
		if got := evalFloat(t, tc.expr, tc.ctx); got != tc.want {
			t.Errorf("%s: %s = %v, want %v", tc.name, tc.expr, got, tc.want)
		}
	}
}

func TestEval_P2DistY_FollowsTheContentsYAxisPointingDown(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.Position.Y = 30 // the opponent is 30 above the ground: content Y -30
	if got := evalFloat(t, "P2Dist Y", ctx); got != -30 {
		t.Errorf("P2Dist Y = %v, want -30", got)
	}
	ctx.Position.Y = 50 // both airborne: self at content Y -50, opponent at -30
	if got := evalFloat(t, "P2Dist Y", ctx); got != 20 {
		t.Errorf("P2Dist Y with both in the air = %v, want 20 (-30 - -50)", got)
	}
}

func TestEval_P2BodyDistX_IsTheGapBetweenSizeBoxesLikeIkemenGO(t *testing.T) {
	cases := []struct {
		name string
		ctx  Context
		want float64
	}{
		// dist 60, my front edge at -50, their front edge (they face me) at -26 +... see below.
		{"facing each other, gap between the two fronts", duel(t, -70, match.FacingRight, -10, match.FacingLeft), 60 - 20 - 20},
		// Same facing, opponent ahead: their back edge (100-10) against my front (20): 70.
		{"opponent ahead, same facing, uses its back width", duel(t, 0, match.FacingRight, 100, match.FacingRight), 70},
		{"mirrored: facing left, opponent ahead, same facing", duel(t, 0, match.FacingLeft, -100, match.FacingLeft), 70},
		// Opponent behind and facing the same way: Ikemen GO's front-width branch.
		{"opponent behind, same facing", duel(t, -70, match.FacingRight, -100, match.FacingRight), -30 - 20 + 20},
	}
	for _, tc := range cases {
		if got := evalFloat(t, "P2BodyDist X", tc.ctx); got != tc.want {
			t.Errorf("%s: P2BodyDist X = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The size box a Width controller widens (setWidth, v1.0.0, char.go:7786-7794)
// is the one bodyDistX reads (getAnySizeBox, char.go:9021-9052): recorded in two computers of
// Kung Fu Man at tick 915, where the opponent in state 1110 (Width value =
// 5,0) put the gap under the 40 his attacker's HitDef asks for.
func TestEval_P2BodyDistX_ReadsTheWidthsWidenedByWidthControllers(t *testing.T) {
	own := duel(t, -70, match.FacingRight, -10, match.FacingLeft)
	own.Body.Width = [2]float64{5, 0}
	opponentFront := duel(t, -70, match.FacingRight, -10, match.FacingLeft)
	opponentFront.P2.Body.Width = [2]float64{3, 0}
	opponentBack := duel(t, 0, match.FacingRight, 100, match.FacingRight)
	opponentBack.P2.Body.Width = [2]float64{0, 4}
	cases := []struct {
		name string
		ctx  Context
		want float64
	}{
		{"its own front is widened", own, 60 - 25 - 20},
		{"the opponent's front is widened", opponentFront, 60 - 20 - 23},
		{"the opponent's back is widened", opponentBack, 100 - 14 - 20},
	}
	for _, tc := range cases {
		if got := evalFloat(t, "P2BodyDist X", tc.ctx); got != tc.want {
			t.Errorf("%s: P2BodyDist X = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestEval_P2BodyDistX_AirborneOpponentUsesItsAirWidths(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 100, match.FacingRight)
	ctx.P2.Body.StateType = 'A'
	// Their back edge is air.back = 5 wide: 100 - 20 (my front) - 5.
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 75 {
		t.Errorf("P2BodyDist X against an airborne opponent = %v, want 75", got)
	}
	// And mine: an airborne fighter's front is air.front = 7.
	ctx.Body.StateType = 'A'
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 100-7-5 {
		t.Errorf("P2BodyDist X with both airborne = %v, want 88", got)
	}
}

func TestEval_P2BodyDistY_IsP2DistYForAMugenCharacter(t *testing.T) {
	// Ikemen GO's p2BodyDistY returns rdDistY unless the character is an
	// Ikemen GO one (char.go:9366-9372); kfm declares mugenversion 1.0.
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.Position.Y = 30
	if got := evalFloat(t, "P2BodyDist Y", ctx); got != -30 {
		t.Errorf("P2BodyDist Y = %v, want -30", got)
	}
}

func TestEval_P2Triggers_ReadTheOpponentSnapshot(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.StateNo = 5000
	ctx.P2.Health = 640
	ctx.P2.StateType = 'C'
	ctx.P2.MoveType = 'H'
	for expr, want := range map[string]float64{
		"P2StateNo = 5000":                   1,
		"P2StateNo":                          5000,
		"P2Life":                             640,
		"P2StateType = C":                    1,
		"P2StateType != S":                   1,
		"P2StateType = A":                    0,
		"P2MoveType = H":                     1,
		"P2MoveType = I":                     0,
		"P2MoveType != A":                    1,
		"NumEnemy":                           1,
		"P2Life > 600":                       1,
		"P2StateNo = 5000 && P2MoveType = H": 1,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestEval_P2Triggers_WithoutAnOpponent_ReadZeroLikeIkemenUndefined(t *testing.T) {
	// No opponent: Ikemen GO's p2() is nil and its triggers undefined
	// (char.go:9318-9321), which reads 0 in a comparison.
	var ctx Context
	for _, expr := range []string{"P2Dist X", "P2Dist Y", "P2BodyDist X", "P2BodyDist Y", "P2StateNo", "P2Life", "NumEnemy", "p2,life", "p2,time", "NumTarget"} {
		if got := evalFloat(t, expr, ctx); got != 0 {
			t.Errorf("%s with no opponent = %v, want 0", expr, got)
		}
	}
}

func TestEval_Redirections_ReadTheOpponent(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.Time = 7
	ctx.P2.Anim = 5120
	ctx.P2.Health = 300
	ctx.P2.Velocity = match.Velocity{X: 2, Y: 4} // up 4: content Vel Y -4
	ctx.P2.Facing = match.FacingLeft
	ctx.P2.GetHit = GetHit{Active: true, HitTime: 9}
	ctx.P2.Ctrl = true
	for expr, want := range map[string]float64{
		"p2,time":                     7,
		"p2, time > 1":                1,
		"P2,Anim":                     5120,
		"p2,anim = 5120":              1,
		"enemy,life":                  300,
		"enemy(0),life":               300,
		"enemyNear,life":              300,
		"enemyNear(0), life":          300,
		"p2,getHitVar(hittime)":       9,
		"p2,ctrl":                     1,
		"!p2,ctrl":                    0,
		"p2,facing":                   -1,
		"p2,vel y":                    -4,
		"p2,vel y*.5":                 -2,
		"p2,vel x":                    -2, // forward for a left-facing opponent is world -X
		"p2,alive":                    1,
		"p2,statetype = S":            1,
		"p2,movetype != H":            1,
		"p2,const(size.ground.front)": 20,
		"ifelse(p2,life < 400, 5, 6)": 5,
		"enemy(1),life":               0, // there is no second enemy: undefined, 0
		"enemyNear(1),life":           0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestEval_Redirection_OfAnUnknownTrigger_IsAnUnknownTrigger(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	for _, expr := range []string{"p2,noSuchTrigger", "p2,noSuchFunction(1)"} {
		e, err := Parse(expr)
		if err != nil {
			t.Fatalf("Parse(%q): %v", expr, err)
		}
		_, err = e.Eval(ctx)
		var unknown *UnknownTriggerError
		if !errors.As(err, &unknown) {
			t.Errorf("Eval(%q) error = %v, want an UnknownTriggerError", expr, err)
		}
	}
}

func TestEval_NumTarget_CountsTheOpponentWhileItIsHitByTheFighter(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	if got := evalFloat(t, "NumTarget", ctx); got != 0 {
		t.Errorf("NumTarget before any hit = %v, want 0", got)
	}
	ctx.Targets = []TargetRef{{Slot: 1}}
	ctx.P2.MoveType = 'H'
	ctx.P2.GetHit = GetHit{Active: true, HitID: 4}
	for expr, want := range map[string]float64{"NumTarget": 1, "NumTarget(-1)": 1, "NumTarget(4)": 1, "NumTarget(5)": 0, "target,getHitVar(hittime)": 0, "p2,getHitVar(hitshaketime)": 0} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
	ctx.P2.MoveType = 'I' // recovered in this tick: a target until the engine drops it (char.go:12977)
	if got := evalFloat(t, "NumTarget", ctx); got != 1 {
		t.Errorf("NumTarget in the tick the opponent left its hit state = %v, want 1", got)
	}
}

func TestEval_TargetRedirection_ReadsTheHitOpponent(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.Targets = []TargetRef{{Slot: 1}}
	ctx.P2.MoveType = 'H'
	ctx.P2.GetHit = GetHit{Active: true, HitTime: 6}
	if got := evalFloat(t, "target,getHitVar(hittime)", ctx); got != 6 {
		t.Errorf("target,getHitVar(hittime) = %v, want 6", got)
	}
	ctx.Targets = nil
	if got := evalFloat(t, "target,getHitVar(hittime)", ctx); got != 0 {
		t.Errorf("target,getHitVar(hittime) without a target = %v, want 0 (undefined)", got)
	}
}

func TestEval_P2DistWithAZAxis_IsAnError(t *testing.T) {
	e, err := Parse("P2Dist Z")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Eval(duel(t, 0, match.FacingRight, 1, match.FacingLeft)); err == nil || !strings.Contains(err.Error(), "no depth") {
		t.Errorf("P2Dist Z error = %v, want the no-depth error", err)
	}
}

func TestTriggerNames_Redirection_NamesTheRedirectedTrigger(t *testing.T) {
	names, err := TriggerNames("p2,noSuchTrigger > 0 && p2BodyDist x < 3")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, n := range names {
		got[n.Name] = true
	}
	if !got["nosuchtrigger"] || !got["p2bodydist"] {
		t.Errorf("TriggerNames = %v, want it to hold nosuchtrigger and p2bodydist", names)
	}
	if IsKnownTrigger("nosuchtrigger", false) {
		t.Error("nosuchtrigger is reported known")
	}
	for _, name := range []string{"p2dist", "p2bodydist", "p2stateno", "p2movetype", "p2statetype", "p2life", "numenemy", "numtarget", "movecontact", "movehit", "moveguarded", "movereversed", "hitfall", "canrecover", "hitdefattr"} {
		if !IsKnownTrigger(name, name == "numtarget") && !IsKnownTrigger(name, false) {
			t.Errorf("IsKnownTrigger(%q) = false, want true", name)
		}
	}
}

func TestEval_OpponentAndContactTriggersWarmPath_AllocateNothing(t *testing.T) {
	ctx := duel(t, -70, match.FacingRight, -10, match.FacingLeft)
	ctx.MoveContactTime = 2
	exprs := []string{"P2Dist X", "P2BodyDist X", "p2,life", "p2,vel y*.5", "MoveContact", "NumTarget", "p2,hitDefAttr = SC,AT", "P2StateType = S", "GetHitVar(yvel)"}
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
		t.Errorf("evaluating the opponent and contact triggers allocated %v times, want 0", allocs)
	}
}

// A redirection reads the opponent's edge distances on the same screen
// (kfm_zss AI.zss reads p2,backEdgeBodyDist).
func TestEval_RedirectedEdgeDistances(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 50, match.FacingLeft)
	ctx.ScreenLeft, ctx.ScreenRight = -100, 200
	ctx.P2.ScreenLeft, ctx.P2.ScreenRight = -100, 200
	// P2 at 50 facing left: its back is the right edge, 150 away.
	if got := mustEval(t, "p2,BackEdgeBodyDist", ctx); got.Number != 150 {
		t.Errorf("p2,BackEdgeBodyDist = %v, want 150", got.Number)
	}
	if got := mustEval(t, "p2,FrontEdgeDist", ctx); got.Number != 150 {
		t.Errorf("p2,FrontEdgeDist = %v, want 150", got.Number)
	}
}

// A helper reads its parent and its root (char.go:5340-5382), and a player
// its helpers by id (char.go:5383-5410), through the snapshots the engine
// gives it; var(n) and fvar(n) read through them.
func TestEval_HelperRedirections_ReadParentRootAndHelpers(t *testing.T) {
	ctx := Context{IsHelper: true, HelperID: 7}
	ctx.Parent = Opponent{Valid: true, IsHelper: true, HelperID: 3}
	ctx.Parent.StateNo = 1100
	ctx.Root = Opponent{Valid: true}
	ctx.Root.StateNo = 1000
	ctx.Root.Vars[5] = 9
	ctx.Root.FVars[2] = 1.5
	ctx.Root.HitPauseTime = 3
	ctx.Round = 2
	h1 := Opponent{Valid: true, IsHelper: true, HelperID: 3}
	h1.StateNo = 1100
	h2 := Opponent{Valid: true, IsHelper: true, HelperID: 7}
	h2.StateNo = 1200
	ctx.Helpers = []Opponent{h1, h2}
	ctx.P2 = Opponent{Valid: true, Helpers: []Opponent{h1}}
	for expr, want := range map[string]float64{
		"parent,stateno": 1100, "root,stateno": 1000, "root,var(5)": 9, "root,fvar(2)": 1.5,
		"parent,ishelper": 1, "root,ishelper": 0, "root,hitpausetime": 3, "root,roundno": 2,
		"helper(7),stateno": 1200, "helper,stateno": 1100, "helper(9),stateno": 0,
		"helper(0),stateno": 1100, "helper(-1),stateno": 1100,
		"ishelper": 1, "ishelper(7)": 1, "ishelper(3)": 0, "ishelper(-1)": 0, // a MUGEN character (v1.0.0, char.go:5519-5526)
		"numhelper": 2, "numhelper(3)": 1, "numhelper(0)": 2, "numhelper(5)": 0,
		"enemynear,numhelper": 1, "p2,numhelper(7)": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// A player is no helper, and has no parent or root to redirect to: those
// read 0, as Ikemen GO's nil char.
func TestEval_APlayerHasNoParentOrRoot(t *testing.T) {
	ctx := Context{}
	for _, expr := range []string{"ishelper", "parent,stateno", "root,life", "numhelper"} {
		if got := evalFloat(t, expr, ctx); got != 0 {
			t.Errorf("%s = %v, want 0", expr, got)
		}
	}
}

// compiler.go:3396-3413, bytecode.go:1909-1923 and 3101-3114: the name
// triggers compare case-insensitively; a missing opponent or partner is
// neither equal nor unequal.
func TestEval_NameTriggers(t *testing.T) {
	ctx := Context{Name: "Kung Fu Man", AuthorName: "Elecbyte"}
	ctx.P2 = Opponent{Valid: true, Name: "Ryu", AuthorName: "Soy Sauce"}
	for expr, want := range map[string]float64{
		`name = "kung fu man"`: 1, `P1Name = "Kung Fu Man"`: 1, `name != "Ryu"`: 1,
		`p2name = "RYU"`: 1, `"ryu" = p2name`: 1, `p2name != "Ryu"`: 0,
		`authorname = "elecbyte"`: 1, `p3name = "Ryu"`: 0, `p4name != "Ryu"`: 1,
		`enemy,name = "ryu"`: 1, `enemy,authorname = "Soy Sauce"`: 1, `enemy(1),name = "Ryu"`: 0, `enemynear,name != "Ken"`: 1,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
	alone := Context{Name: "Kung Fu Man"}
	// A name that is not there equals no text and differs from all (bytecode.go:1931-1947).
	for expr, want := range map[string]float64{`p2name = "Ryu"`: 0, `p2name != "Ryu"`: 1} {
		if got := evalFloat(t, expr, alone); got != want {
			t.Errorf("without an opponent %s = %v, want %v", expr, got, want)
		}
	}
}

// kfm.cns state 1300: "Time = command = \"holdfwd\"" is Time compared to
// the command test (compiler.go:2197-2238).
func TestEval_CommandBindsItsOwnComparison(t *testing.T) {
	ctx := Context{ActiveCommands: map[string]bool{"holdfwd": true}}
	ctx.Time = 1
	if got := evalFloat(t, `Time = command = "holdfwd"`, ctx); got != 1 {
		t.Errorf("= %v, want 1 (Time 1 = holding forward)", got)
	}
	ctx.Time = 0
	if got := evalFloat(t, `Time = command != "holdfwd"`, ctx); got != 1 {
		t.Errorf("= %v, want 1 (Time 0 = not not-holding)", got)
	}
}

func TestEval_StateTimeIsTime(t *testing.T) {
	ctx := Context{}
	ctx.Time = 7
	if got := evalFloat(t, "statetime >= 7", ctx); got != 1 {
		t.Errorf("statetime >= 7 = %v, want 1", got)
	}
}

func TestEval_TeamSide(t *testing.T) {
	ctx := Context{}
	ctx.Side = 1
	ctx.P2 = Opponent{Valid: true}
	if got := evalFloat(t, "teamside", ctx); got != 2 {
		t.Errorf("P2 teamside = %v, want 2", got)
	}
	if got := evalFloat(t, "enemy,teamside", ctx); got != 1 {
		t.Errorf("enemy,teamside = %v, want 1", got)
	}
}

func TestEval_SurveyTriggers(t *testing.T) {
	ctx := Context{Round: 3, IsHelper: true}
	ctx.Time = 6
	ctx.Position.X, ctx.Position.Y = 10, 5
	ctx.Parent = Opponent{Valid: true}
	ctx.Parent.Position.X, ctx.Parent.Position.Y = 40, 0
	ctx.Root = Opponent{Valid: true}
	ctx.Root.Position.X = -20
	ctx.ScreenLeft = -100
	ctx.GameTime = 50
	ctx.ProjContact = ProjContact{Kind: ProjContactHit, ID: 1000, Time: 2}
	ctx.ProjectileIDs = []int{1000, 1000, 7}
	for expr, want := range map[string]float64{
		"roundsexisted": 2, "ishometeam": 1, "winko": 0, "lose": 0, "matchover": 0, "matchno": 1,
		"lifemax": 1000, "powermax": 3000, "gamewidth": 320, "gameheight": 240, "camerazoom": 1,
		"screenwidth": 320, "screenheight": 240,
		"teammode = single": 1, "teammode != single": 0, "teammode = simul": 0, "teammode = Turns": 0,
		"timemod = 2, 0": 1, "timemod = 4, 2": 1, "timemod = 4, 1": 0,
		"projhit1000 = 1": 0, "projhit1000 = 1, = 2": 1, "projhit1000 = 1, > 5": 0, "projhit1000 = 0, > 5": 1,
		"timemod = 4 > 1": 1, "projhit1000 = 1 > 1": 1, "projhit7 = 1 < 30": 1, "projhit7 = 1, < 30": 0,
		"projhit7 = 1, >= 0": 0, "projhittime(1000)": 2, "projhittime(7)": -1, "numprojid(1000)": 2,
		"parentdist x": 30, "parentdist y": 5, "rootdist x": -30, "screenpos x": 110, "screenpos y": 215,
		"partner,life": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

func TestEval_ConstantsStageVarAndPlayerIDExist(t *testing.T) {
	ctx := Context{P2: Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}}}
	for expr, want := range map[string]float64{
		"floor(pi * 1000)": 3141, "floor(e * 1000)": 2718,
		`stagevar(info.name) = "Training"`: 0, `stagevar(info.author) != "x"`: 1, "stagevar(camera.boundleft)": 0,
		"playeridexist(56)": 1, "playeridexist(57)": 1, "playeridexist(99)": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// char.go:5952-5957, 6597-6620: the win family reads the decided round.
func TestEval_RoundEndTriggers(t *testing.T) {
	ko := Context{RoundEnd: RoundEnd{Decided: true, Winner: 0, KO: true, Perfect: true}}
	ko.Health = 1000
	lost := ko
	lost.Side, lost.Team.Slot = 1, 1
	draw := Context{RoundEnd: RoundEnd{Decided: true, Draw: true}}
	fighting := Context{}
	cases := []struct {
		ctx  Context
		want map[string]float64
	}{
		{ko, map[string]float64{"win": 1, "winko": 1, "wintime": 0, "winperfect": 1, "lose": 0, "drawgame": 0}},
		{lost, map[string]float64{"win": 0, "lose": 1, "loseko": 1, "losetime": 0}},
		{draw, map[string]float64{"win": 0, "lose": 0, "drawgame": 1}},
		{fighting, map[string]float64{"win": 0, "lose": 0, "drawgame": 0, "matchover": 0}},
		{Context{RoundEnd: RoundEnd{Wins: [2]int{2, 1}}}, map[string]float64{"roundswon": 2}},
		{Context{RoundEnd: RoundEnd{Wins: [2]int{2, 1}}, FighterState: match.FighterState{Side: 1}, Team: TeamInfo{Slot: 3}}, map[string]float64{"roundswon": 1}},
		{Context{RoundEnd: RoundEnd{Wins: [2]int{2, 1}}, FighterState: match.FighterState{Side: -1}}, map[string]float64{"roundswon": 0}},
	}
	for i, c := range cases {
		for expr, want := range c.want {
			if got := evalFloat(t, expr, c.ctx); got != want {
				t.Errorf("case %d %s = %v, want %v", i, expr, got, want)
			}
		}
	}
}

// playerid(id) and player(n) name the fighter itself or its opponent.
func TestEval_PlayerRedirections(t *testing.T) {
	ctx := Context{}
	ctx.Health = 700
	ctx.P2 = Opponent{Valid: true}
	ctx.P2.Side, ctx.P2.Health = 1, 400
	for expr, want := range map[string]float64{
		"playerid(56),life": 700, "playerid(57),life": 400, "playerid(3),life": 0,
		"player(1),life": 700, "player(2),life": 400, "player(4),life": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// Polnareff: "root,p2movetype = H" compares on the root, which faces the
// same opponent.
func TestEval_RedirectedTypeComparison(t *testing.T) {
	ctx := Context{IsHelper: true}
	ctx.Root = Opponent{Valid: true, MoveType: 'A'}
	ctx.P2 = Opponent{Valid: true, MoveType: 'H'}
	for expr, want := range map[string]float64{
		"root,p2movetype = H": 1, "root,movetype = A": 1, "root,movetype != A": 0, "root,statetype = S": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// compiler.go:3043-3052: a malformed HitDefAttr comparison reads false.
func TestEval_HitDefAttrWithoutStateLettersIsFalse(t *testing.T) {
	ctx := Context{HitDefAttr: 0x7fffffff}
	for _, expr := range []string{"HitDefAttr = ,AT", "hitdefattr=,AT,AP || 0"} {
		if got := evalFloat(t, expr, ctx); got != 0 {
			t.Errorf("%s = %v, want 0", expr, got)
		}
	}
}

// v1.0.0, compiler.go:1243-1247: an id in parentheses is gibberish, read as the id 0, any projectile (Hope).
func TestEval_ProjHitWithAnIDInParenthesesIsOfAnyProjectile(t *testing.T) {
	ctx := Context{GameTime: 50, ProjContact: ProjContact{Kind: ProjContactHit, ID: 1201}}
	for expr, want := range map[string]float64{"projhit(1201) >= 1": 1, "projhit(7) = 1": 1, "projhit(1201) = 0": 0, "projguarded(1201) = 1": 0, "projcontact(5)": 0} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// Before Mugen 1.0 the distances are cut to a whole number toward zero: the
// recorded match of Aino (mugenversion 04,14,2002) has P2Dist X 196 and Y -81
// where the opponent stands 196.15 and 81.88 away (rdDistX, rdDistY,
// char.go:9318-9343; p2BodyDistX, char.go:9354-9366). An Ikemen GO character
// keeps the decimals (its rdDist* test) and so does one of Mugen 1.x.
func TestEval_P2Dist_IsCutToAWholeNumberBeforeMugen1(t *testing.T) {
	cases := []struct {
		name    string
		version [2]int
		ikemen  bool
		oppX    float64
		oppY    float64
		expr    string
		want    float64
	}{
		{"X ahead, WinMugen", [2]int{0, 5}, false, 196.15, 0, "P2Dist X", 196},
		{"X behind goes toward zero, not down", [2]int{0, 5}, false, -10.7, 0, "P2Dist X", -10},
		{"Y above, WinMugen", [2]int{0, 5}, false, 10, 81.88, "P2Dist Y", -81},
		{"X, Mugen 1.0", [2]int{1, 0}, false, 196.15, 0, "P2Dist X", 196.15},
		{"X, Mugen 1.1", [2]int{1, 1}, false, 196.15, 0, "P2Dist X", 196.15},
		{"X, Ikemen GO character without mugenversion", [2]int{0, 5}, true, 196.15, 0, "P2Dist X", 196.15},
		{"Y, Ikemen GO character without mugenversion", [2]int{0, 5}, true, 10, 81.88, "P2Dist Y", -81.88},
		{"P2BodyDist Y is P2Dist Y of a Mugen character", [2]int{0, 5}, false, 10, 81.88, "P2BodyDist Y", -81},
	}
	for _, tc := range cases {
		ctx := duel(t, 0, match.FacingRight, tc.oppX, match.FacingLeft)
		ctx.P2.Position.Y = tc.oppY
		ctx.MugenVersion, ctx.IkemenChar = tc.version, tc.ikemen
		want := float64(float32(tc.want)) // a float is a float32
		if got := evalFloat(t, tc.expr, ctx); got != want {
			t.Errorf("%s: %s = %v, want %v", tc.name, tc.expr, got, want)
		}
	}
}

// Ikemen GO holds positions and distances as float32: two fighters 28 apart
// that the engine's float64 leaves 27.9999999999997 apart are 28 apart there,
// and the cut to a whole number gives 28, not 27 (rdDistX, char.go:9318-9330;
// Aino pushed against the screen edge, seed 12 tick 496: P2Dist X 28).
func TestEval_P2Dist_IsCutOnTheFloat32DistanceBeforeMugen1(t *testing.T) {
	ctx := duel(t, 242.0000000000003, match.FacingRight, 270, match.FacingLeft)
	ctx.MugenVersion = [2]int{0, 5}
	if got := evalFloat(t, "P2Dist X", ctx); got != 28 {
		t.Errorf("P2Dist X = %v, want 28", got)
	}
	// The fronts take 20 each (sizeConsts): 60 apart less 40.
	body := duel(t, -70, match.FacingRight, -10.0000000000003, match.FacingLeft)
	body.MugenVersion = [2]int{0, 5}
	if got := evalFloat(t, "P2BodyDist X", body); got != 20 {
		t.Errorf("P2BodyDist X = %v, want 20 (59.9999999999997 apart in float64, 60 in float32)", got)
	}
}

func TestEval_P2BodyDistX_IsCutToAWholeNumberUnlessMugen1(t *testing.T) {
	// Facing each other 60.5 apart, the fronts take 20 each (sizeConsts).
	ctx := duel(t, -70, match.FacingRight, -9.5, match.FacingLeft)
	ctx.MugenVersion = [2]int{0, 5}
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 20 {
		t.Errorf("P2BodyDist X, WinMugen = %v, want 20 (20.5 cut)", got)
	}
	ctx.MugenVersion = [2]int{1, 0}
	if got := evalFloat(t, "P2BodyDist X", ctx); got != 20.5 {
		t.Errorf("P2BodyDist X, Mugen 1.0 = %v, want 20.5", got)
	}
}

// RoundState and the round's clock are the match's own, not a fighter's: they
// read the same through any redirection (sys.roundState, system.go:1908;
// Kira's helper reads root,RoundState = 2 to see the fight begun).
func TestEval_RoundStateAndTheRoundClock_ReadTheSameThroughARedirection(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.RoundState = 2
	ctx.RoundTimer, ctx.RoundTimerMax = 300, 600
	for expr, want := range map[string]float64{
		"p2,RoundState":               2,
		"enemy,RoundState":            2,
		"p2,TimeRemaining":            300,
		"p2,TimeElapsed":              300,
		"enemy(0),RoundState = 2":     1,
		"ifelse(p2,RoundState=2,5,6)": 5,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// A command reads through a redirection too: Kira's keyctrl helper waits for
// root,command = "down" (a player's own list is read, char.go:5671-5682).
func TestEval_Command_ReadsTheCommandsOfTheFighterRedirectedTo(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.ActiveCommands = map[string]bool{"down": true}
	for expr, want := range map[string]float64{
		`p2,command = "down"`:    1,
		`p2,command = "up"`:      0,
		`enemy,command = "down"`: 1,
		`command = "down"`:       0, // the fighter's own list is empty
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// A helper read through helper(id) carries its parent: Capcom's flying shield is read as
// Helper(191), ParentDist X from its player's state, 280 away from a player at -70 when the
// shield stands at 210 facing it (char.go parentDist; scan of round 14, p10).
func TestEval_HelperRedirectionReadsTheHelpersParent(t *testing.T) {
	var ctx Context
	parent := Opponent{Valid: true}
	parent.Position.X = -70
	helper := Opponent{Valid: true, IsHelper: true, HelperID: 191, ParentSnap: &parent}
	helper.Position.X = 210
	helper.Facing = match.FacingLeft
	ctx.Helpers = []Opponent{helper}
	if got := evalFloat(t, "helper(191), parentdist x", ctx); got != 280 {
		t.Errorf("helper(191), parentdist x = %v, want 280", got)
	}
}

// The parent of a helper read through helper(id) is the player as it stands now, not as the
// helper saw it on its last turn; a destroyed parent is undefined (bytecode.go:3386).
func TestEval_HelperRedirectionReadsTheParentLiveAndNotADestroyedOne(t *testing.T) {
	var ctx Context
	ctx.Position.X = 500
	stale := Opponent{Valid: true}
	stale.Position.X = -70
	helper := Opponent{Valid: true, IsHelper: true, HelperID: 191, ParentSnap: &stale, ParentIsOwner: true}
	helper.Position.X = 210
	helper.Facing = match.FacingLeft
	ctx.Helpers = []Opponent{helper}
	if got := evalFloat(t, "helper(191), parentdist x", ctx); got != -290 {
		t.Errorf("live parent: helper(191), parentdist x = %v, want -290 (the player at 500)", got)
	}
	gone := Opponent{Valid: true, Destroyed: true}
	helper.ParentSnap, helper.ParentIsOwner = &gone, false
	ctx.Helpers = []Opponent{helper}
	if got := evalFloat(t, "helper(191), parentdist x", ctx); got != 0 {
		t.Errorf("destroyed parent: parentdist x = %v, want 0 (undefined)", got)
	}
}

// When the reader of helper(id) is another helper, the parent that is their player is the root the
// reader holds, not the stale snapshot taken of the helper read.
func TestEval_HelperRedirectionFromAHelperReadsThePlayerAsItsRoot(t *testing.T) {
	var ctx Context
	ctx.IsHelper = true
	root := Opponent{Valid: true}
	root.Position.X = 500
	ctx.Root = root
	stale := Opponent{Valid: true}
	stale.Position.X = -70
	helper := Opponent{Valid: true, IsHelper: true, HelperID: 191, ParentSnap: &stale, ParentIsOwner: true}
	helper.Position.X = 210
	helper.Facing = match.FacingLeft
	ctx.Helpers = []Opponent{helper}
	if got := evalFloat(t, "helper(191), parentdist x", ctx); got != -290 {
		t.Errorf("helper(191), parentdist x from a helper = %v, want -290 (the player at 500)", got)
	}
}

// A helper's parent read through helper(id) is the player with all it holds: its variables, life max
// and get-hit variables, not only its place (bytecode.go:3386).
func TestEval_HelperRedirectionReadsTheLiveParentsVariables(t *testing.T) {
	var ctx Context
	ctx.Vars[5], ctx.FVars[2], ctx.LifeMax = 7, 1.5, 1200
	ctx.GetHit.HitCount = 3
	helper := Opponent{Valid: true, IsHelper: true, HelperID: 191, ParentIsOwner: true}
	ctx.Helpers = []Opponent{helper}
	for expr, want := range map[string]float64{
		"helper(191), parent, var(5)": 7, "helper(191), parent, fvar(2)": 1.5, "helper(191), parent, lifemax": 1200, "helper(191), parent, gethitvar(hitcount)": 3,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// The version that cuts a distance is that of the states' owner (stWgi, v1.0.0, char.go:9096,
// 9130): galka-monk-vs-ggx-jam of the collection throws a 1.0 character with a WinMUGEN one's
// states, tick 1059.
func TestP2Dist_IsCutByTheVersionOfTheStatesOwner(t *testing.T) {
	for _, c := range []struct {
		own, owner [2]int
		want       float64
	}{{[2]int{1, 0}, [2]int{0, 5}, 87}, {[2]int{0, 5}, [2]int{1, 0}, 87.75}} {
		ctx := Context{MugenVersion: c.own, InOpponentStates: true, P2: Opponent{Valid: true, MugenVersion: c.owner}}
		ctx.P2.Position.X = 87.75
		v, err := Evaluate("P2Dist X", ctx)
		if err != nil {
			t.Fatal(err)
		}
		if v.Number != c.want {
			t.Errorf("version %v in states of %v: %v, want %v", c.own, c.owner, v.Number, c.want)
		}
	}
}

// Out of the state it is in, a fighter follows its own version (stWgi, v1.0.0, char.go:3679-3685): in
// its own state -2 while another's states hold it (drill-versions, tick 228), and read by another
// fighter (drill-versions-ik, tick 235: its body is half a unit nearer the edge in the air for a MUGEN
// character only).
func TestVersion_IsTheFightersOwnOutOfTheStateItIsIn(t *testing.T) {
	win, one := [2]int{0, 5}, [2]int{1, 0}
	held := Context{MugenVersion: win, InOpponentStates: true, P2: Opponent{Valid: true, MugenVersion: one}}
	held.P2.Position.X = 50.5
	for outOfState, want := range map[bool]float64{true: 50, false: 50.5} {
		held.OutOfState = outOfState
		v, err := Evaluate("P2Dist X", held)
		if err != nil {
			t.Fatal(err)
		}
		if v.Number != want {
			t.Errorf("out of its state %v: P2Dist X = %v, want %v", outOfState, v.Number, want)
		}
	}
	reader := Context{MugenVersion: one}
	reader.P2 = Opponent{Valid: true, IkemenChar: true, MugenVersion: [2]int{1, 1}, InCustomState: true, StateType: 'A', ScreenLeft: -100, ScreenRight: 200}
	reader.P2.Facing = match.FacingRight
	v, err := Evaluate("EnemyNear, BackEdgeBodyDist", reader)
	if err != nil {
		t.Fatal(err)
	}
	if v.Number != 100 {
		t.Errorf("EnemyNear, BackEdgeBodyDist of an Ikemen GO character held in the air = %v, want 100", v.Number)
	}
}

// FighterCopies counts the copies of a fighter made for another to read, which cost 3 KB each: a
// read through the snapshot of the fighter, as the general path does, makes one; one that reads
// the field in the snapshot itself makes none.
func TestFighterCopies_CountsTheSnapshotsAndTheContextsFilledFromOne(t *testing.T) {
	ctx := &Context{}
	ctx.P2 = Opponent{Valid: true, Ctrl: true}
	cases := []struct {
		name string
		do   func()
		want int
	}{
		{"Snapshot", func() { ctx.Snapshot() }, 1},
		{"a read on the general path", func() { evalInt(t, "p2, Ctrl", ctx) }, 1},
		{"a read that takes the field in the snapshot", func() { evalInt(t, "p2, StateNo", ctx) }, 0},
		{"a read of the fighter itself", func() { evalInt(t, "StateNo", ctx) }, 0},
	}
	for _, tc := range cases {
		before := FighterCopies
		tc.do()
		if got := FighterCopies - before; got != tc.want {
			t.Errorf("%s: %d copies, want %d", tc.name, got, tc.want)
		}
	}
}
