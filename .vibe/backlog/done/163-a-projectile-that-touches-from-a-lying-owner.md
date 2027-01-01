---
status: done
---
# A Projectile That Touches While Its Owner Lies Down

## Description
In Ikemen GO v1.0.0, a projectile whose owner lies down does not hit, and leaves a mark on the owner (`ltypehit`, char.go:10814-10816): at the end of the tick, the state type of the owner's HitDef attr becomes L (char.go:12542-12545). The engine refuses the hit and leaves the attr as it was, so `HitDefAttr` and a reversal can read another value afterwards. It also looks at the owner before the boxes, where v1.0.0 looks after.

## Acceptance Criteria
- [x] One of our characters, lying down while its projectile touches the opponent, plays a match recorded on Ikemen GO v1.0.0 the same tick for tick, `HitDefAttr` included
- [x] No other match recorded on Ikemen GO changes

## Notes
- Found by reading the source while checking every reader of the attrs (item 162), not in a match. Record the match before any code.
- Also seen while reading, to check at the same time: the spark of a ReversalDef that reverses another ReversalDef reads the attacker's `sparkxy` in v1.0.0 (char.go:11498), nothing here (`reversalSpark`).
- Recorded in the game's match `probe-lying` (620 frames, three throws), the same tick for tick. It showed two more gaps, corrected here: the HitDef was spent before the hits of the tick instead of after (system.go:2879-2890), so one tick late, and a hit gave the attr as written instead of as it stands.
- 17 reference matches of `samematch` changed. With `HitDef.Attr`, `HitDef.ReversalAttr` and `Context.HitDefContact` left out of the digest, the 23 matches are the same before and after: only the tick the HitDef is spent on moved. The 628 control fights give the same results.
- A ReversalDef that reverses a ReversalDef reads its `sparkxy` (char.go:11498-11501): tested, not recorded.
- Left: item 166, and the projectiles of a helper with `ownprojectile`, whose mark goes to the player.
