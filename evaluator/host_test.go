package evaluator

import (
	"fmt"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

type fakeHost map[string]Value

func (h fakeHost) Number(trigger, variable string, fighter TargetRef) Value {
	return h[fmt.Sprintf("%s %s %d", trigger, variable, fighter.Slot)]
}

func (h fakeHost) Text(trigger, variable string) string { return trigger + " " + variable }

func (h fakeHost) Sound(fighter TargetRef, channel int, variable string) (Value, bool) {
	v, ok := h[fmt.Sprintf("sound %d %s %d", channel, variable, fighter.Slot)]
	return v, ok
}

func TestEval_TheHostAnswersForWhatItHolds(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	ctx.P2.Side = match.SideP2
	ctx.MatchInfo.Host = fakeHost{
		"introstate  0": intValue(2), "outrostate  0": intValue(3), "bgmvar volume 0": intValue(80),
		"fightscreenvar round.over.time 0": intValue(210),
		"motifvar info.any 0":              intValue(7), "gamevar introtime 0": intValue(11), "analog leftx 1": floatValue(.5),
		"sound 2 group 0": intValue(1), "sound -1 isplaying 0": boolValue(true),
	}
	checkTriggers(t, ctx, map[string]float64{
		"IntroState": 2, "OutroState": 3, "BGMVar(volume)": 80, "FightScreenVar(round.over.time)": 210,
		"MotifVar(info.any)": 7, "GameVar(introtime)": 11,
		"Analog(leftx)": 0, "p2,Analog(leftx)": .5,
		"SoundVar(1 + 1, group)": 1, "SoundVar(3, group)": -1, "SoundVar(3, freqmul)": 1, "SoundVar(-1, isplaying)": 1,
		`BGMVar(filename) = "bgmvar filename"`: 1, `BGMVar(filename) = "BGMVar Filename"`: 0, `FightScreenVar(info.name) != "other"`: 1, `p2,FightScreenVar(info.name) = "other"`: 0,
	})
}

func TestEval_WithoutAHost_EveryOneIsNothing(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	for name, variables := range hostVariables {
		for _, variable := range variables.numbers {
			expr := name
			if variable != "" {
				expr += "(" + variable + ")"
			}
			checkTriggers(t, ctx, map[string]float64{expr: 0})
		}
	}
	checkTriggers(t, ctx, map[string]float64{"SoundVar(0, number)": -1, `BGMVar(filename) = "a.mp3"`: 0, `Shader = "burn"`: 0, `Shader != "burn"`: 1})
}

func TestEval_AnUnknownVariableOfTheHost_IsAnError(t *testing.T) {
	ctx := duel(t, 0, match.FacingRight, 10, match.FacingLeft)
	for _, expr := range []string{"BGMVar(tempo)", "MotifState(lunch)", "SoundVar(0, colour)", "SoundVar(0)", `BGMVar(volume) = "80"`, "IkemenVersion(beta)", "Alpha both", "GameVar(speed)"} {
		if _, err := Evaluate(expr, ctx); err == nil {
			t.Errorf("%s is read", expr)
		}
	}
}
