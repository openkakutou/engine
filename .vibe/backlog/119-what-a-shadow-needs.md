---
status: todo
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
- [ ] Each is on the value the consumer already reads, with Ikemen GO's default, and docs/localcoord.md or its own page says so
- [ ] How many characters of the collection write each one is given
