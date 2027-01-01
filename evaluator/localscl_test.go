package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// constantsOfWidth is a constants table of a character that is width wide.
func constantsOfWidth(t *testing.T, width int) *Constants {
	t.Helper()
	return localcoordConstants(t, width, width*3/4, "")
}

// stateChange1 (char.go:6814-6852): a fighter 640 wide (localscl 0.5) enters a
// state of a 320-wide owner (localscl 1): ratio 0.5 / 1, so what it holds in
// its own space is halved: position 100 -> 50, velocity 4 -> 2, the knock-back
// velocity 6 -> 3 and the acceleration 0.4 -> 0.2.
func TestFollowStateOwner_EnteringAnOwnerOf320_HalvesWhatAFighterOf640Holds(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 640), InOpponentStates: true, StateOwner: 1,
		P2: &Context{Consts: constantsOfWidth(t, 320)}}
	ctx.Position = match.Position{X: 100, Y: -20}
	ctx.Velocity = match.Velocity{X: 4, Y: -8}
	ctx.GetHit = GetHit{Xvel: 6, Yvel: -2, Yaccel: 0.4}
	ctx.FollowStateOwner()
	if ctx.Position.X != 50 || ctx.Position.Y != -10 {
		t.Errorf("position = %v, want 50, -10", ctx.Position)
	}
	if ctx.Velocity.X != 2 || ctx.Velocity.Y != -4 {
		t.Errorf("velocity = %v, want 2, -4", ctx.Velocity)
	}
	if ctx.GetHit.Xvel != 3 || ctx.GetHit.Yvel != -1 || ctx.GetHit.Yaccel != float64(float32(0.2)) {
		t.Errorf("get hit = %+v, want xvel 3, yvel -1, yaccel 0.2", ctx.GetHit)
	}
	if got := ctx.Scl(); got != 1 {
		t.Errorf("Scl() = %v, want 1", got)
	}
}

// Back in its own states the fighter of 640 doubles what it holds again.
func TestFollowStateOwner_LeavingTheCustomState_RestoresTheOwnSpace(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 640), LocalScl: 1}
	ctx.Position = match.Position{X: 50}
	ctx.Velocity = match.Velocity{X: 2}
	ctx.FollowStateOwner()
	if ctx.Position.X != 100 || ctx.Velocity.X != 4 {
		t.Errorf("position %v, velocity %v, want 100 and 4", ctx.Position.X, ctx.Velocity.X)
	}
	if got := ctx.Scl(); got != 0.5 {
		t.Errorf("Scl() = %v, want 0.5", got)
	}
}

// A fighter that stays in its own states, or of 320 in anyone's, is not touched.
func TestFollowStateOwner_SameSpace_ChangesNothing(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 854)}
	ctx.Position = match.Position{X: 123.456}
	ctx.FollowStateOwner()
	if ctx.Position.X != 123.456 {
		t.Errorf("position = %v, want 123.456", ctx.Position.X)
	}
}

// A literal Context (no Consts) is 320 wide: localscl 1.
func TestScl_ContextWithoutConstants_IsOne(t *testing.T) {
	if got := (&Context{}).Scl(); got != 1 {
		t.Errorf("Scl() = %v, want 1", got)
	}
}

// twoSpaces is a fighter 640 wide at x 100 facing right (localscl 0.5, 50 in the
// common space) against one 320 wide at x 130 facing left (localscl 1), both
// standing, with the defaults of their width (ground front 32 and 16).
func twoSpaces(t *testing.T) Context {
	t.Helper()
	return Context{
		FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingRight},
		StateType:    'S',
		Consts:       constantsOfWidth(t, 640),
		P2: &Context{
			FighterState: match.FighterState{Position: match.Position{X: 130}, Facing: match.FacingLeft},
			StateType:    'S',
			Consts:       constantsOfWidth(t, 320),
		},
	}
}

// distX (char.go:9200-9221): (opos * opp.localscl - cpos * c.localscl) /
// reader.localscl. Read by the 640 fighter: (130 - 50) / 0.5 = 160. Read by the
// 320 fighter (the roles swapped, it at x 130 facing left): (50 - 130) / 1 = -80
// times its facing -1 = 80.
func TestEval_P2Dist_BetweenTwoSpaces_IsInTheReadersSpace(t *testing.T) {
	ctx := twoSpaces(t)
	if got := evalFloat(t, "P2Dist X", ctx); got != 160 {
		t.Errorf("read by the fighter of 640: P2Dist X = %v, want 160", got)
	}
	reader := Context{FighterState: ctx.P2.FighterState, StateType: 'S', Consts: ctx.P2.Consts,
		P2: &Context{FighterState: ctx.FighterState, StateType: 'S', Consts: ctx.Consts}}
	if got := evalFloat(t, "P2Dist X", reader); got != 80 {
		t.Errorf("read by the fighter of 320: P2Dist X = %v, want 80", got)
	}
}

// distY (char.go:9223-9235) in the engine's up-positive Y: the 640 fighter at
// height 40 is 20 high in the common space, the 320 one at 30: (20 - 30) / 0.5
// = -20 for the reader of 640.
func TestEval_P2DistY_BetweenTwoSpaces_IsInTheReadersSpace(t *testing.T) {
	ctx := twoSpaces(t)
	ctx.Position.Y, ctx.P2.Position.Y = 40, 30
	if got := evalFloat(t, "P2Dist Y", ctx); got != -20 {
		t.Errorf("P2Dist Y = %v, want -20", got)
	}
}

// bodyDistX (char.go:9244-9276), the opponent faces the fighter: dist 160, own
// front 32 (the reader's), the opponent's front 16 x -1 (it faces left) x
// (opp.localscl / reader.localscl = 2) = -32; 160 - 32 - 32 = 96.
func TestEval_P2BodyDistX_BetweenTwoSpaces_ScalesTheOpponentsBox(t *testing.T) {
	if got := evalFloat(t, "P2BodyDist X", twoSpaces(t)); got != 96 {
		t.Errorf("P2BodyDist X = %v, want 96", got)
	}
}

// The opponent is in a custom state of a 320-wide owner: its localscl is the
// owner's whatever its own character's width; at x 130 in that space it is
// the same place as above.
func TestEval_P2Dist_OpponentInAnotherSpace_UsesItsLocalScl(t *testing.T) {
	ctx := twoSpaces(t)
	ctx.P2.Consts = constantsOfWidth(t, 854)
	ctx.P2.LocalScl = 1
	if got := evalFloat(t, "P2Dist X", ctx); got != 160 {
		t.Errorf("P2Dist X = %v, want 160", got)
	}
}

// parentdist and rootdist are distX and distY of the same character.
func TestEval_ParentDist_BetweenTwoSpaces_IsInTheReadersSpace(t *testing.T) {
	ctx := twoSpaces(t)
	ctx.Parent = ctx.P2
	if got := evalFloat(t, "ParentDist X", ctx); got != 160 {
		t.Errorf("ParentDist X = %v, want 160", got)
	}
}

// A character narrower than 320 (the collection has 310 and 180): localscl
// 320 / 180 = 1.7777778. At x 90 it is at 160 in the common space; the 320-wide
// opponent at 200 is 40 away there, 40 / 1.7777778 = 22.5 in the reader's.
func TestEval_P2Dist_ReaderNarrowerThan320_DividesByARatioAboveOne(t *testing.T) {
	ctx := twoSpaces(t)
	ctx.Consts = constantsOfWidth(t, 180)
	ctx.Position.X, ctx.P2.Position.X = 90, 200
	ctx.MugenVersion = [2]int{1, 0} // before Mugen 1.0 the distance is cut to 22
	if got := evalFloat(t, "P2Dist X", ctx); got < 22.4999 || got > 22.5001 {
		t.Errorf("P2Dist X = %v, want 22.5", got)
	}
}

// edges640 is a fighter 640 wide (localscl 0.5) at x 100 facing right, the
// screen from -160 to 160 in the common space, the camera at x 0 and y 0, not
// zoomed, the ground 220 below the top.
func edges640(t *testing.T) Context {
	t.Helper()
	return Context{
		FighterState: match.FighterState{Position: match.Position{X: 100}, Facing: match.FacingRight},
		StateType:    'S',
		Consts:       constantsOfWidth(t, 640),
		ScreenLeft:   -160, ScreenRight: 160,
		Camera: Camera{Zoom: 1, GroundLevel: 220},
	}
}

// char.go:5641-5646, 5779-5784: sys.xmax / c.localscl - pos = 160 / 0.5 - 100
// = 220 in front, pos - sys.xmin / c.localscl = 100 + 320 = 420 behind.
func TestEval_EdgeDist_OfAFighterOf640_IsInItsSpace(t *testing.T) {
	ctx := edges640(t)
	for expr, want := range map[string]float64{"frontedgedist": 220, "backedgedist": 420} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// char.go:5627-5639: a MUGEN character in the air is 0.5 / localscl nearer
// the edge: 0.5 / 0.5 = 1.
func TestEval_FrontEdgeBodyDist_InTheAirOf640_ScalesTheMugenOffset(t *testing.T) {
	ctx := edges640(t)
	ctx.StateType = 'A'
	ctx.Body.Edge = [2]float64{10, 10}
	// 220 - 10 - 1 = 209
	if got := evalFloat(t, "frontedgebodydist", ctx); got != 209 {
		t.Errorf("frontedgebodydist = %v, want 209", got)
	}
}

// char.go:5949, 6335, 6586, 5648: the view's edges over localscl; the width
// and height added are the character's own screen (640 by 480).
func TestEval_ViewEdges_OfAFighterOf640_AreInItsSpace(t *testing.T) {
	ctx := edges640(t)
	for expr, want := range map[string]float64{
		"frontedge":  320,  // -160 / 0.5 + 640
		"backedge":   -320, // -160 / 0.5
		"topedge":    -440, // (0 - 220) / 0.5
		"bottomedge": 40,   // -440 + 480
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// char.go:6355-6364 and bytecode.go:2536-2539.
func TestEval_ScreenPosAndCameraPos_OfAFighterOf640_AreInItsSpace(t *testing.T) {
	ctx := edges640(t)
	ctx.Camera.Pos = [2]float64{64, 0}
	// camera left = 64 - 160 = -96 common = -192 own: 100 + 192 = 292
	if got := evalFloat(t, "ScreenPos X", ctx); got != 292 {
		t.Errorf("ScreenPos X = %v, want 292", got)
	}
	if got := evalFloat(t, "CameraPos X", ctx); got != 128 {
		t.Errorf("CameraPos X = %v, want 128", got)
	}
}

// bytecode.go:2864-3110: Const(...) of a length is the character's own number times
// base localscl / the reader's localscl. A fighter of 640 (base 0.5) in the custom
// state of a 320-wide owner (localscl 1) reads half: walk.fwd 4.8 written -> 2.4, the
// default ground.front 32 -> 16; a factor (stand.friction), a count and size.xscale
// are not lengths and stay.
func TestEval_Const_InACustomStateOfAnotherSpace_IsConvertedToItsSpace(t *testing.T) {
	consts := localcoordConstants(t, 640, 480, "[Velocity]\nwalk.fwd = 4.8\n[Size]\nxscale = 1.5\n")
	ctx := Context{Consts: consts, LocalScl: 1}
	for expr, want := range map[string]float64{
		"Const(velocity.walk.fwd.x)":     float64(float32(4.8) * float32(0.5)),
		"Const(size.ground.front)":       16,
		"Const(movement.stand.friction)": float64(float32(0.85)),
		"Const(size.xscale)":             1.5,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
	own := Context{Consts: consts}
	if got := evalFloat(t, "Const(velocity.walk.fwd.x)", own); got != float64(float32(4.8)) {
		t.Errorf("in its own state: %v, want 4.8", got)
	}
}

// A fighter of 640 in a custom state of a 320-wide owner stands in the owner's space
// (Scl 1) and is drawn at its own size (DrawScl 0.5); one that plays the opponent's
// animation (ChangeAnim2) is drawn with the opponent's.
func TestDrawScl_IsTheAnimationOwnersRatioNotTheStatesOwners(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 640), LocalScl: 1}
	if ctx.Scl() != 1 || ctx.DrawScl() != 0.5 {
		t.Errorf("Scl %v DrawScl %v, want 1 and 0.5", ctx.Scl(), ctx.DrawScl())
	}
	ctx.P2 = &Context{Consts: constantsOfWidth(t, 320), FighterState: match.FighterState{Side: match.SideP2}}
	ctx.ChangeAnim(0, AnimSource{Anim: 2})
	if got := ctx.DrawScl(); got != 1 {
		t.Errorf("playing the opponent's animation: DrawScl = %v, want 1", got)
	}
}

// The animation shown after ChangeAnim2 is the state owner's (animPN, char.go:
// 8078-8080), who in a team match need not be P2.
func TestClsnScale_AnimOfAnotherOwnerThanP2_ReadsTheStateOwner(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 320), InOpponentStates: true, StateOwner: 2}
	ctx.P2 = &Context{Consts: constantsOfWidth(t, 320)}
	ctx.StateOwnerCharacter.Consts = constantsOfWidth(t, 640)
	ctx.AnimSource = AnimSource{Anim: 3}
	ctx.AnimCharacter = AnimCharacter{Consts: constantsOfWidth(t, 640)}
	if got, _, _ := ctx.ClsnScale(); got != 0.5 {
		t.Errorf("animation ratio = %v, want 0.5 (the state owner's 640, not P2's 320)", got)
	}
}

// p2,const(...) is the opponent's constant converted to the reader's space
// (bytecode.go:2864, 3053-3063: base localscl of the char read over the
// localscl of the reader), not to the opponent's own: a 640-wide opponent's
// default ground.front 32 read by a 320-wide fighter is 16.
func TestEval_Const_ThroughARedirection_IsConvertedToTheReadersSpace(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 320)}
	ctx.P2 = &Context{Consts: localcoordConstants(t, 640, 480, ""), LocalScl: 0.5}
	if got := evalFloat(t, "P2,Const(size.ground.front)", ctx); got != 16 {
		t.Errorf("P2,Const(size.ground.front) = %v, want 16", got)
	}
	if got := evalFloat(t, "P2,Const(movement.stand.friction)", ctx); got != float64(float32(0.85)) {
		t.Errorf("a factor is not converted: %v, want 0.85", got)
	}
}

// bytecode.go:2526-2745, 3485-3530: what a redirection reads in lengths and speeds is in the space of the fighter that
// reads. Ash (854 wide) pushes itself back by its opponent's GetHitVar(XVel).
func TestEval_LengthsThroughARedirection_AreInTheReadersSpace(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 320)}
	ctx.P2 = &Context{Consts: localcoordConstants(t, 640, 480, ""), LocalScl: 0.5}
	ctx.P2.Position = match.Position{X: 40, Y: 20}
	ctx.P2.Velocity = match.Velocity{X: 6, Y: 4}
	ctx.P2.GetHit = GetHit{Active: true, Xvel: 8, Yvel: -10, FallYvel: -2, Yaccel: 1}
	for expr, want := range map[string]float64{
		"P2,Pos X": 20, "P2,Pos Y": -10, "P2,Vel X": 3, "P2,Vel Y": -2, "P2,GetHitVar(xvel)": 4, "P2,GetHitVar(yvel)": -5,
		"P2,GetHitVar(fall.yvel)": -1, "P2,GetHitVar(yaccel)": 0.5, "P2,HitVel X": 4, "P2,GetHitVar(hittime)": 0,
	} {
		if got := evalFloat(t, expr, ctx); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// A helper that shows the animation of another player has the boxes sized by that character, not by its player's size
// (clsnScaleLocal, char.go:10595-10706).
func TestClsnScale_OfAHelperShowingAnotherPlayersAnimation_IsThatCharacters(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 320), ClsnOfMaker: true, ClsnConsts: constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 3})}
	if _, xscale, _ := ctx.ClsnScale(); xscale != 3 {
		t.Fatalf("its own animation: xscale = %v, want 3, its player's", xscale)
	}
	ctx.P2 = &Context{Consts: constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 2}), FighterState: match.FighterState{Side: match.SideP2}}
	ctx.ChangeAnim(0, AnimSource{Anim: 2})
	if _, xscale, _ := ctx.ClsnScale(); xscale != 2 {
		t.Errorf("the animation of another player: xscale = %v, want 2, that character's", xscale)
	}
}
