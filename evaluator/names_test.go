package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

func TestEval_NamesOfTheFighter(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.DisplayName, ctx.P2.DisplayName = "Kakou the Bold", "Kage"
	checkTriggers(t, ctx, map[string]float64{
		`DisplayName = "kakou the bold"`: 1, `p2,DisplayName = "Kage"`: 1, `p2,DisplayName != "Kage"`: 0,
		`HelperName = "ball"`: 0, `HelperName != "ball"`: 1, // no helper
	})
	ctx.IsHelper, ctx.MadeWith.Name = true, "Ball"
	checkTriggers(t, ctx, map[string]float64{`HelperName = "ball"`: 1})
}

// attackTrigger, v1.0.0, char.go:8644-8655.
func TestEval_Attack_IsTheCharactersTimesItsMultiplier(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	checkTriggers(t, ctx, map[string]float64{"Attack": 100})
	ctx.HasAttackMul, ctx.AttackMul = true, 1.2
	checkTriggers(t, ctx, map[string]float64{"Attack": 120})
}

func TestEval_SelfCommand(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.ActiveCommands = map[string]bool{"punch": true}
	checkTriggers(t, ctx, map[string]float64{`SelfCommand = "punch"`: 1, `SelfCommand != "punch"`: 0, `SelfCommand = "kick"`: 0})
}

func TestEval_TheOldNamesOfTheStagesEdges(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.MatchInfo.StageEdges = [2]float64{-100, 300}
	checkTriggers(t, ctx, map[string]float64{"StageBackEdge": 100, "StageFrontEdge": 300})
}

// SelfCommand reads the list of the state being run: the owner's for the current state of a fighter in the states of
// another, its own for a negative state it runs beside it (sys.workingState, v1.0.0, char.go:15560).
func TestEval_SelfCommand_InTheNegativeStatesOfAFighterInAnothersStatesReadsItsOwnList(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.Team = TeamInfo{Slot: 1, Size: 2}
	ctx.Players = make([]*Context, 2)
	ctx.InOpponentStates, ctx.StateOwner = true, 0
	ctx.ActiveCommands = map[string]bool{"own": true}
	ctx.OtherCommands[0] = map[string]bool{"owner": true}
	ctx.InState = true
	checkTriggers(t, ctx, map[string]float64{`SelfCommand = "owner"`: 1, `SelfCommand = "own"`: 0})
	ctx.InState = false
	checkTriggers(t, ctx, map[string]float64{`SelfCommand = "owner"`: 0, `SelfCommand = "own"`: 1})
}
