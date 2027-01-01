package statemachine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// A MUGEN character (no ikemenversion) with control, standing or crouching,
// turns toward an opponent behind it as it changes state, before the round is
// decided (changeStateEx, char.go:6731-6735): the turn animation (5 standing,
// 6 crouching) shows when it has it (autoTurn, char.go:6731-6745). Not an
// Ikemen GO character, a helper, a fighter without control or in the air, nor
// once the round is decided, nor with nofacep2 or noautoturn asserted.

// turnCtx is a standing MUGEN fighter at x 0 facing right with control, its
// opponent 50 behind it.
func turnCtx() evaluator.Context {
	frame := []air.Frame{{Time: 5}}
	return evaluator.Context{
		FighterState: match.FighterState{Facing: match.FacingRight},
		StateType:    'S', Ctrl: true, RoundState: 2,
		P2:    &evaluator.Context{FighterState: match.FighterState{Position: match.Position{X: -50}}},
		Anims: map[int]air.Animation{5: {Number: 5, Frames: frame}, 6: {Number: 6, Frames: frame}},
	}
}

func changeStateTo200(t *testing.T, ctx *evaluator.Context) {
	t.Helper()
	ctrl := cns.Controller{Type: "ChangeState", Parameters: map[string]string{"value": "200"}}
	if _, err := ApplyController(ctrl, ctx, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
}

func TestChangeState_MugenFighterWithControlTurnsTowardAnOpponentBehind(t *testing.T) {
	cases := []struct {
		name     string
		stateTyp byte
		wantAnim int
	}{
		{"standing shows the turn animation 5", 'S', 5},
		{"crouching shows the turn animation 6", 'C', 6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := turnCtx()
			ctx.StateType = c.stateTyp
			changeStateTo200(t, &ctx)
			if ctx.Facing != match.FacingLeft || ctx.Anim != c.wantAnim {
				t.Errorf("facing %v anim %d, want facing left and anim %d", ctx.Facing, ctx.Anim, c.wantAnim)
			}
		})
	}
}

func TestChangeState_DoesNotTurnWhenIkemenGoWouldNot(t *testing.T) {
	cases := []struct {
		name  string
		tweak func(*evaluator.Context)
	}{
		{"opponent in front", func(c *evaluator.Context) { c.P2.Position.X = 50 }},
		{"no control", func(c *evaluator.Context) { c.Ctrl = false }},
		{"in the air", func(c *evaluator.Context) { c.StateType = 'A' }},
		{"a helper", func(c *evaluator.Context) { c.IsHelper = true }},
		{"a character with an ikemenversion", func(c *evaluator.Context) { c.IkemenChar = true }},
		{"round decided (round state 3)", func(c *evaluator.Context) { c.RoundState = 3 }},
		{"nofacep2 asserted", func(c *evaluator.Context) { _ = c.Asserted.Set("nofacep2", true) }},
		{"noautoturn asserted", func(c *evaluator.Context) { _ = c.Asserted.Set("noautoturn", true) }},
		{"no opponent", func(c *evaluator.Context) { c.P2 = nil }},
		{"running the states of an Ikemen GO opponent", func(c *evaluator.Context) {
			c.InState, c.InOpponentStates, c.StateOwnerCharacter.IkemenChar = true, true, true
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := turnCtx()
			c.tweak(&ctx)
			changeStateTo200(t, &ctx)
			if ctx.Facing != match.FacingRight || ctx.Anim != 0 {
				t.Errorf("facing %v anim %d, want facing right and anim 0 (no turn)", ctx.Facing, ctx.Anim)
			}
		})
	}
}

// The turn animation is not shown when the character has none: the facing
// still turns (autoTurn, char.go:6731-6745 changes the animation only for a
// state type S or C, and changeAnim of a missing animation leaves it).
func TestChangeState_TurnsWithoutTheTurnAnimationWhenTheCharacterHasNone(t *testing.T) {
	ctx := turnCtx()
	ctx.Anims = nil
	changeStateTo200(t, &ctx)
	if ctx.Facing != match.FacingLeft || ctx.Anim != 0 {
		t.Errorf("facing %v anim %d, want facing left and anim 0", ctx.Facing, ctx.Anim)
	}
}
