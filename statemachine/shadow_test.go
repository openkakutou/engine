package statemachine

import (
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// ModifyShadow and ModifyReflection set, for the tick, each parameter they write
// (bytecode.go:16570-16700): color and intensity clamped to 0-255, keeptransform 0 drops
// the transform, the offset and window as written, an anim with a prefix.
func TestModifyShadowAndReflection_SetWhatTheyWrite(t *testing.T) {
	var ctx evaluator.Context
	apply := func(typ string, params map[string]string) {
		t.Helper()
		if _, err := ApplyController(cns.Controller{Type: typ, Parameters: params}, &ctx, nil); err != nil {
			t.Fatal(err)
		}
	}
	apply("ModifyShadow", map[string]string{"color": "300, 20", "intensity": "-5", "keeptransform": "0", "offset": "3, -4", "window": "1, 2, 3, 4",
		"xscale": "0.5", "yscale": "-0.25", "xshear": "0.125", "angle": "15", "projection": "1", "focallength": "100", "anim": "F5002", "animelem": "3", "animplayerno": "2"})
	s := ctx.Shadow
	want := evaluator.ShadowModifiers{HasColor: true, Color: [3]int{255, 20, 0}, HasIntensity: true, Intensity: 0, DropTransform: true,
		Offset: [2]float64{3, -4}, Window: [4]float64{1, 2, 3, 4}, XScale: 0.5, YScale: -0.25, XShear: 0.125, Angle: 15,
		HasProjection: true, Projection: 1, FocalLength: 100, HasAnim: true, AnimFFX: "f", AnimNo: 5002, AnimElem: 3, AnimPlayerNo: 2}
	if s != want {
		t.Errorf("ModifyShadow: %+v, want %+v", s, want)
	}
	if ctx.Reflection != (evaluator.ShadowModifiers{}) {
		t.Errorf("ModifyShadow touched the reflection: %+v", ctx.Reflection)
	}
	apply("ModifyReflection", map[string]string{"intensity": "90", "offset": "0, 7"})
	if r := ctx.Reflection; !r.HasIntensity || r.Intensity != 90 || r.Offset != [2]float64{0, 7} || r.HasColor {
		t.Errorf("ModifyReflection: %+v, want intensity 90, offset 0,7 and no color", r)
	}
	// A parameter not written leaves what an earlier one set.
	apply("ModifyShadow", map[string]string{"offset": "9, 9"})
	if ctx.Shadow.Offset != [2]float64{9, 9} || ctx.Shadow.XScale != 0.5 {
		t.Errorf("a second ModifyShadow: %+v, want offset 9,9 and the xscale kept", ctx.Shadow)
	}
}
