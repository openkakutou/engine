package evaluator

import "maps"

// SpriteRemaps are the sprites (group, image) a fighter shows in place of others, by the sprite its animation names
// (RemapSprite; Ikemen GO c.remapSpr). They are never changed once made: what was drawn with them keeps them.
type SpriteRemaps struct {
	shown map[[2]int][2]int
}

// With is the remaps with one more; a sprite with a negative one, -1, of its numbers remaps nothing (remapSprite,
// v1.0.0, char.go:9530-9538).
func (r *SpriteRemaps) With(source, dest [2]int) *SpriteRemaps {
	if source[0] == -1 || source[1] == -1 || dest[0] == -1 || dest[1] == -1 {
		return r
	}
	next := &SpriteRemaps{shown: map[[2]int][2]int{}}
	if r != nil {
		maps.Copy(next.shown, r.shown)
	}
	next.shown[source] = dest
	return next
}

// WithAll is the remaps with those of preset over them.
func (r *SpriteRemaps) WithAll(preset *SpriteRemaps) *SpriteRemaps {
	if preset == nil {
		return r
	}
	next := &SpriteRemaps{shown: map[[2]int][2]int{}}
	if r != nil {
		maps.Copy(next.shown, r.shown)
	}
	maps.Copy(next.shown, preset.shown)
	return next
}

// Shown is the sprite shown for the one an animation names: the same without a remap, and a remap is not followed by
// another (UpdateSprite, v1.0.0, anim.go:677-681).
func (r *SpriteRemaps) Shown(group, image int) (shownGroup, shownImage int) {
	if r == nil {
		return group, image
	}
	if dest, ok := r.shown[[2]int{group, image}]; ok {
		return dest[0], dest[1]
	}
	return group, image
}
