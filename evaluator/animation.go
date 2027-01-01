package evaluator

import (
	"github.com/openkakutou/character/air"
)

// The animation triggers follow Ikemen GO's Animation (anim.go, commit
// 54d4148a) and the Char methods over it (char.go:5566-5602). The fighter's
// playback is the pair (Context.Anim, Context.AnimElapsed); Ikemen's curelem,
// curelemtime and curtime are derived from it on demand rather than stored.
//
// shortcut: a held (-1) or zero-length element before the last one is taken
// as holding forever, as Tick's frame lookup does; Ikemen GO's animSeek skips
// such elements and its "negative prelooptime" case (anim.go:796-806) resets
// the element. No real character animation has one before its last element.

// ElementAt returns the 0-based element of anim playing animTime ticks after
// it started, and the ticks spent in it so far. Past the last element the
// animation continues from anim.LoopStart. An element whose Time is negative
// holds indefinitely (Ikemen GO's -1) when it is the last. One whose Time is 0, or
// negative before the last, lasts no time: the first tick of the animation and each
// end of an element move past it (Animation.Action, anim.go:933-948), though the instant
// before the first tick shows the first element. anim must have at least one frame.
func ElementAt(anim air.Animation, animTime int) (elem, elapsed int) {
	elapsed = animTime
	skipped := 0
	// landed is the loop having just wrapped to its start: an element of no time there is
	// shown for the tick the animation lands on it, not skipped (anim.go:954-955).
	landed := false
	advance := func() {
		elem++
		landed = false
		if elem >= len(anim.Frames) {
			elem = anim.LoopStart
			if elem < 0 || elem >= len(anim.Frames) {
				elem = 0
			}
			landed = true
		}
	}
	for {
		f := anim.Frames[elem]
		if (f.Time == 0 || f.Time < 0 && elem != len(anim.Frames)-1) && animTime > 0 && skipped < len(anim.Frames) && !(landed && elapsed == 0) {
			skipped++
			advance()
			continue
		}
		skipped = 0
		if f.Time <= 0 || elapsed < f.Time {
			return elem, elapsed
		}
		elapsed -= f.Time
		advance()
	}
}

// animTimes are Ikemen GO's Animation.totaltime and looptime (anim.go:443-462): the sum of
// the elements' durations, -1 for an animation ending in a held (-1) element, which never
// wraps. A -1 before the last restarts both sums, itself counted. anim must have at least
// one frame.
func animTimes(anim air.Animation) (total, loop int) {
	if anim.Frames[len(anim.Frames)-1].Time == -1 {
		return -1, 0
	}
	before := 0
	for i, f := range anim.Frames {
		if f.Time == -1 {
			total = 0
			loop = -before
		}
		total += f.Time
		if i < anim.LoopStart {
			before += f.Time
		} else {
			loop += f.Time
		}
	}
	return total, loop
}

func totalTime(anim air.Animation) int {
	total, _ := animTimes(anim)
	return total
}

// curTime is Ikemen GO's Animation.curtime after animTime ticks of Action
// (anim.go:960-964): it counts ticks, and once it reaches the total time it
// is held for that tick, then restarts from total-looptime+1. An animation
// ending in a -1 element never wraps (totaltime -1, anim.go:445).
func curTime(anim air.Animation, animTime int) int {
	total, loop := animTimes(anim)
	if total == -1 {
		return animTime
	}
	if animTime <= total || loop <= 0 {
		return animTime
	}
	return total - loop + 1 + (animTime-total-1)%loop
}

// animTime is Char.animTime (char.go:5604) over Animation.AnimTime
// (anim.go:617): curtime minus totaltime, 0 for a fighter without animation.
func animTime(ctx *Context) int {
	anim, ok := currentAnimation(ctx)
	if !ok {
		return 0
	}
	return curTime(anim, ctx.AnimElapsed) - totalTime(anim)
}

// animLength is the animation's totaltime, 0 for a fighter without animation.
func animLength(ctx *Context) int {
	anim, ok := currentAnimation(ctx)
	if !ok {
		return 0
	}
	return totalTime(anim)
}

// currentAnimation returns the fighter's current animation, read from the
// table it comes from (ShownAnims). ok is false when it has none: no table, or an
// animation the character lacks (Ikemen GO's nil c.anim) or one without
// frames.
func currentAnimation(ctx *Context) (anim air.Animation, ok bool) {
	anim, ok = ctx.ShownAnims()[ctx.Anim]
	return anim, ok && len(anim.Frames) > 0
}

// animElemTime is Char.animElemTime (char.go:5573) over Animation.AnimElemTime
// (anim.go:621): ticks since element elem (1-based) began, negative before.
// ok is false for an element the animation lacks, Ikemen GO's undefined.
func animElemTime(ctx *Context, elem int) (t int, ok bool) {
	anim, ok := currentAnimation(ctx)
	if !ok || elem < 1 || elem > len(anim.Frames) {
		return 0, false
	}
	t = curTime(anim, ctx.AnimElapsed)
	for _, f := range anim.Frames[:elem-1] {
		t -= max(0, f.Time)
	}
	return t, true
}

// animElemNo is Char.animElemNo (char.go:5566) over Animation.AnimElemNo
// (anim.go:636-679): the 1-based element playing offset ticks from now,
// looking back for a negative or zero offset and forward for a positive one.
// ok is false for an offset before the animation began.
func animElemNo(ctx *Context, offset int) (no int, ok bool) {
	anim, ok := currentAnimation(ctx)
	if !ok || offset < -curTime(anim, ctx.AnimElapsed) {
		return 0, false
	}
	frames := anim.Frames
	last := len(frames) - 1
	cur, elapsed := ElementAt(anim, ctx.AnimElapsed)
	i, oldt := cur, 0
	time := offset + elapsed
	if offset <= 0 {
		loop := false
		for {
			if time >= 0 {
				return i + 1, true
			}
			i--
			if i < 0 || cur >= anim.LoopStart && i < anim.LoopStart {
				if time == oldt {
					break
				}
				oldt = time
				loop = true
				i = last
			}
			time += max(0, frames[i].Time)
			if loop && i == last && frames[i].Time == -1 {
				return i + 1, true
			}
		}
		return len(frames), true
	}
	for {
		time -= max(0, frames[i].Time)
		if time < 0 || i == last && frames[i].Time == -1 {
			return i + 1, true
		}
		i++
		if i >= len(frames) {
			if time == oldt {
				break
			}
			oldt = time
			i = anim.LoopStart
		}
	}
	return len(frames), true
}

// compileAnimCall is AnimElemTime(e), AnimElemNo(t), AnimExist(n) and
// SelfAnimExist(n). An element the animation lacks and a time before it began
// are undefined (char.go:5237-5250).
//
// AnimExist and SelfAnimExist differ in Ikemen GO by whose animation table
// they read: AnimExist the table of the player the current animation came
// from (c.animPN, char.go:5583-5595, changed by ChangeAnim2 and by a state
// owned by another player), SelfAnimExist the character's own
// (c.gi().animTable, char.go:5597-5602).
func compileAnimCall(n callNode) code {
	return compileUnary(n, func(ctx *Context, v Value) Value {
		arg := v.Int()
		switch n.name {
		case "animelemtime":
			t, ok := animElemTime(ctx, arg)
			if !ok {
				return undefined
			}
			return intValue(float64(t))
		case "animelemno":
			no, ok := animElemNo(ctx, arg)
			if !ok {
				return undefined
			}
			return intValue(float64(no))
		case "animexist":
			_, exists := ctx.ShownAnims()[arg]
			return boolValue(exists)
		}
		_, exists := ctx.Anims[arg]
		return boolValue(exists)
	})
}

// compileAnimElem is "AnimElem = n" and "AnimElem = n, op t": Ikemen GO
// compiles it to AnimElemTime(n) op t, with "= 0" when no comparison follows,
// and skips the comparison, leaving it undefined, when the element does not exist
// (compiler.go:4297-4318).
func compileAnimElem(n animElemNode) code {
	if n.interval {
		lo, hi := intValue(float64(n.lo)), intValue(float64(n.hi))
		return reading(func(ctx *Context) Value {
			t, ok := animElemTime(ctx, n.elem)
			if !ok {
				return undefined
			}
			return intervalValue(intValue(float64(t)), lo, hi, n.loOpen, n.hiOpen, n.not)
		})
	}
	op := operatorOf(n.op)
	value := compile(n.value)
	if value.read != nil {
		return reading(func(ctx *Context) Value {
			t, ok := animElemTime(ctx, n.elem)
			if !ok {
				return undefined
			}
			return boolValue(compare(op, float64(t), value.read(ctx).Number))
		})
	}
	return running(func(ctx *Context) (Value, error) {
		t, ok := animElemTime(ctx, n.elem)
		if !ok {
			return undefined, nil
		}
		right, err := value.run(ctx)
		if err != nil {
			return Value{}, err
		}
		return boolValue(compare(op, float64(t), right.Number)), nil
	})
}

// DrawnAnim is the animation a fighter is drawn with: animation No, Time ticks
// into it, Source whose it is.
//
// Ikemen GO chooses the element to draw at two moments only (Animation.
// UpdateSprite, v1.0.0): when the animation steps, before it steps
// (Animation.Action, anim.go:784-792), and when a ChangeAnim gives an element
// (Animation.SetAnimElem, anim.go:587-618). A fighter in a hit pause does not
// step: it stays drawn as it was, unless a ChangeAnim with ignorehitpause gives
// an element, drawn at once; one that gives none has nothing to draw before its
// first step, and the animation of the last step stays (animBackup,
// char.go:12962-12966).
//
// SpriteConsts are the constants of the character whose sprites it is: the size of the picture is theirs until the next
// one is chosen. They are nil while nothing has been drawn.
type DrawnAnim struct {
	No, Time     int
	Source       AnimSource
	SpriteConsts *Constants
}

// DrawAnim makes the animation the fighter plays, at the time it is at, the one
// it is drawn with.
func (c *Context) DrawAnim() {
	c.Drawn = DrawnAnim{No: c.Anim, Time: c.AnimElapsed, Source: c.AnimSource, SpriteConsts: c.spritesConsts()}
}

// SetAnimElem moves the animation the fighter shows, just restarted, to
// element elem (1-based), elemTime ticks into it, as Ikemen GO's setAnimElem
// (char.go) does the moment a ChangeAnim with "elem" or "elemtime" runs: an
// element below 1 or past the last becomes the first with time 0, and a time
// that is negative or not shorter than the element's own becomes 0. An
// animation the character does not have is left at its start. A frame held
// for ever adds nothing to the start of a later element.
func (c *Context) SetAnimElem(elem, elemTime int) {
	frames := c.ShownAnims()[c.Anim].Frames
	if len(frames) == 0 {
		return
	}
	if elem < 1 || elem > len(frames) {
		elem, elemTime = 1, 0
	}
	if frame := frames[elem-1]; elemTime < 0 || (frame.Time > 0 && elemTime >= frame.Time) {
		elemTime = 0
	}
	start := 0
	for _, frame := range frames[:elem-1] {
		start += max(frame.Time, 0)
	}
	c.AnimElapsed = start + elemTime
	c.DrawAnim()
}

// StateLookup tells which states a character has.
type StateLookup interface {
	HasState(number int) bool
}

// compileSelfStateNoExist is SelfStateNoExist(n): whether the character itself has the state, the common ones included,
// whoever owns the one it is in (v1.0.0, char.go:6145-6151).
func compileSelfStateNoExist(n callNode) code {
	return compileUnary(n, func(ctx *Context, v Value) Value {
		return boolValue(ctx.OwnStates != nil && ctx.OwnStates.HasState(v.Int()))
	})
}
