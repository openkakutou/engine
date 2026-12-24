---
status: done
depends_on: []
---
# Hit type none (a negative hit result)

## Description
The engine has no hit of type none (`ground.type`/`air.type` = None, `HitDefParams.GroundType` 0): every landed hit takes the get-hit change. Ikemen GO makes the result of such a hit, and of a ReversalDef, negative (`hitResult *= -1`, char.go:11506-11516), which changes what follows (decision 060, "Not done"):
- no get-hit state, no get-hit variables beyond those set whatever the type (char.go:11620-11640), no hit pause for the attacker (14267-14272), no hit or combo count (12082-12085, already read by `hitTypeNone` for the received and combo hits only);
- `forceair` turns a hit into a type-none one when the air type is none, and back when the ground type is (char.go:11575-11577);
- `missonoverride`'s default of -1 makes a ReversalDef's grab miss a HitOverride (char.go:11553-11556), and a ReversalDef meets HitOverride slots at all;
- `MoveContact` and `MoveHit` of a type-none hit (char.go:14261, "Hit type None should also set MoveHit").
How many characters of the collection use type none is not counted.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each point follows Ikemen GO, with a test citing its line, or is recorded as a deliberate difference
- [x] A recorded match in the real program shows a hit of type none

## Result (2026-12-24)
v2.104.0. Kung Fu Man edited so that his light punch has `ground.type = None`, recorded in the real program and compared frame by frame: contact and guarded contact (407 frames identical), caught by a HitOverride with `forceguard` (318), caught while guarding without it (324). The type Ikemen GO writes by stance (`gethitvar(type)`) is not modelled.
