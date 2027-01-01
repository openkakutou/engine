---
status: done
---
# p2getp1state Is Read and Never Applied

## Description
A `HitDef` or a `ReversalDef` with `p2stateno` says with `p2getp1state` whose state the fighter hit plays: the attacker's (1, what `p2stateno` gives by default) or its own (0). The engine accepts the parameter and always plays the attacker's. Ikemen GO v1.0.0: char.go:10973-10976 for `p2stateno`, char.go:12571-12573 for the common get-hit states, bytecode.go:7664-7668 and 8996-9003 for how it is set.

Observed: in the game's recorded match `probe-borrow-stop`, tick 164, the fighter hit with `p2stateno = 9400` and `p2getp1state = 0` is at x 140 in v1.0.0 and 280 in the engine, which gives it the space of the attacker. 88 state files of the local collection write a parameter of this name, some with the value 0.

## Acceptance Criteria
- [x] With `p2getp1state = 0`, the fighter hit enters its own state `p2stateno`, in its own space; with 1, or not written, the attacker's, as today
- [x] The common get-hit states are the attacker's when v1.0.0 makes them so, and its own when it guards
- [x] `probe-borrow-stop` reads the same as v1.0.0 on its 560 frames, `probe-given` on its 960

## Notes
- A `ModifyHitDef` that writes `p2stateno` sets it back to 1 (bytecode.go:7664-7668).
- Recorded in the game's matches `probe-borrow-stop` (560 frames) and `probe-given` (960 frames), the same tick for tick. They showed more than the parameter: a state the character does not have is entered empty by `p1stateno`, `p2stateno` and every other change (stateChange1, char.go:6640-6647), keeps the HitDef and the contact counters, and holds the fighter until the next change; the engine refused it.
- Six of the 628 control fights changed, each by such a state: Benimaru (XIII) (`p2stateno = 1022`), May (`p2stateno = 246`), Kliff, Chipp, Millia and Axl (an attack armed before a state 225 their loaded files do not define).
- `p1stateno` and `p2stateno` give the states of the character whose state ran the HitDef, or whose code threw the projectile (char.go:835-841).
- A projectile with `p1stateno` does not hit when its thrower was hit in the same tick (char.go:10831).
- Left: item 169.
