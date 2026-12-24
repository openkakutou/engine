---
status: done
depends_on: []
---
# Round end settings as Ikemen GO

## Description
Two things of Ikemen GO's round end the engine leaves out, read in its source during item 103 (2026-12-22) and not seen on a recording:
- `over.forcewintime`, the longest wait for fighters at rest, is read from the lifebar's fight.def (src/fightscreen.go:3445 @ 54d4148a, at least 1); the engine always takes the default, 900 ticks.
- After `over.hittime` a hit takes no life any more (`roundNoDamage`, src/system.go:1887, src/char.go:8962); the engine has no such limit, so a hit landing late, a helper's for instance, can still take life once the round is decided.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Both settings can be given with the round's timings and act as in Ikemen GO, each with a test citing its line
- [x] The game passes the lifebar's values

## Result (2026-12-24)
v2.102.0, decision 060. `over.hittime` and `over.forcewintime` are round timings, and the round ends `over.waittime + over.time` after its decision. The game passes the lifebar's values with this version (its own item). The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
