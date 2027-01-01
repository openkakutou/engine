package evaluator

import (
	"testing"

	"github.com/openkakutou/character/air"
)

// fakeSheet is a file whose sprites of group 1 use its first palette, (1, 1), and the others the palette (2, 5).
type fakeSheet map[[2]int]Sprite

func (s fakeSheet) Sprite(group, image int) (Sprite, bool) {
	sprite, found := s[[2]int{group, image}]
	return sprite, found
}

func (s fakeSheet) DrawPal(remaps PalRemaps, group, image int) [2]int {
	palette := [2]int{2, 5}
	if group == 1 {
		palette = [2]int{1, 1}
	}
	for _, r := range remaps {
		if r.Source == palette {
			return r.Dest
		}
	}
	return palette
}

func (s fakeSheet) FirstDrawPal(remaps PalRemaps) [2]int {
	if len(remaps) == 0 {
		return [2]int{}
	}
	return s.DrawPal(remaps, 1, 0)
}

func spriteContext() Context {
	return Context{
		Anim: 10,
		Anims: map[int]air.Animation{10: {Number: 10, Frames: []air.Frame{
			{Group: 1, Image: 0, Time: 5}, {Group: 3, Image: 2, Time: 5}, {Group: -1, Image: 0, Time: 5}, {Group: 9, Image: 9, Time: -1},
		}}},
		Sheet: fakeSheet{{1, 0}: {Width: 40, Height: 80, AxisX: 20, AxisY: 78}, {3, 2}: {Width: 41, Height: 81, AxisX: 21, AxisY: -3}, {7, 7}: {Width: 5}},
	}
}

func evaluated(t *testing.T, text string, ctx Context) Value {
	t.Helper()
	v, err := Evaluate(text, ctx)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return v
}

func TestSpriteVar_ReadsTheSpriteOfTheTick(t *testing.T) {
	ctx := spriteContext()
	ctx.AnimElapsed = 5
	for text, want := range map[string]float64{
		"SpriteVar(Group)": 3, "SpriteVar(Image)": 2, "SpriteVar(Width)": 41, "SpriteVar(Height)": 81, "SpriteVar(XOffset)": 21, "SpriteVar(YOffset)": -3,
	} {
		if got := evaluated(t, text, ctx); got.Number != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
	ctx.SpriteRemaps = ctx.SpriteRemaps.With([2]int{3, 2}, [2]int{7, 7})
	if got := evaluated(t, "SpriteVar(Width)", ctx); got.Number != 5 {
		t.Errorf("once remapped its width is %v, want 5", got)
	}
}

func TestSpriteVar_WithoutASpriteIsUndefined(t *testing.T) {
	ctx := spriteContext()
	for name, elapsed := range map[string]int{"a blank frame": 10, "a sprite the file lacks": 15} {
		ctx.AnimElapsed = elapsed
		if got := evaluated(t, "SpriteVar(Width)", ctx); got.Kind != KindUndefined {
			t.Errorf("%s: %v, want undefined", name, got)
		}
	}
	if got := evaluated(t, "SpriteVar(Width)", Context{}); got.Kind != KindUndefined {
		t.Errorf("without a file: %v, want undefined", got)
	}
}

// A 640-wide character reads half as many units on one of 320 (c.localscl/oc.localscl).
func TestSpriteVar_IsInTheSpaceOfTheReader(t *testing.T) {
	enemy := spriteContext()
	ctx := Context{LocalScl: 0.5}
	enemy.LocalScl = 1
	ctx.P2 = &enemy
	if got := evaluated(t, "P2, SpriteVar(Width)", ctx); got.Number != 80 {
		t.Errorf("P2, SpriteVar(Width) = %v, want 80", got)
	}
}

func TestDrawPal_ReadsThePaletteLastDrawn(t *testing.T) {
	ctx := spriteContext()
	ctx.AnimElapsed, ctx.Drawn = 5, DrawnAnim{No: 10, Time: 4}
	if got := evaluated(t, "DrawPal(Group)*10 + DrawPal(Index)", ctx); got.Number != 11 {
		t.Errorf("as its element changes: %v, want 11, the one drawn the tick before", got)
	}
	ctx.Drawn = DrawnAnim{No: 200, Time: 4}
	if got := evaluated(t, "DrawPal(Group)*10 + DrawPal(Index)", ctx); got.Number != 25 {
		t.Errorf("in an animation just begun: %v, want 25", got)
	}
	ctx.Drawn = DrawnAnim{No: 10, Time: 4, Source: AnimSource{Anim: 2}}
	if got := evaluated(t, "DrawPal(Group)*10 + DrawPal(Index)", ctx); got.Number != 25 {
		t.Errorf("drawn with the animation of another player: %v, want 25", got)
	}
	ctx.Drawn = DrawnAnim{No: 200, Time: 4}
	ctx.PalRemaps = ctx.PalRemaps.AfterRemapPal([2]int{2, 5}, [2]int{1, 7})
	if got := evaluated(t, "DrawPal(Group)*10 + DrawPal(Index)", ctx); got.Number != 17 {
		t.Errorf("once remapped: %v, want 17", got)
	}
	ctx.AnimElapsed = 10
	if got := evaluated(t, "DrawPal(Group)", ctx); got.Number != 0 {
		t.Errorf("on a blank frame: %v, want 0", got)
	}
}

func TestZoomVar_ReadsTheEffect(t *testing.T) {
	ctx := Context{LocalScl: 0.5}
	if got := evaluated(t, "ZoomVar(Scale)", ctx); got.Number != 1 {
		t.Errorf("ZoomVar(Scale) without an effect = %v, want 1", got)
	}
	ctx.MatchInfo.Zoom = &ZoomState{Scale: 1.5, Lag: 0.25, Pos: [2]float64{10, -20}, Time: 7}
	for text, want := range map[string]float64{"ZoomVar(Scale)": 1.5, "ZoomVar(Lag)": 0.25, "ZoomVar(Pos.X)": 20, "ZoomVar(Pos.Y)": -40, "ZoomVar(Time)": 7} {
		if got := evaluated(t, text, ctx); got.Number != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestSpriteTriggers_RefuseAnUnknownVariable(t *testing.T) {
	for _, text := range []string{"SpriteVar(Depth)", "DrawPal(Name)", "ZoomVar(EndLag)", "ZoomVar"} {
		if _, err := Evaluate(text, Context{}); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}

// The animation ChangeAnim2 takes from another character shows the fighter's own sprites (v1.0.0, char.go:4718-4724).
func TestSpriteVar_InTheAnimationOfAnotherReadsTheFightersOwnSprite(t *testing.T) {
	ctx := spriteContext()
	ctx.AnimSource = AnimSource{Anim: 2}
	ctx.AnimCharacter.Anims = map[int]air.Animation{10: {Number: 10, Frames: []air.Frame{{Group: 3, Image: 2, Time: -1}}}}
	if got := evaluated(t, "SpriteVar(width)", ctx); got.Number != 41 {
		t.Errorf("SpriteVar(width) = %v, want 41, that of its own sprite", got)
	}
}

// The animation shows the sprites of the player spriteplayerno names, and SpriteVar reads the sprite of that file
// (v1.0.0, char.go:7420, bytecode.go:4390-4417).
func TestSpriteVar_ReadsTheSpriteOfThePlayerTheSpritesComeFrom(t *testing.T) {
	ctx := spriteContext()
	ctx.Side, ctx.Team.Slot = 0, 0
	ctx.Players = make([]*Context, 4)
	enemy := &Context{Sheet: fakeSheet{{3, 2}: {Width: 7}}, Players: ctx.Players}
	enemy.Side, enemy.Team.Slot = 1, 1
	ctx.Players[1] = enemy
	ctx.ChangeAnim(10, AnimSource{Sprites: 2})
	ctx.AnimElapsed = 5
	if got := evaluated(t, "SpriteVar(width)", ctx); got.Number != 7 {
		t.Errorf("SpriteVar(width) = %v, want 7, that of the sprite of the player 2", got)
	}
}
