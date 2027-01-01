---
status: done
---
# A Projectile Keeps Its HitDef as It Was Thrown

## Description
Ikemen GO v1.0.0 fills what the HitDef of a projectile leaves out once, at the throw (`finalizeParams`, char.go:831-1010, called at bytecode.go:8333). `ModifyProjectile` (bytecode.go:8433 onwards) then changes only what it writes. Here the HitDef is read again as the projectile lands, so a changed value also moves the ones that depend on it: writing `ground.velocity` moves the guard velocity, writing `damage` moves the power given.

## Acceptance Criteria
- [x] A `ModifyProjectile` that writes one value leaves every value it does not write as it was at the throw, the version of the thrower included
- [x] The HitDef of a projectile is read once, at the throw, and not at each hit
- [x] No recorded match changes, and the cost test passes

## Notes
- About twenty-five values depend on another one: guard, airguard and down velocity, guard times, `air.type`, the types of animation, `forcestand`, `air.fall`, the five `cornerpush.veloff`, `getpower`, `givepower`, `redlife`, `dizzypoints`, `guardpoints`, `unhittabletime`, `snap` into `mindist`/`maxdist`, the second number of `guard.pausetime`.
- Direction: store the resolved `combat.HitDefParams` on the `Projectile` at the throw, and overlay the written keys. The map of written keys stays for `ProjVar`, the guard distance and the side.
- No `.cns`, `.st`, `.cmd` or `.zss` file of the two collections uses `ModifyProjectile` (searched on 2027-01-01).
- Done: decision 089.
