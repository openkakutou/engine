---
status: done
depends_on: []
---
# Effects changed in the tick they are made, and their colours

## Description
Found next to the real program (game#147, captures of 2026-12-22):
- Saiki's gauge (explod 20061) is removed, made again and scaled by a ModifyExplod in the same tick (helpers.cns:2923-3052). The engine applies removals, then changes, then new explods (explod.go `spawnExplods`), so the new one keeps a scale of 1 and shows a full bar; Ikemen GO runs each controller at once;
- Ash's gauge: the "0" has `ownpal = 0` and takes the PalFX `color = 10` his system helper runs (char.go:2378-2383, 9484 @ 54d4148a). The engine gives neither `Explod.OwnPal`, nor an explod's PalFX parameters, nor RemapPal, nor a helper's PalFX apart from its root's;
- the drawing order needs an explod's `layerno` and `under`, and a projectile's `projsprpriority`.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Explod, ModifyExplod and RemoveExplod take effect in the order they run; Saiki's bar is empty at no power
- [x] The values above are on what the consumer reads, with Ikemen GO's defaults

## Result (2026-12-23)
v2.95.0, decision 053. The 628 matches of the collection: no new error, 27 play differently. Aino stays identical to the real program over 1311 frames. Ten reference matches replaced, causes in the decision. Saiki's gauge is checked by a test that runs its three controllers in one tick, not yet on the screen (game#149). What is left is item 122.
