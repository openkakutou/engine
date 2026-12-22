---
status: in_progress
depends_on: []
---
# Some characters throw no projectile

## Description
With the same inputs, Ranko (state 1000) and Chun-Li (chunli2) throw a projectile in Ikemen GO and none here: the engine reports 0 projectiles and no warning in the state that throws it (debug test of game#147, 2026-12-23). How many characters are concerned is not known: 101 of 470 write a `projscale`, more throw projectiles.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

**Cause for Ranko (2026-12-23):** his state -2 speeds every animation up with `ChangeAnim, value = anim, elem = AnimElemNo(0) + 1` (tujyo.cns:1192). The engine only records the element asked for (`Context.AnimElem`) and moves the animation at the end of the tick (`resolveAnimElem`, tick.go), so the states that run after it in the same tick still read the old time, and `trigger1 = AnimElem = 4` is never true: the elapsed time goes from 8 to 11 over the 10 it waits for. In Ikemen GO setAnimElem acts at once. 247 of the collection's 470 character folders write a ChangeAnim whose `elem` reads `AnimElemNo` (345 one with any `elem`), so their hits, sounds, effects and projectiles set on an element may be missed. Chun-Li (SSF2, chunli2) does throw hers in the engine when the state is forced: her cause is another one, perhaps in the game or the command.

## Acceptance Criteria
- [ ] ChangeAnim and ChangeAnim2 move the animation at once, for the triggers read after them in the tick
- [ ] The cause is found for both and fixed, compared with a recording of the real program
- [ ] The projectiles of the collection are counted: for each character with a Projectile controller, a script that forces the state shows one in the engine, and the ones that show none are named
