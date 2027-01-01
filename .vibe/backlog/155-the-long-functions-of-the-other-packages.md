---
status: in_progress
depends_on: [145]
---
# The Long Functions of the Other Packages

## Description
Item 145 cut the functions of the root package. Five of more than 100 lines are left elsewhere that are not a list of like cases: `parser.parseIdentifierOrCall` (`evaluator/parser.go`), `applyPause` (`statemachine/pause.go`), `applyTargetOp` (`statemachine/target.go`), `ParseHitDefAt` (`combat/combat.go`) and `StepWith` (`input/matcher.go`). They are cut the same way: code moved, not changed.

## Acceptance Criteria
- [ ] Each of the five reads as named parts, none longer than about 100 lines
- [ ] No match changes, and a tick allocates no more than before (`StepWith` runs several times a tick)

## Notes
- `tickHelper` (12 parameters) and `tickOrFreeze` take one by one what the steps of a tick share (`tickRun`): to shorten in the same item.
- `collectFrames` reads, for a player, the P2 its turn began with, and for a helper the one it has now (`tick_after_turns.go`): to check against v1.0.0 when `ChooseP2` changes it in the turn. Not seen in a match.
