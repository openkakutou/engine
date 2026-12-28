---
status: todo
depends_on: []
---
# The dialogue of a match's end

## Description
In Ikemen GO v1.0.0 a character dialogue that is not forced plays before the first fight or at the end of the match (`motif.go:3160-3172`). The engine only plays the first (`dialogueRun.after`, `roundflow.go`): the lines a character gives after the deciding KO are never shown.

What v1.0.0 does, by its source, not recorded:
- From the decision of the round that ends the match, as long as a player has lines (`matchEndDialoguePending`, `system.go:3226-3246`), a button does not skip the poses, the fade out does not start and `roundnotover` does not turn the clock back (`3352-3384`, `3486`).
- The dialogue starts once `over.time` has passed after `over.waittime`, the fade out not counted, and only with the match over (`3248-3255`).
- It holds the round's clock while it plays (`fightscreen.go:3488`). Its end starts the fade out (`motif.go:4389-4399`), and the match waits for the fade to end (`3257-3271`).

Why it was not corrected with item 129: it changes when the poses are skipped, when the fade starts and when a round is over, in `round.Clock` and in both runners, and what a host is told of the match's end; a recording must come first.

No character of `~/workspace/ikemen-quick-versus/chars` names `dialogue` (searched on 2026-12-28). Two of `~/retrogaming/Ikemen` do, Sonic and Aggar of SEGA vs CAPCOM, and Kung Fu Man ZSS of the repository: all at the start of a match.
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056).

## Acceptance Criteria
- [ ] A drill match whose winner gives lines after the deciding KO is recorded on v1.0.0, one with a button pressed during the poses
- [ ] The engine plays both tick for tick, in a match of two and in a team match
- [ ] A match without lines ends as before: the whole store stays identical
