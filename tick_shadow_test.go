package engine

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// An Explod's shadow (r, g, b) and reflection, and a ModifyExplod's, are on the
// explod for the host (char.go:2496-2535, bytecode.go:6922-6935, 7449-7470): no shadow
// and a reflection that follows it (-1) by default, a black shadow meaning none.
func TestTick_AnExplodsShadowAndReflectionAreOnTheExplodAndModifiable(t *testing.T) {
	plain := firstExplod(t, explodProgram(nil))
	if plain.HasShadow() || plain.HasReflection() || plain.Reflection != -1 {
		t.Errorf("default: shadow %v reflection %d, want none and -1", plain.Shadow, plain.Reflection)
	}
	e := firstExplod(t, explodProgram(map[string]string{"shadow": "10, 20, 30", "trans": "addalpha", "alpha": "200, 100"}))
	alpha, fromFrame := e.ShadowAlpha()
	if _, fromFrame := plain.ShadowAlpha(); !fromFrame {
		t.Error("an explod without Trans takes its shadow alpha from its frame")
	}
	if e.Shadow != [3]int{10, 20, 30} || !e.HasShadow() || !e.HasReflection() || alpha != 155 || fromFrame {
		t.Errorf("shadow %v (has %v) reflection %v alpha %d, want 10 20 30, a shadow with its reflection, alpha 155", e.Shadow, e.HasShadow(), e.HasReflection(), alpha)
	}
	r := firstExplod(t, explodProgram(map[string]string{"reflection": "1"}))
	if r.HasShadow() || !r.HasReflection() {
		t.Errorf("reflection 1 alone: shadow %v reflection %v, want a reflection without a shadow", r.HasShadow(), r.HasReflection())
	}
	modify := ctrlWith("ModifyExplod", "Time = 1", map[string]string{"id": "3", "shadow": "5, 6", "reflection": "0"})
	prog := explodProgram(map[string]string{"anim": "101", "removetime": "-1", "id": "3", "bindtime": "0", "shadow": "1, 2, 3"}, modify)
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	m := all[2].Explods[match.SideP1][0]
	if m.Shadow != [3]int{5, 6, 3} || m.Reflection != 0 || m.HasReflection() {
		t.Errorf("modified: shadow %v reflection %d, want 5 6 3 (two values written) and reflection 0", m.Shadow, m.Reflection)
	}
}

// A Projectile's projshadow and projreflection are on the projectile (char.go:3352-3385).
func TestTick_AProjectilesShadowAndReflectionAreOnTheProjectile(t *testing.T) {
	for _, tc := range []struct {
		params                map[string]string
		shadow                [3]int
		hasShadow, hasReflect bool
	}{
		{map[string]string{}, [3]int{}, false, false},
		{map[string]string{"projshadow": "40, 50, 60"}, [3]int{40, 50, 60}, true, true},
		{map[string]string{"projshadow": "40, 50, 60", "projreflection": "0"}, [3]int{40, 50, 60}, true, false},
		{map[string]string{"projreflection": "1"}, [3]int{}, false, true},
	} {
		params := map[string]string{"projid": "1", "projanim": "101", "velocity": "0, 0", "projremovetime": "-1"}
		for k, v := range tc.params {
			params[k] = v
		}
		prog := spawnerProgram(nil)
		prog.States[0] = cns.StateDef{Number: 0, Type: cns.StateTypeStanding, Ctrl: true, Controllers: []cns.Controller{ctrlWith("Projectile", "Time = 0", params)}}
		state, progs, rts := projMatch(t, prog, 900)
		_, all := runProj(t, state, progs, rts, 1)
		ps := all[0].Projectiles[match.SideP1]
		if len(ps) != 1 {
			t.Fatalf("%v: %d projectiles, want 1", tc.params, len(ps))
		}
		if ps[0].Shadow != tc.shadow || ps[0].HasShadow() != tc.hasShadow || ps[0].HasReflection() != tc.hasReflect {
			t.Errorf("%v: shadow %v (has %v) reflection %v, want %v, %v, %v", tc.params, ps[0].Shadow, ps[0].HasShadow(), ps[0].HasReflection(), tc.shadow, tc.hasShadow, tc.hasReflect)
		}
	}
}

// ModifyShadow lasts the tick it ran in: the modifiers go back to nothing at the next
// unfrozen tick (char.go:12443-12466).
func TestTick_AModifyShadowLastsOneTick(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("ModifyShadow", "Time = 0", map[string]string{"intensity": "90"}))
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	if got := all[0].Fighters[match.SideP1].Context.Shadow; !got.HasIntensity || got.Intensity != 90 {
		t.Errorf("tick 1: %+v, want intensity 90", got)
	}
	if got := all[1].Fighters[match.SideP1].Context.Shadow; got != (evaluator.ShadowModifiers{}) {
		t.Errorf("tick 2: %+v, want none", got)
	}
}

// A helper's own size.shadowoffset is read like the player's (a helper's size.* are
// its constants): Const(size.shadowoffset) reads what the Helper controller wrote.
func TestTick_AHelpersSizeShadowOffsetIsItsOwn(t *testing.T) {
	prog := spawnerProgram(map[string]string{"size.shadowoffset": "7"})
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 2)
	h := all[1].Helpers[match.SideP1][0].Context
	if got := h.Consts.Lookup("size.shadowoffset").Float(); got != 7 {
		t.Errorf("helper size.shadowoffset = %v, want 7", got)
	}
}

// The alpha of a fighter's shadow is 255 less the destination alpha of its Trans, and a
// hit fighter shakes on every other tick of its state against its facing.
func TestContext_ShadowAlphaAndHitShakeOffset(t *testing.T) {
	var c evaluator.Context
	if c.ShadowAlpha() != 255 {
		t.Errorf("default shadow alpha %d, want 255", c.ShadowAlpha())
	}
	c.Trans, c.TransAlpha = "add", [2]int{255, 100}
	if c.ShadowAlpha() != 155 {
		t.Errorf("shadow alpha %d, want 155", c.ShadowAlpha())
	}
	c.GetHit.HitShakeTime, c.Facing = 3, match.FacingRight
	c.Time = 1
	if got := c.HitShakeOffset(); got != -1 {
		t.Errorf("odd tick facing right: %v, want -1", got)
	}
	c.Facing = match.FacingLeft
	if got := c.HitShakeOffset(); got != 1 {
		t.Errorf("odd tick facing left: %v, want 1", got)
	}
	c.Time = 2
	if got := c.HitShakeOffset(); got != 0 {
		t.Errorf("even tick: %v, want 0", got)
	}
}

// Without a Trans controller the shadow's alpha comes from the destination alpha of the
// blend of the frame shown (anim.go:1726-1730; the tokens of anim.go:100-170).
func TestContext_ShadowAlphaOfAFrameBlend(t *testing.T) {
	for blend, want := range map[string]int{"": 255, "A": 0, "A1": 127, "AS128D64": 191, "AS": 255, "S": 0, "SA": 0, "SS": 0, "SS200D100": 155, "SAS": 0} {
		if got := evaluator.FrameDstAlpha(air.BlendMode(blend)); 255-got != want {
			t.Errorf("blend %q: shadow alpha %d, want %d", blend, 255-got, want)
		}
	}
	anim := air.Animation{Number: 1, Frames: []air.Frame{{Time: 3}, {Time: 3, Blend: "AS128D64"}}}
	c := evaluator.Context{Anim: 1, Anims: map[int]air.Animation{1: anim}, AnimElapsed: 4}
	if got := c.ShadowAlpha(); got != 191 {
		t.Errorf("second frame of the animation: alpha %d, want 191", got)
	}
}

// The modifiers are reset each tick, a tick in a hit pause included (char.go:12437-12470):
// a ModifyShadow that ran before the pause does not outlive the tick after it.
func TestTick_AModifyShadowIsResetDuringAHitPause(t *testing.T) {
	prog := orderProgram(nil, ctrlWith("ModifyShadow", "Time = 0", map[string]string{"intensity": "90"}))
	state, progs, rts := projMatch(t, prog, 900)
	all := runProjWith(t, state, progs, rts, []evaluator.Camera{{}, {}}, func(tick int, _ *match.MatchState, r *[2]FighterRuntime) {
		if tick == 2 {
			r[match.SideP1].HitPause = 3
		}
	})
	if got := all[0].Fighters[match.SideP1].Context.Shadow; !got.HasIntensity {
		t.Fatalf("tick 1: %+v, want intensity 90", got)
	}
	if got := all[1].Fighters[match.SideP1].Context.Shadow; got != (evaluator.ShadowModifiers{}) {
		t.Errorf("tick 2 (hit pause): %+v, want none", got)
	}
}
