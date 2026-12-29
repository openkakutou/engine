---
status: done
depends_on: []
---
# ModifyProjectile, and the angle of a projectile

## Description
Kakou v0.6.0's drone shoots at an angle and its shot speeds up. Recorded on Ikemen GO v1.0.0 on 2026-12-29, the match differs here: the shot lands later (tick 287 there), and it is drawn flat.
- `ModifyProjectile` is not known to the engine (Ikemen GO v1.0.0, `modifyProjectile.Run`, bytecode.go; `getMultipleProjs`, char.go:7664). It changes the projectiles of the player `redirectid` names: a helper that does not own its projectiles changes nothing without it.
- `projangle` (with `projxangle`, `projyangle`, `projclsnangle`, `projclsnscale`, `projxshear`, `projwindow`) is accepted by the loader and never read (`projectileSub`, compiler_functions.go).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified against Ikemen GO v1.0.0.

## Acceptance Criteria
- [x] The two matches of Kakou v0.6.0 with the drone are identical to the recordings
- [x] ModifyProjectile changes each parameter of a Projectile it can write there, or the ones left out are listed with the reason
- [x] The game draws a projectile at its angle

## Result
- `kakou-gadgets` (1022 frames) and `kakou-gadgets2` (763 frames) are identical to the recordings on v1.0.0. The reference matches of `samematch` did not change.
- Left out, listed in `statemachine/projectile.go`: `projdepthbound`, `projxangle`, `projyangle`, `projclsnscale`, `projclsnangle`, `projwindow`, `projxshear`, `projprojection`, `projfocallength` and the shader parameters. `Projectile` does not read them either, and no character of the collection writes `projangle` or `ModifyProjectile`.
- The game draws the angle since its item 194.
