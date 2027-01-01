package evaluator

import "github.com/openkakutou/character/air"

// AnimSource is the players an animation and its sprites come from (v1.0.0's animPN and spritePN, char.go:3333-3334), as
// player numbers: the slot plus 1, as the AnimPlayerNo trigger reads them. 0 is the fighter's own, so that the zero
// value of a Context made by hand, or before any animation changed, shows its own, which a slot could not say (slot 0
// is a player). The fighter's own is always written 0, never its number: two values for one fact would differ.
type AnimSource struct {
	Anim, Sprites int
}

// AnimCharacter is what a fighter reads of the characters whose animation and sprites it shows: the animations and
// constants of the first, the sprite file and constants of the second.
type AnimCharacter struct {
	Anims        map[int]air.Animation
	Consts       *Constants
	Sheet        SpriteSheet
	SpriteConsts *Constants
}

// AnimSlot is the slot of the player whose animation s gives, for the fighter in slot own.
func (s AnimSource) AnimSlot(own int) int {
	return slotOfPlayerNumber(s.Anim, own)
}

// SpriteSlot is the slot of the player whose sprites s gives, for the fighter in slot own.
func (s AnimSource) SpriteSlot(own int) int {
	return slotOfPlayerNumber(s.Sprites, own)
}

func slotOfPlayerNumber(number, own int) int {
	if number == 0 {
		return own
	}
	return number - 1
}

// AnimSlot is the slot of the player whose animation the fighter shows.
func (c *Context) AnimSlot() int { return c.AnimSource.AnimSlot(c.selfSlot()) }

// SpriteSlot is the slot of the player whose sprites the fighter shows.
func (c *Context) SpriteSlot() int { return c.AnimSource.SpriteSlot(c.selfSlot()) }

// AnimIsOwn reports that the animation the fighter shows is its own character's.
func (c *Context) AnimIsOwn() bool { return c.AnimSource.Anim == 0 }

// SpritesAreOwn reports that the sprites the fighter shows are its own character's.
func (c *Context) SpritesAreOwn() bool { return c.AnimSource.Sprites == 0 }

// HasPlayer reports that a player stands in slot, the fighter's own included.
func (c *Context) HasPlayer(slot int) bool {
	_, _, ok := c.rootAt(slot)
	return ok
}

// AnimSourceOf is the source of the animation of the player in slot animSlot and the sprites of the one in spriteSlot,
// both present.
func (c *Context) AnimSourceOf(animSlot, spriteSlot int) AnimSource {
	return AnimSource{Anim: c.otherNumber(animSlot), Sprites: c.otherNumber(spriteSlot)}
}

// otherNumber is the player number of slot, 0 for the fighter's own.
func (c *Context) otherNumber(slot int) int {
	if slot == c.selfSlot() {
		return 0
	}
	return slot + 1
}

// characterOf is what source gives of the players it names: nothing for the fighter's own, or for a player that is not
// there.
func (c *Context) characterOf(source AnimSource) AnimCharacter {
	var character AnimCharacter
	if player := c.otherPlayer(source.Anim); player != nil {
		character.Anims, character.Consts = player.Anims, player.Consts
	}
	if player := c.otherPlayer(source.Sprites); player != nil {
		character.Sheet, character.SpriteConsts = player.Sheet, player.Consts
	}
	return character
}

// otherPlayer is the player of a number of an AnimSource, nil for the fighter's own (0) or one that is not there.
func (c *Context) otherPlayer(number int) *Context {
	if number == 0 {
		return nil
	}
	player, _, _ := c.rootAt(number - 1)
	return player
}

// shownSheet is the sprite file of the player whose sprites the fighter shows.
func (c *Context) shownSheet() SpriteSheet {
	if c.SpritesAreOwn() {
		return c.Sheet
	}
	return c.AnimCharacter.Sheet
}
