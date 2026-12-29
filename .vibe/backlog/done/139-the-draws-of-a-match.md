---
status: done
depends_on: []
---
# The draws a match allows

## Description
In Ikemen GO v1.0.0 a side that has reached the most draws a match allows loses a drawn round (`maxDrawsReached` and `effectiveLoss`, `src/system.go`). The engine counts no draws (shortcut of `winsWith`, `roundrunner.go`): a drawn round is won by nobody.

Seen on 2026-12-29 by a reviewer: two Turns teams of the game whose every round ends in a double KO were still fighting after 105 rounds. Not compared with the real program.

## Acceptance Criteria
- [x] A match recorded on Ikemen GO v1.0.0, one on one and in Turns, ends after draws as there, on every tick (`drill-draws`, `drill-turns-draws`, `drill-turns-draws-ids`, 2026-12-29)
- [x] The wins, `MatchOver` and `ConsecutiveWins` of a round drawn once too often are v1.0.0's (the first two recorded, the third read in `system.go:3331-3349`)
