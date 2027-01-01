---
status: done
depends_on: [145]
---
# The Long Functions of the Other Packages

## Description
Item 145 cut the functions of the root package. Five of more than 100 lines are left elsewhere that are not a list of like cases: `parser.parseIdentifierOrCall` (`evaluator/parser.go`), `applyPause` (`statemachine/pause.go`), `applyTargetOp` (`statemachine/target.go`), `ParseHitDefAt` (`combat/combat.go`) and `stepCommands` (`input/matcher.go`, called by `StepWith`). They are cut the same way: code moved, not changed.

## Acceptance Criteria
- [x] Each of the five reads as named parts, none longer than about 100 lines
- [x] No match changes, and a tick allocates no more than before (`StepWith` runs several times a tick)

## Notes
- `tickHelper` (12 parameters) and `tickOrFreeze` take one by one what the steps of a tick share (`tickRun`): to shorten in the same item.
- `collectFrames`: compared with v1.0.0, which keeps the player an animation came from: item 161.
