package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

func boxedContext() Context {
	return Context{Anims: map[int]air.Animation{0: {Frames: []air.Frame{{
		Time:  -1,
		Clsn1: []air.ClsnBox{{Left: 10, Top: -70, Right: 45, Bottom: -50}, {Left: 30, Top: -20, Right: 12, Bottom: -40}},
		Clsn2: []air.ClsnBox{{Left: -12, Top: -90, Right: 14, Bottom: 0}},
	}}}}}
}

func TestClsnVar_ReadsAnEdgeOfABox(t *testing.T) {
	ctx := boxedContext()
	for args, want := range map[string]float64{
		"Clsn1, 0, Back": 10, "Clsn1, 0, Top": -70, "Clsn1, 0, Front": 45, "Clsn1, 0, Bottom": -50,
		"Clsn1, 1, Back": 12, "Clsn1, 1, Top": -40, "Clsn1, 1, Front": 30, "Clsn1, 1, Bottom": -20,
		"Clsn2, 0, Front": 14, "Size, 0, Back": -16, "Size, 0, Front": 16, "Size, 0, Top": -60, "Size, 0, Bottom": 0,
	} {
		if got := evalFloat(t, "ClsnVar("+args+")", ctx); got != want {
			t.Errorf("ClsnVar(%s) = %v, want %v", args, got, want)
		}
	}
}

func TestClsnVar_OfNoBoxIsUndefined(t *testing.T) {
	for _, text := range []string{"ClsnVar(Clsn1, 2, Back)", "ClsnVar(Clsn1, -1, Back)", "ClsnVar(Size, 1, Top)"} {
		v, err := Evaluate(text, boxedContext())
		if err != nil || v.Kind != KindUndefined {
			t.Errorf("%s = %v, %v, want undefined", text, v, err)
		}
	}
}

func TestClsnVar_IsGivenInTheSpaceOfWhoReads(t *testing.T) {
	boxed := boxedContext()
	wide := Opponent{Valid: true, FighterState: match.FighterState{Side: match.SideP2}, Anims: boxed.Anims, Consts: &Constants{width: 640, height: 480, raw: 0.5}}
	if got := evalFloat(t, "P2, ClsnVar(Clsn1, 0, Front)", Context{P2: wide}); got != 22.5 {
		t.Errorf("ClsnVar = %v, want 22.5", got)
	}
}

func TestClsnVar_RefusesWhatIsNoBoxOrEdge(t *testing.T) {
	for _, text := range []string{"ClsnVar(Clsn3, 0, Back)", "ClsnVar(Clsn1, 0, Left)", "ClsnVar(Clsn1, 0)", "ClsnVar(Clsn1, 0, 1)"} {
		if _, err := Evaluate(text, boxedContext()); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}
