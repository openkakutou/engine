---
status: done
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
- [x] Each is on the value the consumer already reads, and docs/localcoord.md says so
- [x] A helper's `size.*` parameters count for its boxes too
- [x] How many characters of the collection write each one is given

## Result
`Projectile.DrawScale`, `Context.DrawScale` (a helper's own `size.*` included, for its boxes and `Const` too), `sparkscale` on the hit spark event (decision 050, docs/localcoord.md). Of 470 characters with a state file: `projscale` 101, a helper's `size.*` 364 (its xscale or yscale 333), `sparkscale` and `syncparams` none, so `syncparams` is not done.
