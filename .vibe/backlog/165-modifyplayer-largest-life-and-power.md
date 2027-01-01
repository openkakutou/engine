---
status: in_progress
---
# The Largest Life and Power a ModifyPlayer Gives Last the Round

## Description
In Ikemen GO v1.0.0 `ModifyPlayer` changes the largest life and the largest power of a player until the next round starts (bytecode.go:14579-14624), which computes them again (`SetupCharRoundStart`, system.go:4249-4300). The engine holds the largest life in two places, so in a team match the change lasts one tick (`setTeamPlace` writes the old one back), and one on one it stays for the rounds after. `powermax` is accepted and does nothing: `Context.PowerMax()` is read from the character's constants.

## Acceptance Criteria
- [ ] The largest life changed by `ModifyPlayer` stays until the end of the round, one on one and in a team, and everything that reads it (triggers, clamps, the score of a team at the end of the time) takes it
- [ ] The next round starts with the largest life of the match, and the life v1.0.0 gives
- [ ] `powermax` does the same for the power
- [ ] Recorded matches show it, two rounds and the power bar included

## Notes
- Found on 2027-01-01 by the review of the game's life bar. Check every other parameter of `ModifyPlayer` at the same time.
