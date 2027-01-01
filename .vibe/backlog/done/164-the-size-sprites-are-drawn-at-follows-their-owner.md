---
status: done
---
# The Size Sprites Are Drawn At Follows Their Owner

## Description
In Ikemen GO v1.0.0 a fighter is drawn at the ratio of the character whose sprites it shows (`320 / localcoord` of the fighter, char.go:12888-12898, times its own over the sprites' owner's, char.go:7440-7444). `Context.DrawScl` gives the ratio of the animation's owner, which v1.0.0 uses for the boxes alone. A 640-wide fighter thrown by a 320-wide one, drawn with its own sprites, is so given 1 where v1.0.0 draws at 0.5. The game works around it for the body (`DrawScale`, `native/internal/game/match.go`) and not for the hit sparks.

## Acceptance Criteria
- [x] `DrawScl` is the ratio of the sprites' owner, and the ratio of the animation's owner, which the offsets of a frame need (`airOffsetFix`, char.go:12945-12953), has a name of its own
- [x] The game draws the body, its shadow and the hit sparks with them, its workaround gone, and a throw between two characters of different widths looks the same as in Ikemen GO v1.0.0
- [x] `docs/localcoord.md` says which ratio serves what

## Notes
- Found by the review of item 161. `TestDrawScl_IsTheAnimationOwnersRatioNotTheStatesOwners` holds the wrong value.
- Recorded and filmed in the game's match `probe-borrow-sizes` (Kakou 1280 wide, Kagé 640 wide, frames with offsets): size and place the same as v1.0.0. It showed that the offsets of a body and those of its shadow do not have the same size when the sprites are borrowed (anim.go:932-952, 1055-1068): `OffsetScale` and `ShadowOffsetScale`.
- The size of a spark is that of the attacker's own character, whatever it shows (char.go:2226-2230): tested, not filmed.
