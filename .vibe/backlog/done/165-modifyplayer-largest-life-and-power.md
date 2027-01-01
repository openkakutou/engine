---
status: done
---
# The Largest Life and Power a ModifyPlayer Gives Last

## Description
In Ikemen GO v1.0.0 `ModifyPlayer` changes the largest life and the largest power of a player for the rest of the match, the rounds after included (bytecode.go:14579-14624, seen in the game's `probe-max`). The engine holds the largest life in two places, so in a team match the change lasts one tick (`setTeamPlace` writes the old one back). `powermax` is accepted and does nothing: `Context.PowerMax()` is read from the character's constants.

## Acceptance Criteria
- [x] The largest life changed by `ModifyPlayer` stays, one on one and in a team, and everything that reads it (triggers, clamps, the score of a team at the end of the time) takes it
- [x] The next round keeps it, and starts with the life v1.0.0 gives
- [x] `powermax` does the same for the power
- [x] Recorded matches show it, two rounds and the power bar included

## Notes
- Found on 2027-01-01 by the review of the game's life bar. The review read in the source that the next round computes the maxima again: the recording shows it does not, `SetupCharRoundStart` runs once a match (`runMatch`, system.go:4033) and when a Turns member comes in.
- Recorded one on one (`probe-max`). In a team, and at a Turns change, tests hold what the source says, no recording does.
- Left out: a powermax given to a member that is not the first of a team sharing its power is clamped on that member's maximum, where v1.0.0 clamps on the first's (char.go:9032-9039).
- Parameters of `ModifyPlayer` still without effect, each told in `Context.Unsupported`: displayname, lifebarname, helpername, helpervar.id, movehit, moveguarded, movereversed, movecountered, hitpausetime, pausemovetime, supermovetime, unhittabletime, attack, defence, alive, ailevel.
