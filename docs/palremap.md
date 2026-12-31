# Palette remaps

`RemapPal` (and a helper's or explod's `remappal`) is kept as state, so a host draws from the state of the tick and not from the `RemapPal` event (which is still reported). Ikemen GO keeps the remap in the PalFX a character owns or shares (`PalFX.remap`, char.go:9606-9740); the engine keeps the same, in palette numbers, because it does not know the sheet.

## What the engine keeps

`evaluator.PalRemaps` (WASM: `palFX.remaps`) is a list of `{source: [group, item], dest: [group, item]}`, oldest first. It is on:

| What is drawn | Where the list is |
|---|---|
| a player | `Context.PalRemaps` of the player |
| a helper with `OwnPal` | `Context.PalRemaps` of the helper |
| a helper without `OwnPal` | the PalFX of the fighter `Helper.PalFXOwner` names (0 the player, else the `Serial` of a helper): its own list is empty |
| an explod with `OwnPal` | `Explod.PalRemaps` |
| an explod without `OwnPal` | the PalFX of `Explod.PalFXOwner`, as a helper without |
| a common fightfx explod (animation `F`) | none, whatever its maker has (char.go:7441-7442) |

How the list changes, each as `remapPal` and `forceRemapPal`:

- `source` and `dest` both group -1: the list is emptied (`pfx.remap = nil`: the sheet's own palette map).
- `dest` group -1: the dest is the source (that palette goes back to itself).
- `source` group -1: a force of `dest`, kept as `{source: [-1, 0], dest}`: every palette of the colour count of `dest` is drawn with it, and what was remapped before is forgotten.
- Any other negative number: nothing (the controller does nothing).
- A request already in the list moves to the end (same table, the later write of a palette wins); the list holds at most `MaxPalRemaps` (64) requests, the oldest goes (a documented shortcut).
- `redirectid` names a player (the id of a helper names nobody, with a warning): that player's list changes. A helper without `ownpal` remaps the list it shares.
- A helper with `ownpal` and an explod with `ownpal` start from a copy of their maker's list (the maker's holder's), then force their `remappal` when it is not negative (char.go:7221-7227, 7433-7446). A helper starts from the remaps its maker made before its Helper controller in the same tick.
- A new round keeps a fighter's list (char.go:4056-4062, the PalFX is cleared, not made anew): `TeamRunner.NextRound` and the WASM `resetRound` carry it; a Turns member that comes in starts with none. A host that starts a new `RoundRunner` for each round copies `Runtimes[i].Context.PalRemaps` itself. Helpers and explods do not outlive the round.
- A list is never changed in place; a character that never remaps has `nil`, no allocation.

The list is left out of `samematch`'s digest (nothing in the simulation reads it).

## What a host does

Ikemen GO keeps a table over the sheet's palettes (`paletteMap`: palette index to palette index) per PalFX, and draws a sprite with `table[sprite palette]`, one lookup, not a chain: `1,1 -> 1,2` then `1,2 -> 1,3` draws a sprite of 1,1 with 1,2. The host plays the list in order on such a table, as `remapPal`/`forceRemapPal` do (the test resolver in `evaluator/palremap_test.go` is the reference, on a made-up palette list). Starting from `table = nil`, for each `{source, dest}`:

1. `source[0] == -1` (a force): look `dest` up in the sheet's palette table (group, item -> palette index). If it is missing, skip the entry (the earlier remaps stay). Else `table` is the identity, then `table[i] = di` for every palette `i` whose number of colours is that of `di`.
2. Otherwise look `source` and `dest` up; skip the entry if either is missing or their palettes do not have the same number of colours (earlier remaps stay).
3. If `table` is nil, start it as a copy of the palette list's own map (the identity, except what an SFF v1 load redirects).
4. `table[si] = di`; and `table[d] = di` for each palette `d` the sheet says holds the same data as `si` (SFF v2 duplicates); and for an SFF v1 sheet when `source` is `1,1`, also for the palette of sprite 0,0 and the palette of sprite 9000,0.
5. An empty list is no table: draw with the palette list's own map.

SFF v1 with ACT palettes: the sheet's palette table is `1,i+1` for the ACT files that exist (`1,1` is the sheet's own palette 0 when no ACT file is 1); every ACT has 256 colours; the colour count of a palette is its length. Before anything else, Ikemen GO remaps `1,1` to `1,palno` for an SFF v1 character in its first round (system.go:2572-2575): the host does it once per fighter at the start, `rt.Context.PalRemaps = rt.Context.PalRemaps.AfterRemapPal([2]int{1, 1}, [2]int{1, palno})`, so a later clear removes it as in Ikemen GO. SFF v2: the palettes are the sheet's own, an ACT file replaces the data of `1,i+1` (or adds a palette); the duplicates of step 4 come from the sheet.

What the engine cannot decide and the host does: a palette that does not exist, a different colour count, the duplicates and the sprites of step 4, the table's starting map, `palno`. The triggers that read the remap (`DrawPal`, `ExplodVar(drawpal)`, `ProjVar(drawpal)`) ask the host for the palette drawn (`SpriteSheet.DrawPal` and `FirstDrawPal`), with the entries as they stand at that point of the turn (decision 076).

## Not done

- `ModifyExplod`'s `remappal` (bytecode.go:7734) and `palfx` parameters, and projectiles' `projremappal`.
- A remap of an id that is a helper's.
- The order of a remap and an Explod or Helper made in the same tick holds for the same fighter only; a remap that a helper's controller makes to its player lands with the player's explods.
- Ikemen GO's `gi().remappedpal` (read by the lifebar's face), and an ownpal explod made when its maker has no remap, which Ikemen GO cannot remap afterwards (an empty table, `SwapPalMap`, image.go:602-608).
