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
- [x] ChangeAnim and ChangeAnim2 move the animation at once, for the triggers read after them in the tick
- [x] The cause is found for both and fixed, compared with a recording of the real program
- [x] The projectiles of the collection are counted: for each character with a Projectile controller, a script that forces the state shows one in the engine, and the ones that show none are named

## Result so far (2026-12-23)
Fixed in v2.94.0 (decision 052): seven of Ranko's eight states throw. Every state with a Projectile controller was forced on every character, idle opponent, 200 ticks: of 382 .def files with such a state (2,474 states), 361 throw at least one projectile. The 21 others: 17 write it only in states meant for a helper, which forcing the player does not reproduce (numbers read, not each one checked), GGX_POT turned his off (`trigger1 = 0`), Blanka (SFA)'s asks for a variable, Litchi's is a tag state left after 6 ticks, and Kyo (XIII)'s state 3200 shows an animation his file does not have. 83 files have some states that throw and some that do not, not looked into.
Chun-Li (SSF2, chunli2), fixed by the same version: her `~60$B, $F, x` has no `time`, which the engine read as 1 tick instead of 15. Played with keys (back held 80 ticks, forward, x after 0, 1, 3 or 6 ticks): v2.94.0 throws in the four cases, v2.93.0 in the first two only (2026-12-23).
Left: Ranko next to a recording of the real program.

## Round 11: against the real program (2026-12-24)
Recorded with a probe (decision 061) and compared frame by frame: Ranko against Kung Fu Man, `~D, DF, F, x` twice (state 1000): 370 of 370 frames identical, the projectile at tick 226 in both; Chun-Li (SSF2, chunli2) against Kung Fu Man, `~60$B, $F, x` with the x on the same tick, 1, 3 and 6 ticks after the forward: 808 of 808 frames identical, four throws, at ticks 298, 441, 586 and 734 in both. The same recordings also compare the projectile count (`numProj`) tick by tick, which the round fixed (NumProj counts the projectiles the tick ends with).
