---
status: in_progress
---
# A Projectile That Touches While Its Owner Lies Down

## Description
In Ikemen GO v1.0.0, a projectile whose owner lies down does not hit, and leaves a mark on the owner (`ltypehit`, char.go:10814-10816): at the end of the tick, the state type of the owner's HitDef attr becomes L (char.go:12542-12545). The engine refuses the hit and leaves the attr as it was, so `HitDefAttr` and a reversal can read another value afterwards. It also looks at the owner before the boxes, where v1.0.0 looks after.

## Acceptance Criteria
- [ ] One of our characters, lying down while its projectile touches the opponent, plays a match recorded on Ikemen GO v1.0.0 the same tick for tick, `HitDefAttr` included
- [ ] No other recorded match changes

## Notes
- Found by reading the source while checking every reader of the attrs (item 162), not in a match. Record the match before any code.
- Also seen while reading, to check at the same time: the spark of a ReversalDef that reverses another ReversalDef reads the attacker's `sparkxy` in v1.0.0 (char.go:11498), nothing here (`reversalSpark`).
