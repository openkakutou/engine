---
status: in_progress
depends_on: [150]
---
# The Version a HitDef Is Read With

## Description
v1.0.0 fills what a `HitDef` leaves out (the guard times, the corner push, the defaults that differ between MUGEN and Ikemen GO) as the controller runs, with the version of what runs then (`stWgi`: the owner of the state, or the fighter itself in a negative state; bytecode.go:7997, 8035 and 8333, char.go:831-1010). Here part of it is decided when the hit lands (`setGuardTimes`, get_hit.go; `setCornerPush`, cornerpush.go), with the version the attacker has at that moment. They differ when the attacker leaves a custom state between the two, when a negative state arms the hit from a custom state, and for a projectile.

## Acceptance Criteria
- [ ] The version is kept with the HitDef when it is armed, a projectile's too, and nothing about it is read from the attacker when the hit lands
- [ ] A `Tick` test for each of the three cases above, that fails before
- [ ] No match changes, or the change is proven closer to v1.0.0

## Notes
- `setCornerPush` reads the version of the striker itself and `setGuardTimes` that of the owner of its states, so one hit can mix the two today. The multiplier's default is read in `posUpdate` in v1.0.0 (char.go:9746-9760), not with the HitDef: it goes with `checkCornerPush`.
- Read in the source on 2026-12-31 while correcting item 150, not seen in a match. Only between characters of different versions.
