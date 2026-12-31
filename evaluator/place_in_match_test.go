package evaluator

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// Two players, each with helpers made in turn: the first of player 2 came before the second of player 1.
func matchWithHelpers() Context {
	helper := func(id, order int) Opponent {
		return Opponent{Valid: true, IsHelper: true, HelperID: id, HelperSerial: order, MadeOrder: order}
	}
	gone := helper(12, 2)
	gone.Destroyed = true
	return Context{
		FighterState: match.FighterState{Side: match.SideP1},
		Helpers:      []Opponent{helper(10, 1), gone, helper(11, 4)},
		P2:           Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}, Helpers: []Opponent{helper(20, 3)}},
	}
}

func TestIndex_IsTheRankInTheOrderEveryoneWasMade(t *testing.T) {
	ctx := matchWithHelpers()
	for text, want := range map[string]float64{
		"Index": 0, "P2, Index": 1, "Helper(10), Index": 2, "P2, Helper(20), Index": 3, "Helper(11), Index": 4,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestPlayerIndex_NamesTheCharacterOfThatIndex(t *testing.T) {
	ctx := matchWithHelpers()
	for text, want := range map[string]float64{
		"PlayerIndex(2), HelperVar(id)": 10, "PlayerIndex(3), HelperVar(id)": 20, "PlayerIndex(4), HelperVar(id)": 11, "PlayerIndexExist(5)": 0,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestLocalCoord_IsTheSpaceOfTheCharacterItself(t *testing.T) {
	wide := &Constants{width: 1280, height: 720}
	ctx := Context{Consts: wide, P2: Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}}}
	for text, want := range map[string]float64{
		"LocalCoord X": 1280, "LocalCoord Y": 720, "P2, LocalCoord X": 320, "P2, LocalCoord Y": 240,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestDepthBounds_CountFromTheStageInTheSpaceOfTheFighter(t *testing.T) {
	ctx := Context{Consts: &Constants{width: 640, height: 480, raw: 0.5}}
	ctx.MatchInfo.Stage = &StageInfo{Numbers: map[string]float64{"playerinfo.topbound": -20, "playerinfo.botbound": 35}}
	for text, want := range map[string]float64{
		"TopBoundDist": 40, "TopBoundBodyDist": 40, "BotBoundDist": 70, "BotBoundBodyDist": 70, "GroundAngle": 0,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestDepthBounds_WithoutADepthAreZeroAndNotMinusZero(t *testing.T) {
	ctx := Context{}
	ctx.MatchInfo.Stage = &StageInfo{}
	if got := evalFloat(t, "TopBoundDist", ctx); got != 0 || math.Signbit(got) {
		t.Errorf("TopBoundDist = %v, want 0", got)
	}
}
