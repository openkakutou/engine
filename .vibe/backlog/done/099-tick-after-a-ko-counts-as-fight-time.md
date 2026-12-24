---
status: done
depends_on: []
---
# The tick after a KO counts as fight time

## Description
Ikemen GO counts one more tick of fight time in a round that a KO ends: `stepRoundState` adds to `curPlayTime` (and takes from `curRoundTime`) while `intro` is 0 (src/system.go:3377 @ 54d4148a), and only then takes `intro` below 0 for the KO of the tick before (3385-3391). The engine's round clock steps first and leaves the fight at that tick, so its round timer does not count it (`tick.go`, `result.Fighting`). The game follows the engine (`countFightTick`, game#111), so the round's time is one tick (1/60 s) short of Ikemen GO's, in the run times of Time Attack among others.
A round that ends by time is another case: Ikemen GO reaches 0 and decides in the same step, so no tick must be added there.
Found by the review of game#111 (2026-12-22), from reading both sources; not measured on a recorded match.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The round timer and the fight time the engine reports after a KO are Ikemen GO's, checked on a recorded match that ends by KO; a round that ends by time is unchanged
- [x] The engine offers a way to know whether the coming tick is in the fight, so that the game stops repeating the round clock's step (`InFightAfterStep`, game#111)

## Result (2026-12-24)
v2.102.0, decision 060. The tick after a KO counts as fight time (`FightTime`, `InFightAfterStep`). The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
