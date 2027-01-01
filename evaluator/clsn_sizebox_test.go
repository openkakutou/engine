package evaluator

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// The P2BodyDist of fighters whose size boxes an OverrideClsn replaced is the gap between those boxes, read from the
// front of the reader and from the front or the back of the other (bodyDistX and bodyDistY, v1.0.0, char.go:9021-9072).
func TestP2BodyDist_OfOverriddenSizeBoxes_IsTheGapBetweenThem(t *testing.T) {
	for _, c := range []struct {
		name      string
		oppX      float64
		oppY      float64
		oppFacing match.Facing
		expr      string
		want      float64
	}{
		{"X, the other faces it: its front", 100, 0, match.FacingLeft, "P2BodyDist X", 100 - 30 - 15},
		{"X, the other turns its back: its back", 100, 0, match.FacingRight, "P2BodyDist X", 100 - 30 - 5},
		{"Y, the other above", 100, 200, match.FacingLeft, "P2BodyDist Y", 80 - 200},
		{"Y, the other below", 100, -100, match.FacingLeft, "P2BodyDist Y", 40},
		{"Y, the boxes face each other", 100, 50, match.FacingLeft, "P2BodyDist Y", 0},
	} {
		ctx := duel(t, 0, match.FacingRight, c.oppX, c.oppFacing)
		ctx.IkemenChar = true // P2BodyDist Y is the gap between the size boxes only for one of them
		ctx.P2.Position.Y = c.oppY
		ctx.ClsnChanges.Overrides = []ClsnOverride{{Group: 3, Index: -1, Rect: [4]float64{-10, -80, 30, 0}}}
		ctx.P2.ClsnChanges.Overrides = []ClsnOverride{{Group: 3, Index: -1, Rect: [4]float64{-5, -60, 15, 0}}}
		if got := evalFloat(t, c.expr, ctx); got != c.want {
			t.Errorf("%s: %s = %v, want %v", c.name, c.expr, got, c.want)
		}
	}
}

// ClsnOverlap(Size, id, Size) compares the size boxes of the two fighters, each at its place and facing: as the constants give
// them, as an OverrideClsn replaced them, and none when it took one away (char.go:10486-10504).
func TestClsnOverlap_OfTheSizeBoxes_FollowsTheirPlacesAndOverrides(t *testing.T) {
	box := []ClsnOverride{{Group: 3, Index: -1, Rect: [4]float64{-10, -50, 10, 0}}}
	for _, c := range []struct {
		name      string
		oppX      float64
		oppScl    float64
		own, opp  []ClsnOverride
		wantTouch float64
	}{
		// Ground sizes are 20 in front and 10 behind: the reader covers -10 to 20, the other, facing it, 20 behind to 10 ahead.
		{"as the constants give them, reached", 30, 0, nil, nil, 1},
		{"as the constants give them, apart", 50, 0, nil, nil, 0},
		{"its front reaches it, where its back would not", 35, 0, nil, nil, 1},
		{"the other's box moved away", 30, 0, nil, []ClsnOverride{{Group: 3, Index: 0, Rect: [4]float64{100, -50, 110, 0}}}, 0},
		{"its box taken away", 30, 0, []ClsnOverride{{Group: 3, Index: -1}}, nil, 0},
		// The reader's box covers -10 to 10. In a space of half the size, the other at 26 stands at 13 and its box of -10 to 10 covers
		// 8 to 18 in the common one; at 34, 12 to 22.
		{"the other's box, in another space, reached", 26, 0.5, box, box, 1},
		{"the other's box, in another space, apart", 34, 0.5, box, box, 0},
	} {
		ctx := facingFighters()
		ctx.Consts, ctx.P2.Consts = sizeConsts(t), sizeConsts(t)
		ctx.P2.LocalScl = c.oppScl
		ctx.P2.Position.X = c.oppX
		ctx.ClsnChanges.Overrides, ctx.P2.ClsnChanges.Overrides = c.own, c.opp
		if got := evalFloat(t, "ClsnOverlap(Size, 57, Size)", ctx); got != c.wantTouch {
			t.Errorf("%s: %v, want %v", c.name, got, c.wantTouch)
		}
	}
}
