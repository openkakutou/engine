package evaluator

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/combat"
)

// hitDefContext is a fighter whose HitDef writes written, filled as its controller fills it, for the states of an Ikemen GO
// character.
func hitDefContext(written map[string]string) Context {
	ctx := Context{IkemenChar: true}
	ctx.HitDef = hitDefWritten(&ctx, written, true)
	return ctx
}

// hitDefWritten is the HitDef value of ctx for written, run by the states of an Ikemen GO character or not.
func hitDefWritten(ctx *Context, written map[string]string, ikemen bool) *HitDef {
	attr, _ := ParseAttr(written["attr"], true)
	input := ctx.FillInput(attr, false, ikemen)
	return &HitDef{Written: written, Attr: attr, Params: combat.ResolveHitDef(written, written["damage"], input), GuardDist: [2]float64{120, 10}}
}

func TestHitDefVar_ReadsWhatTheHitDefWrites(t *testing.T) {
	ctx := hitDefContext(map[string]string{
		"attr": "S, NA", "damage": "45, 6", "hitflag": "MA", "guardflag": "L", "hitsound": "S5,3", "guardsound": "6, 1", "id": "12",
		"p1stateno": "300", "p2stateno": "310", "pausetime": "8, 9", "priority": "5, Miss", "sparkno": "S8210", "guard.sparkno": "41",
		"sparkxy": "-10, -70", "xaccel": "0.5", "yaccel": "0.25", "zaccel": "2", "ground.velocity": "-6, -3, 1", "air.velocity": "-4, -5, 2",
		"fall.xvelocity": "-2", "fall.yvelocity": "-6", "fall.zvelocity": "3", "guard.dist.height": "50", "guard.dist.depth": "7, -1",
	})
	for text, want := range map[string]float64{
		"HitDamage": 45, "GuardDamage": 6, "HitSound.Group": 5, "HitSound.Number": 3, "GuardSound.Group": 6, "GuardSound.Number": 1,
		"ID": 12, "P1StateNo": 300, "P2StateNo": 310, "PauseTime": 8, "ShakeTime": 9, "Guard.PauseTime": 8, "Guard.ShakeTime": 9,
		"Priority": 5, "SparkNo": 8210, "Guard.SparkNo": 41, "SparkX": -10, "SparkY": -70, "XAccel": 0.5, "YAccel": 0.25, "ZAccel": 2,
		"Ground.Velocity.X": -6, "Ground.Velocity.Y": -3, "Ground.Velocity.Z": 1, "Air.Velocity.X": -4, "Air.Velocity.Y": -5, "Air.Velocity.Z": 2,
		"Down.Velocity.X": -4, "Down.Velocity.Y": -5, "Down.Velocity.Z": 2, "Guard.Velocity.X": -6, "Guard.Velocity.Y": 0, "Guard.Velocity.Z": 1,
		"AirGuard.Velocity.X": -6, "AirGuard.Velocity.Y": -2.5, "AirGuard.Velocity.Z": 3,
		"Ground.CornerPush.VelOff": -6, "AirGuard.CornerPush.VelOff": -6,
		"Fall.XVelocity": -2, "Fall.YVelocity": -6, "Fall.ZVelocity": 3,
		"Guard.Dist.Width.Front": 120, "Guard.Dist.Width.Back": 10, "Guard.Dist.Height.Top": 50, "Guard.Dist.Height.Bottom": 0,
		"Guard.Dist.Depth.Top": 7, "Guard.Dist.Depth.Bottom": 4,
	} {
		if got := evaluated(t, "HitDefVar("+text+")", ctx); got.Number != want {
			t.Errorf("HitDefVar(%s) = %v, want %v", text, got, want)
		}
	}
	for text, want := range map[string]float64{"HitFlag = A": 1, "HitFlag = D": 0, "HitFlag != MA": 0, "GuardFlag = M": 1, "GuardFlag = H": 0} {
		name, comparison := text[:len("HitFlag")], text[len("HitFlag"):]
		if text[0] == 'G' {
			name, comparison = "GuardFlag", text[len("GuardFlag"):]
		}
		if got := evaluated(t, "HitDefVar("+name+")"+comparison, ctx); got.Number != want {
			t.Errorf("HitDefVar(%s)%s = %v, want %v", name, comparison, got, want)
		}
	}
}

// HitDef.reset, v1.0.0, char.go:685-829.
func TestHitDefVar_WithoutAHitDefReadsAnEmptyOne(t *testing.T) {
	ctx := hitDefContext(nil)
	for text, want := range map[string]float64{
		"HitDamage": 0, "HitSound.Group": -1, "HitSound.Number": 0, "ID": 0, "P1StateNo": -1, "Priority": 4, "SparkNo": 2, "Guard.SparkNo": 40,
		"YAccel": float64(float32(0.35)), "Fall.YVelocity": -4.5, "Guard.Dist.Height.Top": 1000,
	} {
		if got := evaluated(t, "HitDefVar("+text+")", ctx); got.Number != want {
			t.Errorf("HitDefVar(%s) = %v, want %v", text, got, want)
		}
	}
	for _, text := range []string{"Fall.XVelocity", "Air.CornerPush.VelOff", "Down.Velocity.X", "Guard.Velocity.X", "Guard.Velocity.Z", "AirGuard.Velocity.Y"} {
		if got := evaluated(t, "HitDefVar("+text+")", ctx); got.Kind != KindUndefined {
			t.Errorf("HitDefVar(%s) = %v, want undefined", text, got)
		}
	}
}

func TestHitDefVar_RefusesWhatItCannotRead(t *testing.T) {
	for _, text := range []string{"HitDefVar(Damage)", "HitDefVar(HitFlag)", "HitDefVar(HitFlag) = 3", "HitDefVar"} {
		if _, err := Evaluate(text, Context{}); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}

// A HitDef is read with the version it was run with, not the one the fighter has when HitDefVar asks: an Ikemen GO
// character reading the HitDef a MUGEN character's states ran has 1.3 times guard.velocity as its corner push
// (finalizeParams, v1.0.0, char.go:919-925).
func TestHitDefVar_ReadsTheCornerPushWithTheVersionTheHitDefWasRunWith(t *testing.T) {
	ctx := hitDefContext(map[string]string{"attr": "S, NA", "ground.velocity": "-5", "guard.velocity": "-6"})
	ctx.HitDef = hitDefWritten(&ctx, ctx.HitDef.Written, false)
	if got := evaluated(t, "HitDefVar(Ground.CornerPush.VelOff)", ctx); math.Abs(got.Number+7.8) > 1e-5 {
		t.Errorf("HitDefVar(Ground.CornerPush.VelOff) = %v, want -7.8", got)
	}
}
