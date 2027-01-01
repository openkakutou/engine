---
status: done
depends_on: [145]
---
# Positions added up in float32

## Description
Ikemen GO v1.0.0 keeps a position and a speed in float32, the engine in float64: after a long way the two are up to 0.0002 apart. It shows only where a trigger cuts a position to a whole number. Seen on 2026-12-30 in the game's match `probe-match-throws`: Brakk is at -697.00018 there, `StageFrontEdgeDist` reads 382 and the engine 383, from tick 841 to the end of the throw. The match keeps this gap in its baseline (1054 of 1088 frames the same).

Not known: how many matches of the reference would change, and whether every addition of a tick is in the same order.

## Acceptance Criteria
- [ ] `probe-match-throws` is identical on its 1088 frames, and no other recorded match has fewer identical frames than before

## Notes
- Closed on 2027-01-01, the cause was another. The engine's positions are in float32 since decision 061. The fighter of `probe-match-throws` is stopped by the edge of the screen, and that edge is 0.00005 farther in v1.0.0: its camera works in float32, and its zoom slides from 1 to 0.9999995 as it moves, even on a stage that does not zoom. The camera is the game's: its backlog item 218.
