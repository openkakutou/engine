---
status: todo
depends_on: []
---
# The scales a consumer needs to draw projectiles, helpers, sparks and effects

## Description
Ikemen GO draws these with a scale the engine does not give, so the game draws them at 1 (found while doing game#142):
- a Projectile's `projscale` (char.go:3289, 7917 @ 54d4148a);
- a Helper's own `size.xscale` and `size.yscale` (and its other `size.*` parameters): it reads its root's constants;
- a HitDef's `sparkscale` (char.go:11399);
- an Explod's `syncparams` (char.go:2209).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each is on the value the consumer already reads, and docs/localcoord.md says so
- [ ] A helper's `size.*` parameters count for its boxes too
- [ ] How many characters of the collection write each one is given
