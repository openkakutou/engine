---
status: done
depends_on: []
---
# What a consumer needs to draw every shadow

## Description
The game draws the shadows of fighters and helpers (game#127). The engine does not give:
- the Explod controller's `shadow` and `reflection`, the Projectile's `projshadow` and `projreflection`;
- `ModifyShadow` and `ModifyReflection` as events with their parameters;
- a helper's own `size.shadowoffset` (its `size.*` are read since decision 050: check);
- the shake of a fighter that is hit;
- the destination alpha of an animation frame's blend (Ikemen GO draws the shadow at 255 less that alpha).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each is on the value the consumer already reads, with Ikemen GO's default, and docs/localcoord.md or its own page says so (docs/shadows.md)
- [x] How many characters of the collection write each one is given (`~/workspace/ikemen-quick-versus/chars`, 473 characters, grep of the .cns, .st, .inc and .zss files, 2026-12-24): `ModifyShadow` 0, `ModifyReflection` 0, an Explod's `reflection` 0, a `projreflection` 0, a `shadow =` line 222 (in Explods and elsewhere: not told apart), `projshadow` 114 characters (472 lines of 0,0,0, 370 of -1, 110 of 150,150,150, 38 of -1,-1,-1, 30 of 68,68,68). A helper's own `size.shadowoffset` is not counted.
