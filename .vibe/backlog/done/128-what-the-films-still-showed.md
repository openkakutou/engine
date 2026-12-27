---
status: done
depends_on: []
---
# Effects held by a hit pause, the shake of a hit, one-tick binds, counter hits and clutch wins

## Description
Eight fights were filmed tick by tick on Ikemen GO v1.0.0 and on the game v0.75.0 (2026-12-27). What the engine did otherwise: the slashes of Hiryu vanished at the hit (`ignorehitpause = 0`), no shake for `envshake.*` of a HitDef, effects tied one tick too many, no second "Counter hit" when the victim had just begun its attack, no "Clutch".
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO v1.0.0 (roadmap decision 038, item 056).

## Acceptance Criteria
- [x] Each follows v1.0.0, with a test citing its line
- [x] The 113 recorded matches stay identical
- [x] The films show it

## Result (2026-12-27)
Decision 064.
