---
status: done
depends_on: []
---
# Power Carries Across Rounds as in Ikemen GO

## Description
The engine zeroes each fighter's power at every round reset (`match.NewMatchState`, decision 015), so a one-on-one match through `RoundRunner` and `round.ResetRound` starts every round at 0 power. Ikemen GO resets power only in round 1. Later rounds keep it, unless the match options say otherwise (`src/system.go:4425-4435`: `if s.roundNo == 1 { ... power = 0 }`, then a clamp). Team matches already keep it (`TeamRunner.NextRound`, item 089).

Found by item 089's review (2026-12-03).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision `038`).

## Acceptance Criteria
- [x] A one-on-one match keeps each fighter's power from one round to the next, as Ikemen GO does, and resets it only for round 1
- [x] Decision 015 is superseded by a new decision recording the change
- [x] An end-to-end scenario over two rounds on the reference fixtures pins the carried power

## Result (2026-12-24)
v2.102.0, decision 060. `RoundRunner.NextRound` keeps each fighter's power after round 1, `resetRound` of the WASM build too. The game takes it with this version (its own item). The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
