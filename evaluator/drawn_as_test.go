package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// v1.0.0, bytecode.go:3536-3563, 3704-3715, char.go:11851-11855.
func TestEval_DrawnAs(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.Angle, ctx.AngleX, ctx.AngleY, ctx.AngleDrawScale = 30, 40, 50, [2]float64{2, .5}
	checkTriggers(t, ctx, map[string]float64{
		"Angle": 0, "XAngle": 0, "YAngle": 0, "Scale X": 1, "Scale Y": 1, "Scale Z": 1, // no AngleDraw draws it so
		"Alpha source": 255, "Alpha dest": 0, "Offset X": 0, "XShear": 0, "GroundLevel": 0,
		"AnimPlayerNo": 1, "SpritePlayerNo": 1,
	})
	ctx.AngleDraw = true
	ctx.Trans, ctx.TransAlpha = "add", [2]int{100, 200}
	ctx.DrawOffset = [2]float64{3, -4}
	checkTriggers(t, ctx, map[string]float64{
		"Angle": 30, "XAngle": 40, "YAngle": 50, "Scale X": 2, "Scale Y": .5, "Scale Z": 1,
		"Alpha source": 100, "Alpha dest = 200": 1, "Offset X": 3, "Offset Y": -4,
	})
}

func TestEval_DrawnAs_OfAnother(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.AngleDraw, ctx.P2.Angle, ctx.P2.AngleDrawScale = true, 15, [2]float64{3, 4}
	ctx.P2.IkemenVersion = [3]uint16{1, 0, 2}
	checkTriggers(t, ctx, map[string]float64{
		"p2,Angle": 15, "p2,Scale Y": 4, "p2,Alpha source": 255, "p2,IkemenVersion(patch)": 2, "IkemenVersion(major)": 0,
	})
}

func TestEval_AnimPlayerNo_AfterChangeAnim2(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.AnimSource = AnimSource{Anim: 2}
	checkTriggers(t, ctx, map[string]float64{"AnimPlayerNo": 2, "SpritePlayerNo": 1})
	ctx.AnimSource = AnimSource{Anim: 2, Sprites: 2}
	checkTriggers(t, ctx, map[string]float64{"AnimPlayerNo": 2, "SpritePlayerNo": 2})
}

// v1.0.0, char.go:4894-4897.
func TestEval_StateOwner(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.Health, ctx.P2.Health, ctx.P2.Side = 700, 300, match.SideP2
	checkTriggers(t, ctx, map[string]float64{"StateOwner, Life": 700})
	ctx.InOpponentStates, ctx.StateOwner = true, 1
	checkTriggers(t, ctx, map[string]float64{"StateOwner, Life": 300})
}

// familyOf is a player with three helpers: 1, its child 2, and 3 made by the player again. They are not listed in the
// order they were made.
func familyOf(t *testing.T) Context {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	helper := func(serial int) *Context {
		return &Context{IsHelper: true, HelperSerial: serial, MadeOrder: serial, HelperID: 100 + serial, Parent: &Context{}}
	}
	first, second, third := helper(1), helper(2), helper(3)
	second.Parent = &Context{IsHelper: true, HelperSerial: 1}
	ctx.Helpers = []*Context{third, first, second}
	ctx.HelpersMade = 3
	return ctx
}

// getHelperChainIndex, v1.0.0, char.go:4932-4988.
func TestEval_HelperIndex_CountsTheHelpersInTheOrderTheyWereMade(t *testing.T) {
	checkTriggers(t, familyOf(t), map[string]float64{
		"HelperIndex(1), HelperVar(id)": 101, "HelperIndex(2), HelperVar(id)": 102, "HelperIndex(3), HelperVar(id)": 103,
		"HelperIndex(4), HelperVar(id)": 0, "HelperIndex(0), IsHelper": 0, "HelperIndex(-1), IsHelper": 0,
		"HelperIndexExist(0)": 1, "HelperIndexExist(3)": 1, "HelperIndexExist(4)": 0,
		"LastPlayerID": 60, // 56 and 57 are the players'
	})
}

func TestEval_HelperIndex_OfAHelper_CountsThoseThatDescendFromIt(t *testing.T) {
	ctx := familyOf(t)
	checkTriggers(t, ctx, map[string]float64{
		"Helper(101), HelperIndexExist(1)": 1, "Helper(101), HelperIndexExist(2)": 0, "Helper(103), HelperIndexExist(1)": 0,
		"Helper(101), HelperIndex(1), HelperVar(id)": 102,
	})
}

func TestParse_HelperIndex_NeedsANumber(t *testing.T) {
	ctx := familyOf(t)
	if _, err := Evaluate("HelperIndex, Life", ctx); err == nil {
		t.Error("HelperIndex, Life is read without its number")
	}
}
