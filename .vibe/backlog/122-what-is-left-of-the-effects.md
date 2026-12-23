---
status: todo
depends_on: []
---
# What is left of the effects next to Ikemen GO

## Description
Left by item 121 (decision 053, "Not done"), each with its source line there:
- an explod is placed from where its owner is when the tick ends, not when its controller ran;
- the explods that exist are updated before the tick's modifications; Ikemen GO modifies, then updates, so a relative `removetime` on an older explod is one tick too long;
- a ModifyExplod's `remappal` and `palfx.*` are not applied, nor the interpolation of an explod's PalFX;
- a bound explod whose helper is gone moves by its velocity; Ikemen GO holds it still (char.go:2181-2199);
- a PalFX is not cleared at a new round (char.go:4056).
How many characters of the collection show each is not counted.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each point is counted on the collection, then follows Ikemen GO or is recorded as a divergence
