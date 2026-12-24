---
status: todo
depends_on: []
---
# Record a match that ends by KO

## Description
None of the four recorded matches holds a KO: the lowest life in their `ikemen.jsonl` is 808 of 1000. The tick a KO is decided on, the round state, the winner, the double KO and the poses after it follow a reading of Ikemen GO's source (decision 039, char.go:12612-12617 and 12775-12793, system.go:3385 and 3554-3640 @ 54d4148a), never a trace. Item 099 needs the same recording. Also to check there: the engine keeps the first round result, where Ikemen GO goes on deciding until the round has ended (system.go:3585-3591), so a second KO a few ticks later may be a double KO.
Found by item 093 (2026-12-22).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] A match recorded in Ikemen GO ends by KO and is compared frame by frame through the poses, in the differential suite
- [ ] A second match, or the same, holds a KO followed by the winner's own a few ticks later
- [ ] Each difference found is fixed or recorded with its proof

## Round 11
`testdata/differential/kfm-ko` (Kung Fu Man against himself, P2 at 40 life, `p2life`): a KO at tick 274, RoundState 3 for 70 ticks (the winner, in its punch, is not at rest), RoundState 4 and the winner's pose (state 181), the round's end: 645 of 646 frames identical. The 646th is a tick the real program plays after the round is over (RoundState 4, nothing changes), which the runner does not play (`Over` stops it); the NextRound of a longer match plays it as the first of the next round. The second match, `testdata/differential/kfm-doubleko` (a double KO on one tick, both at 23 life): both at 0 life at tick 245, RoundState 3 at 246, 4 at 316, 616 of 616 frames identical. The real program then starts another round at tick 617 (life 1000 again, RoundState 0): a draw does not end a one-round match, while the differential harness stops at the first round's end (`EndsMatch` of `RunEngine`), so the script stops at 616. Whether the engine's own round runner ends a one-round match on a draw is not checked. the winner's own KO a few ticks after the other's was not built (a hit that lands second on a fighter already hit cannot be made with two Kung Fu Men).
