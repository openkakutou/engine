---
status: todo
depends_on: []
---
# Round end settings as Ikemen GO

## Description
Two things of Ikemen GO's round end the engine leaves out, read in its source during item 103 (2026-12-22) and not seen on a recording:
- `over.forcewintime`, the longest wait for fighters at rest, is read from the lifebar's fight.def (src/fightscreen.go:3445 @ 54d4148a, at least 1); the engine always takes the default, 900 ticks.
- After `over.hittime` a hit takes no life any more (`roundNoDamage`, src/system.go:1887, src/char.go:8962); the engine has no such limit, so a hit landing late, a helper's for instance, can still take life once the round is decided.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Both settings can be given with the round's timings and act as in Ikemen GO, each with a test citing its line
- [ ] The game passes the lifebar's values
