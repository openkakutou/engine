package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// facingFighters stand 30 apart: the attack box of the first frame reaches 20, that of the second 40.
func facingFighters() Context {
	body := []air.ClsnBox{{Left: -10, Top: -50, Right: 10, Bottom: 0}}
	anims := map[int]air.Animation{0: {Frames: []air.Frame{
		{Time: 2, Clsn2: body, Clsn1: []air.ClsnBox{{Left: 0, Top: -40, Right: 19, Bottom: -30}}},
		{Time: -1, Clsn2: body, Clsn1: []air.ClsnBox{{Left: 0, Top: -40, Right: 20, Bottom: -30}}},
	}}}
	ctx := Context{Anims: anims, RunOrder: 1, P2: &Context{Anims: anims, RunOrder: 2}}
	ctx.P2.Side, ctx.P2.Position, ctx.P2.Facing = match.SideP2, match.Position{X: 30}, match.FacingLeft
	ctx.P2.Team.Slot = 1
	return ctx
}

func TestClsnOverlap_CountsBoxesThatTouch(t *testing.T) {
	ctx := facingFighters()
	if got := evalFloat(t, "ClsnOverlap(Clsn1, 57, Clsn2)", ctx); got != 0 {
		t.Errorf("a box one short = %v, want 0", got)
	}
	ctx.AnimElapsed = 2
	for text, want := range map[string]float64{
		"ClsnOverlap(Clsn1, 57, Clsn2)": 1, "ClsnOverlap(Clsn2, 57, Clsn2)": 0, "ClsnOverlap(Clsn1, 99, Clsn2)": 0,
		"ClsnOverlap(Clsn1, 56, Clsn2)": 1, "enemy, ClsnOverlap(Clsn2, 56, Clsn1)": 1,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
	ctx.P2.Standby = true
	if got := evalFloat(t, "ClsnOverlap(Clsn1, 57, Clsn2)", ctx); got != 0 {
		t.Errorf("one standing by = %v, want 0", got)
	}
}

// getClsn, v1.0.0, char.go:10211-10218: the enemy that acts after shows its last frame still.
func TestClsnOverlap_ReadsTheLastFrameOfOneThatHasNotActed(t *testing.T) {
	ctx := facingFighters()
	ctx.P2.AnimElapsed, ctx.P2.Drawn = 2, DrawnAnim{Time: 1}
	if got := evalFloat(t, "ClsnOverlap(Clsn2, 57, Clsn1)", ctx); got != 0 {
		t.Errorf("before it acts = %v, want 0: its first frame", got)
	}
	ctx.RunOrder, ctx.P2.RunOrder = 2, 1
	if got := evalFloat(t, "ClsnOverlap(Clsn2, 57, Clsn1)", ctx); got != 1 {
		t.Errorf("once it has = %v, want 1: its second frame", got)
	}
}

func TestClsnOverlap_RefusesAnotherBox(t *testing.T) {
	if _, err := Evaluate("ClsnOverlap(Clsn3, 57, Clsn2)", facingFighters()); err == nil {
		t.Error("no error")
	}
}

// offsetX, v1.0.0, char.go:10141-10147: an Offset controller moves the boxes, of the other as well.
func TestClsnOverlap_FollowsTheOffsetOfTheOther(t *testing.T) {
	ctx := facingFighters()
	ctx.P2.DrawOffset = [2]float64{-1, 0}
	if got := evalFloat(t, "ClsnOverlap(Clsn1, 57, Clsn2)", ctx); got != 1 {
		t.Errorf("offset towards the reader = %v, want 1", got)
	}
}

// The boxes of a fighter read through a redirection are those of the fighter whose expression it is: its
// turn comes first, so the enemy shows its frame last drawn, not the one it will play.
func TestClsnOverlap_OfAFighterReadThroughARedirection_KnowsWhoReads(t *testing.T) {
	ctx := facingFighters()
	ctx.P2.AnimElapsed, ctx.P2.Drawn = 2, DrawnAnim{Time: 1}
	if got := evalFloat(t, "enemy, ClsnOverlap(Clsn1, 56, Clsn2)", ctx); got != 0 {
		t.Errorf("= %v, want 0: the enemy has not acted, its first frame reaches 19", got)
	}
	ctx.RunOrder, ctx.P2.RunOrder = 2, 1
	if got := evalFloat(t, "enemy, ClsnOverlap(Clsn1, 56, Clsn2)", ctx); got != 1 {
		t.Errorf("= %v, want 1: the enemy has acted, its second frame reaches 20", got)
	}
}

// The boxes ClsnOverlap compares are the changed ones: scaled by a TransformClsn, turned by its angle, or overridden
// (clsnCheck, v1.0.0, char.go:10417-10520).
func TestClsnOverlap_FollowsTheChangesOfTheBoxes(t *testing.T) {
	for _, c := range []struct {
		name      string
		elapsed   int
		changes   ClsnChanges
		kept      ClsnScaleKept
		wantTouch float64
	}{
		{"as it is", 2, ClsnChanges{}, ClsnScaleKept{}, 1},
		{"scaled by a half", 2, ClsnChanges{}, ClsnScaleKept{Mul: [2]float64{0.5, 1}, Set: true}, 0},
		{"scaled to reach it", 0, ClsnChanges{}, ClsnScaleKept{Mul: [2]float64{2, 1}, Set: true}, 1},
		{"turned by 90 degrees", 2, ClsnChanges{Angle: 90}, ClsnScaleKept{}, 0},
		{"a box that reaches it", 0, ClsnChanges{Overrides: []ClsnOverride{{Group: 1, Index: 0, Rect: [4]float64{0, -40, 40, -30}}}}, ClsnScaleKept{}, 1},
		{"its box taken away", 2, ClsnChanges{Overrides: []ClsnOverride{{Group: 1, Index: -1}}}, ClsnScaleKept{}, 0},
	} {
		ctx := facingFighters()
		ctx.AnimElapsed = c.elapsed
		ctx.ClsnChanges, ctx.ClsnScaleKept = c.changes, c.kept
		if got := evalFloat(t, "ClsnOverlap(Clsn1, 57, Clsn2)", ctx); got != c.wantTouch {
			t.Errorf("%s: %v, want %v", c.name, got, c.wantTouch)
		}
	}
}

// A fighter with no size box reads no P2BodyDist: a NaN in v1.0.0 (bodyDistX, char.go:9034-9038), an undefined value here.
func TestP2BodyDist_OfAFighterWithoutASizeBox_IsUndefined(t *testing.T) {
	ctx := facingFighters()
	ctx.ClsnChanges.Overrides = []ClsnOverride{{Group: 3, Index: -1}}
	ctx.IkemenChar = true // P2BodyDist Y is the gap between the size boxes only for one of them
	for _, expr := range []string{"P2BodyDist X", "P2BodyDist Y"} {
		if v, err := Evaluate(expr, ctx); err != nil || v.Kind != KindUndefined {
			t.Errorf("%s = %v, %v, want undefined", expr, v, err)
		}
	}
}

// The frame last drawn is that of the animation the fighter shows: one that came from another player since is another.
func TestClsnOverlap_ReadsTheCurrentFrameOfAnAnimationOfAnotherPlayerThanTheOneDrawn(t *testing.T) {
	ctx := facingFighters()
	ctx.P2.AnimElapsed, ctx.P2.Drawn = 2, DrawnAnim{Time: 1, Source: AnimSource{Anim: 1}}
	if got := evalFloat(t, "ClsnOverlap(Clsn2, 57, Clsn1)", ctx); got != 1 {
		t.Errorf("before it acts = %v, want 1: the frame it is at, the one drawn was of another player's animation", got)
	}
}
