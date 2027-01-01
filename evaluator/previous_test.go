package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// What the triggers read of a fighter and of its changes, on itself and through a redirection.
func TestEval_WhatTheFighterWasAndDoes(t *testing.T) {
	ctx := Context{Physics: 'C', AirJumpCount: 2, Texts: []Text{{ID: 4}, {ID: 4}, {ID: 7}}}
	ctx.Anims = map[int]air.Animation{200: {Frames: []air.Frame{{Time: 3}, {Time: 5}}}, 5: {Frames: []air.Frame{{Time: 3}, {Time: -1}}}}
	ctx.ChangeStateType('S')
	ctx.ChangeStateType('A')
	ctx.ChangeMoveType('A')
	ctx.ChangeMoveType('H')
	ctx.ChangeAnim(5, AnimSource{Anim: 2})
	ctx.ChangeAnim(200, AnimSource{})
	foe := Context{P2: &ctx}
	for expr, want := range map[string]float64{
		"prevstatetype = S": 1, "prevstatetype != S": 0, "prevstatetype = A": 0,
		"prevmovetype = A": 1, "prevmovetype = H": 0,
		"physics = C": 1, "physics != N": 1, "physics = S || 1": 1,
		"prevanim": 5, "animlength": 8, "incustomanim": 0, "airjumpcount": 2, "attackmul": 1,
		"numtext": 3, "numtext(4)": 2, "numtext(9)": 0,
	} {
		wantValue(t, expr, ctx, want)
		wantValue(t, "p2, "+expr, foe, want)
	}
	ctx.ChangeAnim(5, AnimSource{Anim: 2})
	ctx.AnimCharacter = AnimCharacter{Anims: ctx.Anims}
	ctx.AttackMul, ctx.HasAttackMul = 1.5, true
	for expr, want := range map[string]float64{"animlength": -1, "incustomanim": 1, "prevanim": 200, "attackmul": 1.5} {
		wantValue(t, expr, ctx, want)
	}
}

// The move type of before a hit stays the previous one in the get-hit state the hit causes.
func TestEnterMoveType_AfterAHitKeepsTheMoveTypeOfBeforeIt(t *testing.T) {
	ctx := Context{MoveType: 'A'}
	ctx.ChangeMoveType('H')
	ctx.KeepPrevMoveType = true
	ctx.EnterMoveType('H')
	wantValue(t, "prevmovetype = A", ctx, 1)
	ctx.KeepPrevMoveType = false
	ctx.EnterMoveType('I')
	wantValue(t, "prevmovetype = H", ctx, 1)
}

func TestEval_LeftEdgeAndRightEdgeAreTheViewsWhateverTheFacing(t *testing.T) {
	for _, facing := range []match.Facing{match.FacingRight, match.FacingLeft} {
		ctx := Context{Camera: Camera{Pos: [2]float64{40, 0}, Zoom: 1}}
		ctx.Facing = facing
		wantValue(t, "leftedge", ctx, -120)
		wantValue(t, "rightedge", ctx, 200)
	}
}

func wantValue(t *testing.T, expr string, ctx Context, want float64) {
	t.Helper()
	parsed, err := Parse(expr)
	if err != nil {
		t.Errorf("%s: %v", expr, err)
		return
	}
	got, err := parsed.Eval(ctx)
	if err != nil {
		t.Errorf("%s: %v", expr, err)
		return
	}
	if got.Number != want {
		t.Errorf("%s = %v, want %v", expr, got.Number, want)
	}
}

// In the states of another, the screen is counted in that one's lengths (stOgi, v1.0.0, char.go:6141-6143).
func TestEval_RightEdgeInTheStatesOfAnotherIsInItsLengths(t *testing.T) {
	ctx := Context{Camera: Camera{Zoom: 1}, InOpponentStates: true, LocalScl: 0.25}
	wantValue(t, "screenwidth", ctx, 1280)
	wantValue(t, "leftedge", ctx, -640)
	wantValue(t, "rightedge", ctx, 640)
}

// The animation and its sprites come from two players when ChangeAnim names two.
func TestContext_AnimIsOwnAndSpritesAreOwn_AreToldApart(t *testing.T) {
	ctx := Context{}
	if !ctx.AnimIsOwn() || !ctx.SpritesAreOwn() {
		t.Errorf("before any ChangeAnim: own animation %v, own sprites %v, want both", ctx.AnimIsOwn(), ctx.SpritesAreOwn())
	}
	ctx.ChangeAnim(0, AnimSource{Anim: 2})
	if ctx.AnimIsOwn() || !ctx.SpritesAreOwn() {
		t.Errorf("animation of player 2: own animation %v, own sprites %v, want false, true", ctx.AnimIsOwn(), ctx.SpritesAreOwn())
	}
	ctx.ChangeAnim(0, AnimSource{Sprites: 2})
	if !ctx.AnimIsOwn() || ctx.SpritesAreOwn() {
		t.Errorf("sprites of player 2: own animation %v, own sprites %v, want true, false", ctx.AnimIsOwn(), ctx.SpritesAreOwn())
	}
}
