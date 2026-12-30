package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
)

func TestAnimElemVar_ReadsTheElementShown(t *testing.T) {
	half, turned := 0.5, 30.0
	ctx := Context{Anim: 200, AnimElapsed: 3, Anims: map[int]air.Animation{200: {Frames: []air.Frame{
		{Group: 200, Image: 0, X: 1, Y: 2, Time: 3},
		{Group: 200, Image: 1, X: 5, Y: -6, Time: 4, Flip: "HV", Blend: "AS200D100", XScale: &half, Angle: &turned, Clsn1: make([]air.ClsnBox, 1), Clsn2: make([]air.ClsnBox, 2)},
	}}}}
	for text, want := range map[string]float64{
		"AnimElemVar(Group)": 200, "AnimElemVar(Image)": 1, "AnimElemVar(Time)": 4,
		"AnimElemVar(XOffset)": -5, "AnimElemVar(YOffset)": 6, "AnimElemVar(HFlip)": 1, "AnimElemVar(VFlip)": 1,
		"AnimElemVar(AlphaSource)": 200, "AnimElemVar(AlphaDest)": 100,
		"AnimElemVar(XScale)": 0.5, "AnimElemVar(YScale)": 1, "AnimElemVar(Angle)": 30,
		"AnimElemVar(NumClsn1)": 1, "AnimElemVar(NumClsn2)": 2,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
	ctx.AnimElapsed = 0
	if got := evalFloat(t, "AnimElemVar(NumClsn1)", ctx); got != 0 {
		t.Errorf("NumClsn1 of the first element = %v, want 0", got)
	}
}

func TestAnimElemVar_IsUndefinedWithoutAnAnimation(t *testing.T) {
	v, err := Evaluate("AnimElemVar(Group)", Context{})
	if err != nil || v.Kind != KindUndefined {
		t.Errorf("got %v, %v, want undefined", v, err)
	}
}

func TestHitByAttr_AsksTheSlotsAndTheUnhittableTime(t *testing.T) {
	throws, err := ParseAttr("SCA, AT", false)
	if err != nil {
		t.Fatal(err)
	}
	guarded := Context{}
	guarded.HitBy[1] = HitBySlot{Attr: throws &^ attrStateTypes, Time: 5, Not: true}
	for _, tt := range []struct {
		text string
		ctx  Context
		want float64
	}{
		{"HitByAttr(S, NA)", guarded, 1},
		{"HitByAttr(S, NT)", guarded, 0},
		{"HitByAttr(SCA, NA, NT)", guarded, 0},
		{"HitByAttr(S, NA)", Context{UnhittableTime: 1}, 0},
	} {
		if got := evalFloat(t, tt.text, tt.ctx); got != tt.want {
			t.Errorf("%s = %v, want %v", tt.text, got, tt.want)
		}
	}
}

func TestNameArguments_AnUnknownOneIsAnError(t *testing.T) {
	for _, text := range []string{"AnimElemVar(nosuch)", "MoveHitVar(nosuch)", "HitByAttr(X, NA)"} {
		if _, err := Evaluate(text, Context{}); err == nil {
			t.Errorf("%s was read", text)
		}
	}
}

func TestMoveHitVar_ReadsTheLastHit(t *testing.T) {
	ctx := Context{CornerVelOff: -2.5, MoveHit: MoveHit{Frame: true, PlayerID: 57, Slot: 1, Power: 30, Spark: [2]float64{12, -40}, Targets: 2}}
	for text, want := range map[string]float64{
		"MoveHitVar(Frame)": 1, "MoveHitVar(Overridden)": 0, "MoveHitVar(PlayerID)": 57, "MoveHitVar(ID)": 57,
		"MoveHitVar(PlayerNo)": 2, "MoveHitVar(Power)": 30, "MoveHitVar(SparkX)": 12, "MoveHitVar(SparkY)": -40,
		"MoveHitVar(UniqHit)": 2, "MoveHitVar(CornerPush.VelOff)": -2.5,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}
