package evaluator

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
)

// SpriteSheet is the sprite file of a character, which the host reads: the engine knows no picture. A sprite is named by
// its group and image, once remapped (RemapSprite).
type SpriteSheet interface {
	Sprite(group, image int) (s Sprite, found bool)
	// DrawPal is the group and item of the palette a sprite is drawn with under remaps, 0, 0 for one the file does not
	// number.
	DrawPal(remaps PalRemaps, group, image int) [2]int
	// FirstDrawPal is the palette the first one of the file is drawn with under remaps, 0, 0 when they remap nothing.
	FirstDrawPal(remaps PalRemaps) [2]int
}

// Sprite is the size of a sprite and the place of its axis from its top left corner, in pixels.
type Sprite struct {
	Width, Height, AxisX, AxisY int
}

// shownSprite is the group and image of the sprite the fighter's animation is at after elapsed ticks, found false for a
// blank frame or without any animation.
func (c *Context) shownSprite(elapsed int) (group, image int, found bool) {
	anim, ok := currentAnimation(c)
	if !ok {
		return 0, 0, false
	}
	elem, _ := ElementAt(anim, elapsed)
	group, image = c.SpriteRemaps.Shown(anim.Frames[elem].Group, anim.Frames[elem].Image)
	return group, image, group != -1 && image != -1
}

// spriteVars are the variables of SpriteVar (v1.0.0, bytecode.go:4390-4420).
var spriteVars = map[string]func(ctx *Context, group, image int, s Sprite) Value{
	"group":   func(_ *Context, group, _ int, _ Sprite) Value { return intValue(float64(group)) },
	"image":   func(_ *Context, _, image int, _ Sprite) Value { return intValue(float64(image)) },
	"width":   func(ctx *Context, _, _ int, s Sprite) Value { return spriteLength(ctx, s.Width) },
	"height":  func(ctx *Context, _, _ int, s Sprite) Value { return spriteLength(ctx, s.Height) },
	"xoffset": func(ctx *Context, _, _ int, s Sprite) Value { return spriteLength(ctx, s.AxisX) },
	"yoffset": func(ctx *Context, _, _ int, s Sprite) Value { return spriteLength(ctx, s.AxisY) },
}

func spriteLength(ctx *Context, pixels int) Value { return floatValue(ctx.toReader(float64(pixels))) }

// compileSpriteVar is SpriteVar(name): the sprite the animation is at in this tick, undefined without one. The animation
// is read in the sprite file of the player whose sprites it is drawn with (v1.0.0, char.go:7420, bytecode.go:4390-4417).
func compileSpriteVar(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	read := spriteVars[name]
	if read == nil {
		return failing(fmt.Errorf("evaluator: SpriteVar: unknown variable %q", name))
	}
	return reading(func(ctx *Context) Value {
		sheet := ctx.shownSheet()
		group, image, found := ctx.shownSprite(ctx.AnimElapsed)
		if sheet == nil || !found {
			return undefined
		}
		s, found := sheet.Sprite(group, image)
		if !found {
			return undefined
		}
		return read(ctx, group, image, s)
	})
}

// compileDrawPal is DrawPal(group) and DrawPal(index): the palette of the sprite the fighter was last drawn with, under
// the remaps in force; 0 without a sprite (Char.drawPal, v1.0.0, char.go:9506-9525).
//
// shortcut: the fighter's own sheet is read even when it is drawn with the sprites of another player; v1.0.0 takes
// the place of the palette in the file of that player, then looks for it in the fighter's own list (char.go:9506-9525).
func compileDrawPal(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	part, err := paletteNumber(name)
	if err != nil {
		return failing(err)
	}
	return reading(func(ctx *Context) Value {
		sheet := ctx.Sheet
		time, drawn := ctx.drawnTime()
		group, image, found := ctx.shownSprite(time)
		if sheet == nil || !drawn || !found {
			return intValue(0)
		}
		return intValue(float64(sheet.DrawPal(ctx.remapsSeen(), group, image)[part]))
	})
}

// paletteNumber is which of the two numbers of a palette name is.
func paletteNumber(name string) (int, error) {
	switch name {
	case "group":
		return 0, nil
	case "index":
		return 1, nil
	}
	return 0, fmt.Errorf("evaluator: DrawPal: unknown variable %q", name)
}

// drawnTime is the time of the current animation at which the fighter was last drawn, that it was begun at for one that
// has begun since at another element than its first (SetAnimElem finds the sprite, v1.0.0, anim.go:612-614); drawn is
// false for one begun since.
func (c *Context) drawnTime() (time int, drawn bool) {
	isDrawnAnim := c.Drawn.No == c.Anim && c.Drawn.Source == c.AnimSource
	if isDrawnAnim && c.Drawn.Time < c.AnimElapsed {
		return c.Drawn.Time, true
	}
	return c.AnimElapsed, c.AnimElapsed > 0
}

// remapsSeen is the remaps the fighter is drawn with, as the controllers of the turn have left them.
func (c *Context) remapsSeen() PalRemaps {
	run := c.runner()
	if run.SeeRemaps == nil {
		return c.PalRemaps
	}
	return run.SeeRemaps(run, c)
}

// effectDrawPal is ExplodVar's and ProjVar's drawpal: what the first palette of the file is drawn with (explodDrawPal and
// projDrawPal, v1.0.0, char.go:7079-7084, 7656-7661).
func (c *Context) effectDrawPal(remaps PalRemaps, part int) int {
	if c.Sheet == nil {
		return 0
	}
	return c.Sheet.FirstDrawPal(remaps)[part]
}

// ZoomState is the effect of the Zoom controller, which the host runs (ZoomEffect, v1.0.0, system.go:6758-6842). Scale
// and Pos are where it is, Pos in the common space; Lag and Time are written by the controller as it runs.
type ZoomState struct {
	Scale, Lag float64
	Pos        [2]float64
	Time       int
}

// compileZoomVar is ZoomVar(name) (v1.0.0, bytecode.go:4197-4208).
func compileZoomVar(n callNode) code {
	name, err := onlyName(n)
	if err != nil {
		return failing(err)
	}
	var read func(ctx *Context, z *ZoomState) Value
	switch name {
	case "scale":
		read = func(_ *Context, z *ZoomState) Value { return floatValue(z.Scale) }
	case "pos.x":
		read = func(ctx *Context, z *ZoomState) Value { return floatValue(match.FromCommon(z.Pos[0], ctx.readerScl())) }
	case "pos.y":
		read = func(ctx *Context, z *ZoomState) Value { return floatValue(match.FromCommon(z.Pos[1], ctx.readerScl())) }
	case "lag":
		read = func(_ *Context, z *ZoomState) Value { return floatValue(z.Lag) }
	case "time":
		read = func(_ *Context, z *ZoomState) Value { return intValue(float64(z.Time)) }
	default:
		return failing(fmt.Errorf("evaluator: ZoomVar: unknown variable %q", name))
	}
	none := ZoomState{Scale: 1}
	return reading(func(ctx *Context) Value {
		zoom := ctx.runner().MatchInfo.Zoom
		if zoom == nil {
			return read(ctx, &none)
		}
		return read(ctx, zoom)
	})
}
