---
date: 2026-12-23
status: accepted
---
# Palette remaps are kept as state, in palette numbers
**Context:** item 123. `RemapPal` was only an event; 123 of 473 real characters write it (Dark Phoenix stays green instead of red). Ikemen GO keeps a table in the PalFX a character owns or shares (`remapPal`, `forceRemapPal`, char.go:9606-9740) and draws with `table[palette]`, one lookup. 🔒 MUST: verified against Ikemen GO (commit `54d4148a`), decision 038.

**Decision.** The engine keeps the requests, not the table: `Context.PalRemaps`, a list of `{source, dest}` (group, item), oldest first, because everything that decides the table (a palette that does not exist, another colour count, SFF v2 duplicates, the palettes of sprites 0,0 and 9000,0, the sheet's own map) is the sheet's. Normalised as Ikemen GO reads them: both groups -1 empties the list, a dest group -1 is the source, a source group -1 is a force `{-1, 0} -> dest`, any other negative number is dropped. Nothing else is dropped or merged by the engine, so an earlier remap stays when a later one names a missing palette, as in Ikemen GO.

| Alternative | Why not |
|---|---|
| The table (palette index to palette index) | needs the sheet in the engine, which loads none |
| The list of every `RemapPal` | grows by one each tick for Dark Phoenix |
| Last request per source | wrong when the later request names a missing palette, which the sheet decides |

Bound: a request already in the list moves to its end (the table is the same: a write of a palette is overwritten by the later write of the same palette, a force or clear by anything after, and no request reads the table, apart from the first which starts it from the sheet's map, which any valid one does alike); `evaluator/palremap_test.go` shows it on 400 random sequences against a resolver that plays Ikemen GO's code on a made-up palette list. Past `MaxPalRemaps` (64) different requests the oldest goes (a shortcut, only wrong if a later request names a missing palette).

**Where.** `Context.PalRemaps` for a player or a helper with `ownpal`; a helper without it is drawn with its `PalFXOwner`'s. `Explod.PalRemaps` for an explod with `ownpal`, a copy of its maker's with its `remappal` forced (char.go:7433-7446); a helper with `ownpal` likewise (7221-7227). The RemapPal controller queues a `PalRemapOp`; the engine applies it with the explod steps (`ExplodStepRemap`), in the order the controllers ran, on the maker's holder or the player `redirectid` names. A new round keeps the list (char.go:4056-4062): `TeamRunner.NextRound`, WASM `resetRound`.
**State.** A list is never changed in place (copy on write), so snapshots and rollback keep theirs; `nil` for a character that never remaps; at most 64 entries for one that remaps every tick (a same request again returns the same list, no allocation). The digest of `samematch` leaves it out (nothing in the simulation reads it), every digest unchanged (`go test ./samematch`, no `-update-samematch`). The event is still reported.
**Not done:** see docs/palremap.md (ModifyExplod, projectiles, helper ids, the drawpal triggers).
