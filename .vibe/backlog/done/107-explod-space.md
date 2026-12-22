---
status: done
depends_on: []
---
# An explod's own space

## Description
Ikemen GO places an explod in stage or screen space from its `space` parameter, and only falls back to its postype when it has none (src/char.go:1996-2003, 2468 @ 54d4148a). The engine accepts `space` (statemachine/ikemen_params.go) but does not report it on `Explod`, so the game decides from the postype alone: Luffy's super background (`space=screen`, postype p1, States/SUPERS.CNS:748) slides with the camera now that it moves vertically (game item 106).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `Explod` reports the space Ikemen GO would use, ModifyExplod included, and the game draws from it

## Result
`Explod.Space` tells the space, `Explod.PlacedAt` the place for the camera after its step. The review also found the explods' facing, binding and ModifyExplod wrong; they were corrected, the doubtful points by running the Ikemen GO nightly on modified Kung Fu Men. Left: an explod on p2 is bound to nobody; a stage explod placed from an edge moves during its bind time.
