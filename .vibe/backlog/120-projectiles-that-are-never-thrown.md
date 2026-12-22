---
status: todo
depends_on: []
---
# Some characters throw no projectile

## Description
With the same inputs, Ranko (state 1000) and Chun-Li (chunli2) throw a projectile in Ikemen GO and none here: the engine reports 0 projectiles and no warning in the state that throws it (debug test of game#147, 2026-12-23). How many characters are concerned is not known: 101 of 470 write a `projscale`, more throw projectiles.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The cause is found for both and fixed, compared with a recording of the real program
- [ ] The projectiles of the collection are counted: for each character with a Projectile controller, a script that forces the state shows one in the engine, and the ones that show none are named
