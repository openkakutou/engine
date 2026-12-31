---
status: in_progress
depends_on: [154]
---
# A Held Player Uses the Commands of the One That Holds It

## Description
A player held or thrown by a MUGEN character runs that character's states, whose `command = "mash"` names a command of that character's `.cmd`. Ikemen GO v1.0.0 steps the list of every player with the keys of the fighter (char.go:12526-12531, 13306-13312) and reads the name and the command in the list of the owner of the states, but for `recovery` (bytecode.go:2194-2212). Here a fighter only has its own list stepped: a name it does not have never reads true, and one it defines otherwise asks for other keys.

## Acceptance Criteria
- [ ] A player in the states of a MUGEN character that read a command only that character defines gets out by pressing its keys, with a `Tick` test that fails before
- [ ] A name both define asks for the keys of the owner of the states; `recovery` for the player's own
- [ ] Through a redirection, a MUGEN character's name is read at the place it has in its owner's list (the known limit of decision 085)
- [ ] A command begun before the throw is recognized as v1.0.0 does, whose lists are always stepped
- [ ] A tick costs no more when nobody is held, or the cost is measured and written

## Notes
Found by the reviews of item 154 on 2026-12-31, read in the source. The test `TestTick_AFighterActingFirstReadsTheCommandItsEnemyMakesThisTick` has a P1 without P2's command: v1.0.0 would read false there.
