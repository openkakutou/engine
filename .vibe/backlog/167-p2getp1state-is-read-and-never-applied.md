---
status: in_progress
---
# p2getp1state Is Read and Never Applied

## Description
A `HitDef` or a `ReversalDef` with `p2stateno` says with `p2getp1state` whose state the fighter hit plays: the attacker's (1, what `p2stateno` gives by default) or its own (0). The engine accepts the parameter and always plays the attacker's. Ikemen GO v1.0.0: char.go:10973-10976 for `p2stateno`, char.go:12571-12573 for the common get-hit states, bytecode.go:7664-7668 and 8996-9003 for how it is set.

Observed: in the game's recorded match `probe-borrow-stop`, tick 164, the fighter hit with `p2stateno = 9400` and `p2getp1state = 0` is at x 140 in v1.0.0 and 280 in the engine, which gives it the space of the attacker. 88 state files of the local collection write a parameter of this name, some with the value 0.

## Acceptance Criteria
- [ ] With `p2getp1state = 0`, the fighter hit enters its own state `p2stateno`, in its own space; with 1, or not written, the attacker's, as today
- [ ] The common get-hit states are the attacker's when v1.0.0 makes them so, and its own when it guards
- [ ] `probe-borrow-stop` reads the same as v1.0.0 on its 560 frames

## Notes
- A `ModifyHitDef` that writes `p2stateno` sets it back to 1 (bytecode.go:7664-7668).
