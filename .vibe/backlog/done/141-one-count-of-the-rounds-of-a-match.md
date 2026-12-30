---
status: done
depends_on: []
---
# One count of the rounds of a match

## Description
Decision 073. The rounds won and drawn are counted in `RoundRunner`, in `TeamRunner` and in `game`'s `Match.Progress`. After Reset Positions they parted (corrected in the game 0.86.0 by handing the new runner the draws still allowed; the wins it had counted are still lost, `match.go`, `resetRound`).

To do after `Text` (item 135), with item 140. Agreed with the Product Owner on 2026-12-29.

## Acceptance Criteria
- [x] The two runners share one count, on `round.Progress`; a host reads it and `game` keeps none of its own
- [x] The core (`Tick`, `TickTeams`) counts no round
- [x] A test plays Reset Positions after a won round and after a drawn one: the fighters read the count the game shows
- [x] The reference matches do not change, and `docs/architecture.md` shows the three layers
