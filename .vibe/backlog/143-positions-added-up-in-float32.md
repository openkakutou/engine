---
status: todo
depends_on: [145]
---
# Positions added up in float32

## Description
Ikemen GO v1.0.0 keeps a position and a speed in float32, the engine in float64: after a long way the two are up to 0.0002 apart. It shows only where a trigger cuts a position to a whole number. Seen on 2026-12-30 in the game's match `probe-match-throws`: Brakk is at -697.00018 there, `StageFrontEdgeDist` reads 382 and the engine 383, from tick 841 to the end of the throw. The match keeps this gap in its baseline (1054 of 1088 frames the same).

Not known: how many matches of the reference would change, and whether every addition of a tick is in the same order.

## Acceptance Criteria
- [ ] `probe-match-throws` is identical on its 1088 frames, and no other recorded match has fewer identical frames than before
