package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

func TestStageEdgeDist_CountsInTheReadersLengths(t *testing.T) {
	ctx := &Context{LocalScl: 0.25, MatchInfo: MatchInfo{StageEdges: [2]float64{-270, 270}}}
	ctx.Position.X, ctx.Facing = -100, match.FacingRight
	for text, want := range map[string]float64{"StageBackEdgeDist": 980, "StageFrontEdgeDist": 1180} {
		if got := evalFloat(t, text, *ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestIsAsserted_AnUnknownFlagIsAnError(t *testing.T) {
	if _, err := Evaluate("IsAsserted(nosuchflag)", Context{}); err == nil {
		t.Error("IsAsserted(nosuchflag) was read")
	}
}

func TestDecisiveRound_IsOfTheSideOfThePlayer(t *testing.T) {
	ctx := &Context{MatchInfo: MatchInfo{DecisiveRound: [2]bool{false, true}}}
	ctx.Team.Slot = 3
	if got := evalInt(t, "DecisiveRound", ctx); got != 1 {
		t.Errorf("DecisiveRound of player 4 = %v, want 1", got)
	}
}
