---
status: done
depends_on: [154]
---
# A Held Player Uses the Commands of the One That Holds It

## Description
A player held or thrown by a MUGEN character runs that character's states, whose `command = "mash"` names a command of that character's `.cmd`. Ikemen GO v1.0.0 steps the list of every player with the keys of the fighter (char.go:12526-12531, 13306-13312) and reads the name and the command in the list of the owner of the states, but for `recovery` (bytecode.go:2194-2212). Here a fighter only has its own list stepped: a name it does not have never reads true, and one it defines otherwise asks for other keys.

## Acceptance Criteria
- [x] A player in the states of a MUGEN character that read a command only that character defines gets out by pressing its keys, with a `Tick` test that fails before
- [x] A name both define asks for the keys of the owner of the states; `recovery` for the player's own
- [x] Through a redirection, a MUGEN character's name is read at the place it has in its owner's list (the known limit of decision 085)
- [x] A command begun before the throw is recognized as v1.0.0 does, whose lists are always stepped
- [x] A tick costs no more when nobody is held, or the cost is measured and written

## Notes
Found by the reviews of item 154 on 2026-12-31, read in the source. The test `TestTick_AFighterActingFirstReadsTheCommandItsEnemyMakesThisTick` has a P1 without P2's command: v1.0.0 would read false there.
- Done on 2026-12-31 (decision 086). Of the 628 fights, four change, each at a tick where a name only the holder defines is pressed: Eko (`hold_x` in state 1026, the winner changes) and Blanka Groove A, K and P (`up`, `fwd` and their like in state 811). The cost of the last criterion is in the decision.
