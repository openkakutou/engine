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
// (Scl 1) and is drawn at the size of its own sprites (DrawScl 0.5).
func TestDrawScl_IsTheSpritesOwnersRatioNotTheStatesOwners(t *testing.T) {
	ctx := Context{Consts: constantsOfWidth(t, 640), LocalScl: 1}
	if ctx.Scl() != 1 || ctx.DrawScl() != 0.5 {
		t.Errorf("Scl %v DrawScl %v, want 1 and 0.5", ctx.Scl(), ctx.DrawScl())
	}
}

// fightersOf is a fighter in slot 0 with the constants own, and two other players
// (player numbers 2 and 3) with the constants first and second.
func fightersOf(own, first, second *Constants) (fighter, firstPlayer, secondPlayer *Context) {
	fighter = &Context{Consts: own}
	firstPlayer = &Context{Consts: first}
	secondPlayer = &Context{Consts: second}
	fighter.Players = []*Context{fighter, firstPlayer, secondPlayer}
	return fighter, firstPlayer, secondPlayer
}

// offsetsOf fails unless the offsets of the frame shown are drawn at body in the body and reflection (Draw) and at
// shadow in a shadow (ShadowDraw).
func offsetsOf(t *testing.T, ctx *Context, body, shadow float64) {
	t.Helper()
	if got := ctx.OffsetScale(); got != [2]float64{body, body} {
		t.Errorf("OffsetScale = %v, want [%v %v]", got, body, body)
	}
	if got := ctx.ShadowOffsetScale(); got != [2]float64{shadow, shadow} {
		t.Errorf("ShadowOffsetScale = %v, want [%v %v]", got, shadow, shadow)
	}
}

// A fighter of 640 thrown by one of 320 with ChangeAnim2 shows the animation of the
// thrower with its own sprites: drawn at 0.5 (char.go:12888-12898), its offsets at the
// thrower's ratio, 1 (airOffsetFix, char.go:12941-12953), in the body and the shadow:
// its sprites are its own, so start_scale is 1.
func TestDrawScl_OwnSpritesWithAnotherAnimation_IsTheFightersOwnRatio(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 640), constantsOfWidth(t, 320), constantsOfWidth(t, 320))
	ctx.ChangeAnim(0, AnimSource{Anim: 2})
	ctx.DrawAnim()
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5", got)
	}
	offsetsOf(t, ctx, 1, 1)
}

// The sprites of a 320-wide fighter with the animation of a 640-wide one: drawn at 0.5
// (start_scale, char.go:7438-7444), its own animation offset at 1 in a shadow, where
// start_scale cancels (anim.go:1067), and at 0.5 in the body, where one is left (anim.go:951).
func TestDrawScl_AnotherSpritesWithOwnAnimation_IsTheSpritesOwnersRatio(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 320), constantsOfWidth(t, 640), constantsOfWidth(t, 640))
	ctx.ChangeAnim(0, AnimSource{Sprites: 2})
	ctx.DrawAnim()
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (the sprites of the 640-wide one)", got)
	}
	offsetsOf(t, ctx, 0.5, 1)
}

// The animation of one player and the sprites of another: the sprites give the size, the
// animation the offsets of a shadow (0.5, a 640-wide animation), the body's being
// those times the start_scale, 0.25.
func TestDrawScl_AnimationAndSpritesOfTwoPlayers_EachFollowsItsOwner(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 320), constantsOfWidth(t, 640), constantsOfWidth(t, 1280))
	ctx.ChangeAnim(0, AnimSource{Anim: 2, Sprites: 3})
	ctx.DrawAnim()
	if got := ctx.DrawScl(); got != 0.25 {
		t.Errorf("DrawScl = %v, want 0.25 (1280 wide sprites)", got)
	}
	offsetsOf(t, ctx, 0.125, 0.5)
}

// A fighter in a hit pause keeps the picture it last drew when a ChangeAnim gives it another animation, until it steps
// (animBackup, v1.0.0, char.go:12494, 12962-12966): the size is the one of that picture's sprites (start_scale,
// char.go:7438-7444), its frame's place the one of the animation it plays now (char.go:12941-12953). Here a fighter of
// 1280 draws its own sprites, then borrows the animation and sprites of a 640-wide one.
func TestDrawScl_ABorrowInAHitPause_KeepsTheSizeOfThePictureDrawn(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 1280), constantsOfWidth(t, 640), constantsOfWidth(t, 640))
	ctx.DrawAnim()
	ctx.ChangeAnim(0, AnimSource{Anim: 2, Sprites: 2})
	if got := ctx.DrawScl(); got != 0.25 {
		t.Errorf("DrawScl = %v, want 0.25 (its own sprites, still drawn)", got)
	}
	if got := ctx.DrawScale(); got != [2]float64{0.25, 0.25} {
		t.Errorf("DrawScale = %v, want [0.25 0.25]", got)
	}
	// The animation played is the 640-wide one's: 0.5 in a shadow; the body's has no start_scale left, the sprites drawn being its own.
	offsetsOf(t, ctx, 0.5, 0.5)
}

// The picture of borrowed sprites stays as it is when a ChangeAnim in a hit pause gives the fighter's own back.
func TestDrawScl_ABorrowedPictureInAHitPause_KeepsTheSizeOfTheBorrowedSprites(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 1280), constantsOfWidth(t, 640), constantsOfWidth(t, 640))
	ctx.ChangeAnim(0, AnimSource{Sprites: 2})
	ctx.DrawAnim()
	ctx.ChangeAnim(0, AnimSource{})
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (the 640-wide sprites, still drawn)", got)
	}
	// Its own animation is offset at its own ratio, 0.25 in a shadow; the body's keeps the start_scale of the picture: 0.5 over 0.25.
	offsetsOf(t, ctx, 0.5, 0.25)
}

// At the end of the pause the fighter draws the new animation, and its size follows.
func TestDrawScl_AfterTheHitPause_FollowsTheNewSprites(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 1280), constantsOfWidth(t, 640), constantsOfWidth(t, 640))
	ctx.DrawAnim()
	ctx.ChangeAnim(0, AnimSource{Anim: 2, Sprites: 2})
	ctx.DrawAnim()
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (the sprites of the 640-wide one)", got)
	}
	// The shadow's offsets are at the 640-wide animation's ratio, the body's times the start_scale, 2.
	offsetsOf(t, ctx, 1, 0.5)
}

// ChangeAnim2 gives the fighter's own sprites: in a hit pause the picture of borrowed sprites stays, at their size,
// while the frame's place follows the animation it gives.
func TestDrawScl_AChangeAnim2InAHitPause_KeepsTheSizeOfThePictureDrawn(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 1280), constantsOfWidth(t, 640), constantsOfWidth(t, 320))
	ctx.ChangeAnim(0, AnimSource{Sprites: 2})
	ctx.DrawAnim()
	ctx.ChangeAnim(0, AnimSource{Anim: 3})
	if got := ctx.DrawScl(); got != 0.5 {
		t.Errorf("DrawScl = %v, want 0.5 (the 640-wide sprites, still drawn)", got)
	}
	if got := ctx.ShadowOffsetScale(); got != [2]float64{1, 1} {
		t.Errorf("ShadowOffsetScale = %v, want [1 1] (the 320-wide animation played)", got)
	}
}

// A helper with its own size.* is drawn at its ratio times its size; with the animation
// of another player its shadow offsets are at that player's size times the helper's over its
// root's (airOffsetFix reads the root's, char.go:12946-12947), held in RootConsts.
func TestOffsetScale_AHelperWithItsOwnSize_FollowsTheRootsSize(t *testing.T) {
	root, _, _ := fightersOf(constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 2}),
		constantsOfWidth(t, 640).WithSize(map[string]float64{"size.xscale": 3, "size.yscale": 0.5}), constantsOfWidth(t, 320))
	helper := &Context{Consts: root.Consts.WithSize(map[string]float64{"size.xscale": 4, "size.yscale": 1.5}),
		RootConsts: root.Consts, Players: root.Players}
	if got := helper.DrawScale(); got != [2]float64{4, 1.5} {
		t.Errorf("DrawScale = %v, want [4 1.5]", got)
	}
	helper.ChangeAnim(0, AnimSource{Anim: 2})
	if got := helper.ShadowOffsetScale(); got != [2]float64{0.5 * 3 * 4 / 2, 0.5 * 0.5 * 1.5} {
		t.Errorf("ShadowOffsetScale = %v, want [3 0.375]", got)
	}
	if got := helper.OffsetScale(); got != [2]float64{3, 0.375} {
		t.Errorf("OffsetScale = %v, want [3 0.375] (its own sprites: no start_scale)", got)
	}
}

// A root of size 0 draws nothing along that axis: 0, not the Inf or NaN that fails a JSON response.
func TestShadowOffsetScale_ARootOfSizeZero_IsZeroOnThatAxis(t *testing.T) {
	root, _, _ := fightersOf(constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 0}),
		constantsOfWidth(t, 320), constantsOfWidth(t, 320))
	helper := &Context{Consts: constantsOfWidth(t, 320), RootConsts: root.Consts, Players: root.Players}
	helper.ChangeAnim(0, AnimSource{Anim: 2})
	if got := helper.ShadowOffsetScale(); got != [2]float64{0, 1} {
		t.Errorf("ShadowOffsetScale = %v, want [0 1]", got)
	}
}

// Each side has its own size.xscale: the sprites are drawn at the fighter's, the offsets
// of the other's animation at the other's.
func TestOffsetScale_ADifferentSizeOnEachSide_SpritesFollowTheFighterOffsetsTheOwner(t *testing.T) {
	ctx, _, _ := fightersOf(constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 2}),
		constantsOfWidth(t, 320).WithSize(map[string]float64{"size.xscale": 1.5}), constantsOfWidth(t, 320))
	if got := ctx.DrawScale(); got != [2]float64{2, 1} {
		t.Errorf("DrawScale = %v, want [2 1]", got)
	}
	ctx.ChangeAnim(0, AnimSource{Anim: 2})
	if got := ctx.DrawScale(); got != [2]float64{2, 1} {
		t.Errorf("DrawScale with another's animation = %v, want [2 1]", got)
	}
	if got := ctx.OffsetScale(); got != [2]float64{1.5, 1} {
		t.Errorf("OffsetScale = %v, want [1.5 1]", got)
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
