package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// explodSub (compiler_functions.go:862-1146): an Explod evaluates every parameter, angle among them, in one order, its
// random between pos and vel. The hit sparks of a corpus character turn by angle = random%180, a draw the
// real program makes at each.
func TestApplyController_AnExplodDrawsForEveryParameterInTheCompilersOrder(t *testing.T) {
	const seed = 4242
	draws := func(n int) (values [5]float64, last int32) {
		ctx := evaluator.Context{RandSeed: seed}
		for i := range n {
			v, err := evaluator.EvaluateMut("Random", &ctx)
			if err != nil {
				t.Fatal(err)
			}
			values[i] = v.Number
		}
		return values, ctx.RandSeed
	}
	ctx := evaluator.Context{RandSeed: seed}
	// The controller runs again and again: a second Explod draws as the first one did.
	other := evaluator.Context{RandSeed: 99}
	ctrl := cns.Controller{Type: "Explod", Parameters: map[string]string{
		"anim": "S10+random", "pos": "random, 0", "random": "4", "angle": "random%180", "removetime": "random",
	}}
	for _, c := range []*evaluator.Context{&other, &ctx} {
		if _, err := ApplyController(ctrl, c, nil); err != nil {
			t.Fatal(err)
		}
	}
	want, last := draws(5)
	if ctx.RandSeed != last {
		t.Fatalf("seed %d after the Explod, want %d: five draws (pos, random, removetime, anim, angle)", ctx.RandSeed, last)
	}
	e := ctx.NewExplods[0]
	// random = 4 moves pos by up to 2 either way.
	if d := e.Pos[0] - want[0]; d < -2 || d > 2 {
		t.Errorf("pos %v, want %v within 2", e.Pos[0], want[0])
	}
	if e.RemoveTime != int(want[2]) || e.Anim != 10+int(want[3]) {
		t.Errorf("removetime %d and anim %d, want %v and %v", e.RemoveTime, e.Anim, want[2], 10+want[3])
	}
}

// Without a postype an Explod is placed on the screen for an Ikemen GO character as for a MUGEN 1.1 one, by
// its character for one before: seen in v1.0.0 with ExplodVar, x 30 against -40 for a pos of 30 from a
// character at -70 (bytecode.go:6202-6205, compiler.go:8152-8156).
func TestExplod_TheDefaultPosType(t *testing.T) {
	for _, c := range []struct {
		ikemen  bool
		version [2]int
		want    string
	}{{false, [2]int{0, 5}, "p1"}, {false, [2]int{1, 0}, "p1"}, {false, [2]int{1, 1}, ""}, {true, [2]int{1, 1}, ""}} {
		ctx := &evaluator.Context{IkemenChar: c.ikemen, MugenVersion: c.version}
		if err := applyExplod(cns.Controller{Type: "Explod", Parameters: map[string]string{"anim": "1", "pos": "30, 0"}}, ctx, ctx); err != nil {
			t.Fatal(err)
		}
		if got := ctx.NewExplods[0].PosType; got != c.want {
			t.Errorf("Ikemen GO %v, version %v: postype %q, want %q", c.ikemen, c.version, got, c.want)
		}
	}
}

// The letter of the file goes before a trigger too (getDataPrefix, v1.0.0, compiler.go:6071-6115): the
// "sIfElse(...), 10 + Random" of a projectile's hitsound draws when it is thrown (ash-xiii-moves-1, tick 1361).
func TestResolveHitDef_APrefixBeforeATriggerIsAFile(t *testing.T) {
	ctx := evaluator.Context{RandSeed: 1234}
	resolved := ResolveHitDef(controller("HitDef", "hitsound", "sIfElse(1, 310, 300), 10 + 0 * Random", "sparkno", "FAbs(-2)"), &ctx)
	if got := resolved.Parameters["hitsound"]; got != "s310,10" {
		t.Errorf("hitsound = %q, want s310,10", got)
	}
	if got := resolved.Parameters["sparkno"]; got != "F2" {
		t.Errorf("sparkno = %q, want F2", got)
	}
	if ctx.RandSeed == 1234 {
		t.Error("Random was not drawn")
	}
}

// A HitDef is the fighter's as soon as it runs: the controllers after it read its attr
// (homer-vs-computer-riesz, tick 710).
func TestHitDef_ItsAttrIsReadByTheControllersAfterIt(t *testing.T) {
	ctx := evaluator.Context{MoveType: 'A'}
	if _, err := ApplyController(controller("HitDef", "attr", "S, HP"), &ctx, nil); err != nil {
		t.Fatal(err)
	}
	got, err := evaluator.Evaluate("HitDefAttr = SCA, HP", ctx)
	if err != nil || !got.Bool() {
		t.Errorf("HitDefAttr = SCA, HP: %v (%v), want true", got, err)
	}
}

// The letter of a file is one only before a number or a trigger (getDataPrefix, v1.0.0, compiler.go:6071-6115): the
// first letter of a trigger is not. Joker's Explod is of animation stateno+1.
func TestApplyController_AnAnimationNumberMayBeginWithATrigger(t *testing.T) {
	for _, tt := range []struct {
		anim              string
		number            int
		common, pauseOwns bool
	}{
		{"stateno+1", 201, false, false},
		{"floor(3.5)", 3, false, false},
		{"S stateno", 200, false, true},
		{"sstateno", 200, false, true},
		{"Ffloor(3.5)", 3, true, false},
	} {
		ctx := evaluator.Context{}
		ctx.StateNo = 200
		for _, kind := range []string{"Explod", "SuperPause"} {
			ctrl := cns.Controller{Type: kind, Parameters: map[string]string{"anim": tt.anim}}
			if _, err := ApplyController(ctrl, &ctx, nil); err != nil {
				t.Fatalf("%s, anim = %s: %v", kind, tt.anim, err)
			}
		}
		if e := ctx.NewExplods[0]; e.Anim != tt.number || e.Common != tt.common {
			t.Errorf("Explod, anim = %s: %d (common %v), want %d (%v)", tt.anim, e.Anim, e.Common, tt.number, tt.common)
		}
		// Without a letter a SuperPause's is the common file's.
		if p := ctx.SuperPause; p.Anim != tt.number || p.AnimCommon == tt.pauseOwns {
			t.Errorf("SuperPause, anim = %s: %d (common %v), want %d (%v)", tt.anim, p.Anim, p.AnimCommon, tt.number, !tt.pauseOwns)
		}
	}
}

// The value of a GameMakeAnim is optional: without it, the fighter's own animation 0 is shown (v1.0.0,
// compiler_functions.go:1181-1192, bytecode.go:7214-7271).
func TestApplyController_AGameMakeAnimWithoutValueShowsAnimation0(t *testing.T) {
	ctx := evaluator.Context{}
	if _, err := ApplyController(cns.Controller{Type: "GameMakeAnim", Parameters: map[string]string{"pos": "3, 4"}}, &ctx, nil); err != nil {
		t.Fatal(err)
	}
	if len(ctx.NewExplods) != 1 || ctx.NewExplods[0].Anim != 0 || ctx.NewExplods[0].Common {
		t.Errorf("explods %+v, want the fighter's own animation 0", ctx.NewExplods)
	}
}
