---
status: done
---
# An Animation of Another Fighter Keeps Whose It Is

## Description
Ikemen GO v1.0.0 keeps the player an animation came from (`animPN`, set by `changeAnimEx` and `ChangeAnim2`, char.go:4648-4740, bytecode.go:5527-5556). The engine keeps only that it came from an opponent (`AnimFromOpponent`), and reads the fighter's present P2 for one that is back in its own states (shortcut written in `p2.go`).

With two enemies or more, a fighter that shows an animation of the first and whose nearest enemy becomes the second would show an animation of the second. Read in the source, not seen in a match.

## Acceptance Criteria
- [x] The slot an animation came from is kept with it, and everything that draws or reads the animation uses it, for a player and for a helper
- [x] A team match where the nearest enemy changes shows the animation of the first

## Notes
`collectFrames` (`tick_after_turns.go`) reads the P2 of the start of the turn for a player, and the present one for a helper: both go away with this.

**Done on 2027-01-01** (decision 091). Held by tests on a team match (`animsource_test.go`), not by a recorded one: the recorded matches are all one on one. The size sprites are drawn at when they come from a character of another `localcoord` is item 164.
