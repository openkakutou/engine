package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/hitdetect"
)

func overridden(ctx Context, overrides ...ClsnOverride) Context {
	ctx.ClsnChanges.Overrides = overrides
	return ctx
}

// An OverrideClsn changes the boxes of a group as getClsn does (char.go:10211-10290): a rect of zeros takes the box away
// (every box with index -1), an index -1 writes every box, an index past the last adds one, any other writes that one.
func TestClsnVar_AnOverride_ChangesTheBoxesOfItsGroup(t *testing.T) {
	for _, c := range []struct {
		name      string
		overrides []ClsnOverride
		read      string
		want      float64
		undefined bool
	}{
		{"an index written", []ClsnOverride{{Group: 1, Index: 0, Rect: [4]float64{1, 2, 3, 4}}}, "Clsn1, 0, Front", 3, false},
		{"the others stay", []ClsnOverride{{Group: 1, Index: 0, Rect: [4]float64{1, 2, 3, 4}}}, "Clsn1, 1, Front", 30, false},
		{"another group stays", []ClsnOverride{{Group: 1, Index: 0, Rect: [4]float64{1, 2, 3, 4}}}, "Clsn2, 0, Front", 14, false},
		{"all of them", []ClsnOverride{{Group: 1, Index: -1, Rect: [4]float64{1, 2, 3, 4}}}, "Clsn1, 1, Top", 2, false},
		{"one added", []ClsnOverride{{Group: 2, Index: 5, Rect: [4]float64{5, 6, 7, 8}}}, "Clsn2, 1, Bottom", 8, false},
		{"one taken away", []ClsnOverride{{Group: 1, Index: 0}}, "Clsn1, 0, Front", 30, false},
		{"all taken away", []ClsnOverride{{Group: 1, Index: -1}}, "Clsn1, 0, Front", 0, true},
		{"the size box", []ClsnOverride{{Group: 3, Index: 0, Rect: [4]float64{-9, -8, 9, 0}}}, "Size, 0, Top", -8, false},
		{"a size box taken away", []ClsnOverride{{Group: 3, Index: 0}}, "Size, 0, Top", 0, true},
		{"in order", []ClsnOverride{{Group: 1, Index: -1}, {Group: 1, Index: 0, Rect: [4]float64{1, 2, 3, 4}}}, "Clsn1, 0, Front", 3, false},
	} {
		v, err := Evaluate("ClsnVar("+c.read+")", overridden(boxedContext(), c.overrides...))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if c.undefined != (v.Kind == KindUndefined) || (!c.undefined && v.Float() != c.want) {
			t.Errorf("%s: ClsnVar(%s) = %v, want %v (undefined %v)", c.name, c.read, v, c.want, c.undefined)
		}
	}
}

// A TransformClsn scale multiplies the scale of the boxes, the angle turns them, and both are read by ClsnSpace, which
// the boxes are put in the common space with.
func TestContext_ClsnSpace_FollowsATransformClsn(t *testing.T) {
	ctx := Context{}
	plain := ctx.ClsnSpace()
	ctx.ClsnScaleKept = ClsnScaleKept{Mul: [2]float64{2, 0.5}, Set: true}
	ctx.ClsnChanges = ClsnChanges{Angle: 30}
	got := ctx.ClsnSpace()
	want := hitdetect.Space{Pos: plain.Pos, Anim: plain.Anim, XScale: plain.XScale * 2, YScale: plain.YScale * 0.5, Angle: 30}
	if got != want {
		t.Errorf("space %+v, want %+v", got, want)
	}
}

// A scale that was never written leaves the space as it is (1 times 1).
func TestContext_ClsnSpace_WithoutATransformClsn_IsUnchanged(t *testing.T) {
	ctx := Context{}
	if got := ctx.ClsnSpace(); got.XScale != 1 || got.YScale != 1 || got.Angle != 0 {
		t.Errorf("space %+v, want the scales at 1 and no angle", got)
	}
}
