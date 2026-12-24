---
status: done
depends_on: []
---
# Received Damage and Hits Landed per Tick

## Description
Ikemen GO's combo counter sums, per side, each hit character's `receivedDmg` and `receivedHits` (`src/fightscreen.go:5596-5604`). `receivedDmg` grows on every life loss while hit (`src/char.go:8954`) and resets when the character guards or leaves the hit state, unless dizzy (`src/char.go:12647`, `12678-12679`). The engine exposes only the last hit's `GetHit.HitCount` and `GetHit.Damage`, and no dizzy flag, so `game` rebuilds the damage from life changes after each tick. It cannot tell a one-hit combo that restarted within one tick from a fall's damage, and it drops the damage through a dizzy recovery.

Found by `game#083`'s review (2026-12-04): its combo damage keeps a `shortcut:` note on these two cases.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision `038`).

## Acceptance Criteria
- [x] Each fighter's runtime carries Ikemen GO's received damage and received hits, updated and reset where Ikemen GO does it, dizzy recovery included
- [x] An end-to-end scenario through `Tick` pins the received damage of a combo with a fall and of a combo restarted within one tick

## Result (2026-12-24)
v2.102.0, decision 060. `ReceivedDamage`, `ReceivedHits`, `HitCount`, `UniqHitCount` and `GuardCount` count as Ikemen GO. The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
