---
status: in_progress
---
# One Way to Make a Fighter's Runtime

## Description
`NewFighterRuntime` makes a runtime from the states alone, without the character's program: a second copy of what `FighterProgram.NewRuntime` does, which forgets what is added to the first (the names of the commands, item 157). Only tests call it.

## Acceptance Criteria
- [ ] Every runtime is made by `FighterProgram.NewRuntime` or `NewRoundRuntime`, those of the tests too, and `NewFighterRuntime` is gone
- [ ] No match changes

## Notes
It is exported: its removal goes in the changelog.
