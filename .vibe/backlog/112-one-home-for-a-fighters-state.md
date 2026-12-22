---
status: todo
depends_on: [111]
---
# One home for a fighter's state

## Description
A fighter's state lives in `state.Fighters`, in its `Context`, and in the `Opponent` copies the others read. 27 lines keep them in step, and `game` writes life and power twice. Bugs of the last two months: fields lost after the hit phase (c9f696d), a helper reading a player before it moved (e1e2b8e), projectiles never counted (item 109). Ikemen GO reads the other fighter where it is (`sys.chars`).
First the two copies of the fighter's own state become one; then the others read it by slot, instead of a copy. The second step changes who sees what within a tick: each difference is checked against Ikemen GO.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `Context` holds the only copy during a tick, and `game` writes each value once
- [ ] A redirection reads the fighter itself; `Opponent`, `snapshotOf` and `fillContext` are gone
- [ ] No allocation is added to a tick (item 067)
- [ ] Every match of item 110 is the same, or its change is confirmed against Ikemen GO
