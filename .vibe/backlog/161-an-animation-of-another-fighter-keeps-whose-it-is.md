---
status: in_progress
---
# An Animation of Another Fighter Keeps Whose It Is

## Description
Ikemen GO v1.0.0 keeps the player an animation came from (`animPN`, set by `changeAnimEx` and `ChangeAnim2`, char.go:4648-4740, bytecode.go:5527-5556). The engine keeps only that it came from an opponent (`AnimFromOpponent`), and reads the fighter's present P2 for one that is back in its own states (shortcut written in `p2.go`).

With two enemies or more, a fighter that shows an animation of the first and whose nearest enemy becomes the second would show an animation of the second. Read in the source, not seen in a match.

## Acceptance Criteria
- [ ] The slot an animation came from is kept with it, and everything that draws or reads the animation uses it, for a player and for a helper
- [ ] A team match where the nearest enemy changes shows the animation of the first

## Notes
`collectFrames` (`tick_after_turns.go`) reads the P2 of the start of the turn for a player, and the present one for a helper: both go away with this.
