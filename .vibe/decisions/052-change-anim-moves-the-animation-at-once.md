---
date: 2026-12-23
status: accepted
---
# ChangeAnim moves the animation the moment it runs
**Context:** ChangeAnim recorded its `elem` and `elemtime` on the Context, and `Tick` turned them into an elapsed time after the current state had run (decision 020), because the state machine had no animation data then. The Context has carried the animations since, for the AnimElem triggers. A character that speeds its animations up in state -2 (`value = anim`, `elem = AnimElemNo(0) + 1`) therefore jumped over the very tick its current state waited for: Ranko's `trigger1 = AnimElem = 4` was never true and no projectile left. 247 of the collection's 470 character folders write such a ChangeAnim, 345 one with any `elem` (text scan, 2026-12-23).
**Decision:** `Context.SetAnimElem` moves the animation as the controller runs, looking the element up in the animations the fighter shows (its opponent's for ChangeAnim2). `Context.AnimElem` and `AnimElemTime` are gone.
**Reason:** Ikemen GO's setAnimElem acts at once (char.go @ 54d4148a): every trigger read later in the tick sees the new element.
**Checked:** seven of Ranko's eight states with a Projectile throw it when forced, none before; Aino stays identical to the real program over 1311 frames, and the five other recorded characters are not worse; none of the 19 reference matches moves.
**Also in this change:** a comma with nothing after it in an old-style `AnimElem = 3,` compares with 0, as Ikemen GO's evaluateComparison does (compiler.go:1115-1134). Zangief (CVS2) writes one in state 1350, which stopped the match.
