---
status: in_progress
---
# A Fighter of No Team Does Not Stop the Match

## Description
In a one-on-one match, a fighter that `ModifyPlayer` makes neutral (`teamside = 0`) or sends to the other side leaves the other one without an enemy. `Tick` then fails with "no enemy on the field" (`playerTurn`, `tick_turns.go`) and the match stops. In Ikemen GO v1.0.0 the fighter simply finds nobody and the match goes on (read in `isEnemyOf`, not recorded).

## Acceptance Criteria
- [ ] A match recorded on v1.0.0 where a fighter becomes neutral, then comes back, is the same here, tick by tick
- [ ] In a team match too, a fighter with no enemy left on the field acts without an error

## Notes
Found on 2026-12-31 during item 148. The tests of `teamside_slot_test.go` change the side and put it back in one turn because of this.
