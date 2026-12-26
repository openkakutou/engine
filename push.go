package engine

import (
	"math"
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// samePlace is under what distance two fighters are at the same place for the
// push (distX, v1.0.0, char.go:8993-8997).
const samePlace = 0.0001

// pushFighters is one turn of the inner loop of CharList.pushDetection (Ikemen GO
// v1.0.0, char.go:13852-14117): when both have playerpush, their size boxes
// overlap (on X by more than 0) and their Clsn2 boxes in frames overlap too, they
// are pushed apart along X by the size-box overlap. p1 is Ikemen GO's c, p2 its
// getter; push gives each pair both ways. Positions are clamped to
// pushLimits (xScreenBound).
//
// shortcut: no Z axis, no AssertSpecial sizepushonly (item 050), no
// crouch/down sizebox constants (the Width and Height controllers' player
// widths are read): a
// crouching or lying fighter uses the ground box, as Ikemen GO does by
// default (v1.0.0, char.go:4072-4090). See decisions 031 and 063.
func pushFighters(p1, p2 *evaluator.Context, frames [2]air.Frame, bounds *stage.StageBoundaries, screen [2]float64) {
	if !p1.PlayerPush || !p2.PlayerPush {
		return
	}
	// Teammates push unless both push only enemies, enemies are skipped when
	// either pushes only its own team (char.go:13858-13870).
	if p1.Side == p2.Side && p1.PushAffectTeam > 0 && p2.PushAffectTeam > 0 {
		return
	}
	if p1.Side != p2.Side && (p1.PushAffectTeam < 0 || p2.PushAffectTeam < 0) {
		return
	}
	l1, r1, b1, t1 := sizeBox(p1)
	l2, r2, b2, t2 := sizeBox(p2)
	overlapX := axisOverlap(l1, r1, l2, r2)
	if overlapX <= 0 || axisOverlap(b1, t1, b2, t2) < 0 {
		return
	}
	if !clsn2Touch(p1, p2, frames) {
		return
	}

	// Both are marked as pushed even when neither moves (char.go:14003).
	p1.Pushed, p2.Pushed = true, true
	f1, f2 := pushFactors(p1, p2)
	dir := pushDirection(p1, p2)
	// The overlap and the moves are in the common space; each fighter moves by
	// its share over its own localscl (char.go:14087-14104).
	if p1.PushPriority >= p2.PushPriority {
		p2.Position.X = match.Float32(p2.Position.X - dir*match.FromCommon(overlapX*f2, p2.Scl()))
	}
	if p1.PushPriority <= p2.PushPriority {
		p1.Position.X = match.Float32(p1.Position.X + dir*match.FromCommon(overlapX*f1, p1.Scl()))
	}
	left1, right1 := pushLimits(p1, bounds, screen)
	left2, right2 := pushLimits(p2, bounds, screen)
	p1.Position.X = clampX(p1.Position.X, left1, right1)
	p2.Position.X = clampX(p2.Position.X, left2, right2)
	// The push ends by setting the fighters' interpolation to where they are
	// (char.go:14112-14113).
	p1.HeldPos.X, p2.HeldPos.X = p1.Position.X, p2.Position.X
}

// pushLimits is where xScreenBound lets a fighter stand after a push, in its
// own space: the stage's limits (v1.0.0, char.go:10043) and, for a fighter held by the
// screen, the screen edges of the tick before (char.go:10035-10041). An unset
// screen (Left not below Right) holds nobody.
func pushLimits(ctx *evaluator.Context, bounds *stage.StageBoundaries, screen [2]float64) (left, right float64) {
	scl := ctx.Scl()
	left, right = match.FromCommon(float64(bounds.Left), scl), match.FromCommon(float64(bounds.Right), scl)
	if ctx.ScreenBound && screen[0] < screen[1] {
		left = math.Max(left, match.FromCommon(screen[0], scl))
		right = math.Min(right, match.FromCommon(screen[1], scl))
	}
	return left, right
}

// pushFactors is how much of the overlap each fighter takes (char.go:14005-
// 14022): none for the higher priority, its own pushfactor for the lower,
// otherwise the average pushfactor split by the other's share of the weight.
func pushFactors(p1, p2 *evaluator.Context) (float64, float64) {
	if p1.PushPriority > p2.PushPriority {
		return 0, pushFactor(p2)
	}
	if p1.PushPriority < p2.PushPriority {
		return pushFactor(p1), 0
	}
	average := (pushFactor(p1) + pushFactor(p2)) / 2
	w1, w2 := p1.Consts.Lookup("size.weight").Float(), p2.Consts.Lookup("size.weight").Float()
	total := w1 + w2
	return average * w2 / total, average * w1 / total
}

func pushFactor(ctx *evaluator.Context) float64 {
	return ctx.Consts.Lookup("size.pushfactor").Float()
}

// pushDirection is +1 when p1 goes right and p2 left, -1 otherwise: the
// side p1 is on, or on a tie Ikemen GO's tie-break (v1.0.0, char.go:14052-14083).
func pushDirection(p1, p2 *evaluator.Context) float64 {
	dist := match.ToCommon(p1.Position.X, p1.Scl()) - match.ToCommon(p2.Position.X, p2.Scl())
	if math.Abs(dist) >= samePlace {
		return math.Copysign(1, dist)
	}
	switch {
	case p1.PushPriority > p2.PushPriority:
		return sideOf(p1.Position.X)
	case p1.PushPriority < p2.PushPriority:
		return -sideOf(p2.Position.X)
	case p1.MoveType == 'H' && p2.MoveType != 'H':
		return -facingSign(p1.Facing)
	case p1.MoveType != 'H' && p2.MoveType == 'H':
		return facingSign(p2.Facing)
	case p1.MoveType == 'A' && p2.MoveType != 'A':
		return facingSign(p2.Facing)
	case p1.MoveType != 'A' && p2.MoveType == 'A':
		return -facingSign(p1.Facing)
	case match.ToCommon(p1.Position.Y, p1.Scl()) > match.ToCommon(p2.Position.Y, p2.Scl()): // higher, Ikemen GO's Y points down
		return facingSign(p2.Facing)
	}
	return -facingSign(p1.Facing)
}

func sideOf(x float64) float64 {
	if x >= 0 {
		return 1
	}
	return -1
}

func facingSign(f match.Facing) float64 {
	if f == match.FacingLeft {
		return -1
	}
	return 1
}

// sizeBox is ctx's size box in world space, Y up: left, right, bottom, top.
// The air box for state type A, the ground box otherwise, both as tall as
// size.height (Ikemen GO baseSizeBox, sizeToBox, char.go:4444-4459,
// 10484-10522).
func sizeBox(ctx *evaluator.Context) (left, right, bottom, top float64) { // in the common space
	back, front := "size.ground.back", "size.ground.front"
	if ctx.StateType == 'A' {
		back, front = "size.air.back", "size.air.front"
	}
	// The Width and Height controllers add to the box in front and behind, above
	// and below, and a box turned inside out is put right again (sizeToBox,
	// v1.0.0, char.go:10184-10200).
	l := -ctx.Consts.Lookup(back).Float() - ctx.WidthPlayer[1]
	r := ctx.Consts.Lookup(front).Float() + ctx.WidthPlayer[0]
	if l > r {
		l, r = r, l
	}
	if ctx.Facing == match.FacingLeft {
		l, r = -r, -l
	}
	height := ctx.Consts.Lookup("size.height").Float() + ctx.HeightPlayer[0]
	lowered := -ctx.HeightPlayer[1]
	// The place is in localscl, the box in the character's own base (char.go:8099).
	scl, base := ctx.Scl(), float64(ctx.Consts.RawLocalScl())
	x, y := match.ToCommon(ctx.Position.X, scl), match.ToCommon(ctx.Position.Y, scl)
	return ordered(x+match.ToCommon(l, base), x+match.ToCommon(r, base), y+match.ToCommon(lowered, base), y+match.ToCommon(height, base))
}

// clsn2Touch reports whether any Clsn2 box of p1 overlaps one of p2's, by
// Ikemen GO's rule where touching counts (clsnCheck, v1.0.0, char.go:10417-10520).
func clsn2Touch(p1, p2 *evaluator.Context, frames [2]air.Frame) bool {
	for _, a := range frames[match.SideP1].Clsn2 {
		al, ar, ab, at := clsnWorld(p1, a)
		for _, b := range frames[match.SideP2].Clsn2 {
			bl, br, bb, bt := clsnWorld(p2, b)
			if axisOverlap(al, ar, bl, br) >= 0 && axisOverlap(ab, at, bb, bt) >= 0 {
				return true
			}
		}
	}
	return false
}

// clsnWorld is box in world space, Y up (decision 009).
func clsnWorld(ctx *evaluator.Context, box air.ClsnBox) (left, right, bottom, top float64) {
	left, bottom, right, top = hitdetect.WorldBoxIn(boxPlace(ctx), ctx.Facing, box, spaceOf(ctx))
	return left, right, bottom, top
}

func ordered(l, r, b, t float64) (float64, float64, float64, float64) {
	return math.Min(l, r), math.Max(l, r), math.Min(b, t), math.Max(b, t)
}

// axisOverlap is Ikemen GO's RectIntersectAABB overlap on one axis
// (common.go:325-357): negative when apart, and for a zero-width side the
// half-widths minus the distance between centers.
func axisOverlap(min1, max1, min2, max2 float64) float64 {
	overlap := math.Min(max1, max2) - math.Max(min1, min2)
	if overlap == 0 && (min1 == max1 || min2 == max2) {
		return (max1-min1)/2 + (max2-min2)/2 - math.Abs((min1+max1)/2-(min2+max2)/2)
	}
	return overlap
}

func clampX(x, left, right float64) float64 {
	return match.Float32(math.Max(left, math.Min(right, x)))
}

// runPriority is the priority Ikemen GO gives a player when it orders the
// characters to run (updateRunOrder getPriority, char.go:14014-14040): runfirst
// 100, runlast -100, attacking 5, idle 4, any other 3 (a helper: helperRunPriority).
func runPriority(ctx *evaluator.Context) int {
	if ctx.Asserted != (evaluator.AssertFlags{}) {
		first, last := ctx.Asserted.Has("runfirst"), ctx.Asserted.Has("runlast")
		if first && !last {
			return 100
		}
		if last && !first {
			return -100
		}
	}
	switch ctx.MoveType {
	case 'A':
		return 5
	case 'I':
		return 4
	}
	return 3
}

// pushPriority is the priority of a player as the first of a pushing pair
// (collisionDetection getPr, v1.0.0, char.go:14165-14174): a ReversalDef 2, a HitDef
// 1, neither 0.
func pushPriority(ctx *evaluator.Context) int {
	if ctx.ReversalAttr != 0 {
		return 2
	}
	if ctx.HitDefAttr != 0 {
		return 1
	}
	return 0
}

// push parts every two chars that push, a helper that asks for it too (PlayerPush). Each pair is
// pushed twice, once from each side: the getters go a ReversalDef's first, then a HitDef's, then the
// others, by id, each with all the others in the order they ran (v1.0.0, collisionDetection,
// char.go:14155-14200; pushDetection, 13846-13856). So when one of the two is held by the edge, the
// other has left three quarters of the overlap in the tick, and the rest goes in the next ones.
func (p *hitPhase) push(bounds *stage.StageBoundaries, screen [2]float64) {
	getters := p.attackers[:0]
	for _, ref := range p.chars {
		c := p.char(ref)
		if !c.isPlayer() {
			c.rt.Context.Pushed = false
		}
		if c.rt.Context.PlayerPush {
			getters = append(getters, ref)
		}
	}
	p.attackers = getters
	slices.SortStableFunc(getters, func(a, b evaluator.TargetRef) int {
		first, second := p.char(a), p.char(b)
		if by := pushPriority(&second.rt.Context) - pushPriority(&first.rt.Context); by != 0 {
			return by
		}
		return p.idOrder(first) - p.idOrder(second)
	})
	for _, ref := range getters {
		getter := p.char(ref)
		for _, other := range p.chars {
			if other == ref {
				continue
			}
			c := p.char(other)
			pushFighters(&c.rt.Context, &getter.rt.Context, [2]air.Frame{p.frame(c), p.frame(getter)}, bounds, screen)
		}
	}
}

// sortSlots orders slots by descending priority, then by player id, as Ikemen
// GO sorts its characters (char.go:14049-14057).
func sortSlots(slots []int, priority *[match.MaxPlayers]int) {
	for i := 1; i < len(slots); i++ {
		for j := i; j > 0 && slotFirst(slots[j], slots[j-1], priority); j-- {
			slots[j], slots[j-1] = slots[j-1], slots[j]
		}
	}
}

func slotFirst(a, b int, priority *[match.MaxPlayers]int) bool {
	if priority[a] != priority[b] {
		return priority[a] > priority[b]
	}
	return evaluator.IDBefore(a, b)
}
