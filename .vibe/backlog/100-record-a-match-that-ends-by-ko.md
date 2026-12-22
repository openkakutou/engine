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
- [ ] A match recorded in Ikemen GO ends by KO and is compared frame by frame through the poses, in the differential suite
- [ ] A second match, or the same, holds a KO followed by the winner's own a few ticks later
- [ ] Each difference found is fixed or recorded with its proof
