# 050: The draws of the `random` of Explod, ModifyExplod and GameMakeAnim, and the scales a consumer draws with

Context: decision 049 left the engine's random draws drifting from Ikemen GO's (Aino 2) and item 118 (the scales the game needs). Ikemen GO is commit `54d4148a` (`~/.cache/ikemen-go-ref/src`).

## Every draw of Ikemen GO's generator in a match

`grep` of `Rand(`, `RandI(`, `RandF(`, `RandF32(`, `Random()` in the source, then the ones a match reaches:

| Draw | Ikemen GO | When | Engine |
|---|---|---|---|
| `Random` trigger | bytecode.go:2696 | each evaluation | done |
| `RandomRange` (`random` operator) | bytecode.go:2162 | each evaluation | done |
| `VarRandom` | bytecode.go:12185 | each run, before the index is checked | done |
| fast recovery from lying down | char.go:13241 | a key pressed while lying with down.recover | done (`fastRecoverFromLyingDown`) |
| `Explod` `random` | bytecode.go:6843-6851 | one `RandF` per part (up to 3, the third too) as the explod is made | done now |
| `ModifyExplod` `random` | bytecode.go:7276-7297 | once, when an explod matches, not for a MUGEN character without a `postype` | done now |
| `GameMakeAnim` `random` | bytecode.go:7829-7843 | like `Explod` | done now, the consumer is given the draw |
| `AssertCommand` with no name | char.go:5721 | a random command | missing (no character of the corpus checked) |
| `TargetDrop` `keepone` | char.go:8845 | a random target kept | missing |
| hit trade of two `ReversalDef` | char.go:11221 | a coin toss | missing |
| AI: cheated command, jams, direction | char.go:13940-13941, input.go:1971-1982 | a CPU-controlled fighter | missing (a differential match is not CPU-controlled) |
| menus, stage and palette choice, music, quotes | motif.go, system.go:5854-6702, music.go | outside a match | not the engine's |

Order inside a tick: the draws of a controller come in its parameter order (compiler_functions.go: `pos` then `random`); the fast recovery comes after every fighter has acted.

The recorded dump does not carry the seed, and it cannot: the only ways to read the generator from the Lua side (`math.random`, `random`, script.go:1015, 4019) draw. The seed was compared through what it decides.

### What the consumer is given

- `Explod`: nothing to add, `random` is folded into the explod's position as Ikemen GO folds it into `relativePos`.
- `ModifyExplod`: the drawn offset is added after `pos` to every explod it changes (`ExplodModification.PosOffset`).
- `GameMakeAnim`: it is an event, and the drawn x and y ride on it as the parameter `randomoffset`; the game adds them to `pos`. The game must draw nothing of its own for it, or its generator and the simulation's drift.

## Results on the recorded random inputs

| Character | Identical before first difference, before and after | Matching overall, before and after | First difference |
|---|---|---|---|
| Aino 2 | 627, 627 | 1045, 1045 | tick 628, P2 in 5110 in Ikemen GO, 5120 here |
| C18 | 802, 802 | 894, 880 | tick 803, P2 in 5101 in Ikemen GO, 5110 here |
| Akane | 830, 830 | 830, 830 | tick 831 |
| Aino | 628, 628 | 628, 628 | tick 629 |
| Kira | 601, 601 | 601, 601 | tick 602 |
| Dark Phoenix | 334, 334 | 348, 348 | tick 335 |

The three draws did not move a first difference. Aino 2's draws before tick 614 are all `VarRandom` of state -2 (`trigger1 = 1`, every tick), the two fast recoveries (ticks 580 and 614) and, from tick 1270, the `Explod` draws (a soul gauge state): the unread `random` of decision 049 is not what drifts before 614. The values at 614 say the same: the draw RandI(1, 13) the engine makes at tick 614 gives 12, and 2 is needed; in the engine's own sequence 2 is found one draw later, 8 later or 14 later, or 7 earlier. One more draw (or the same draw one place later) between tick 580 and 614 in Ikemen GO is the likeliest, in a tick where no key is pressed and Aino only walks and crouches: not found. C18's overall frames fell from 894 to 880 after tick 803, where the first difference of another cause already hides the draws; C18's `Explod` draws are at ticks 524-536 and the frames stay identical to 802.

## Item 118

| Value | Ikemen GO | The consumer reads | Characters of the collection that write it (470 with a state file) |
|---|---|---|---|
| `projscale`, with `size.proj.doscale` the thrower's `size.xscale` and `size.yscale` | char.go:3283-3291, 7915-7919 | `Projectile.DrawScale()`, WASM `projectiles[].drawScale` | `projscale` 101 |
| a helper's own `size.*` | bytecode.go:6126-6226 | `Context.DrawScale()` (its `size.xscale`, `size.yscale`), WASM `helpers[].drawScale`; the boxes, pushes and `Const(size.*)` read the helper's own table | `size.*` in a Helper 364, of which `size.xscale` or `size.yscale` 333 |
| `sparkscale`, `guard.sparkscale` | char.go:761, 11399 | the `HitSpark` event's `sparkscale` parameter (1, 1 without) | 0 |
| an explod's `syncparams` | char.go:2209-2218 | not done | 0 |

Example: a helper written with `size.xscale = 0.5` in a 640-wide character is `drawScale` [0.25, 0.5] (0.5 of the ratio, then 0.5 of its size on x only) where the game drew it at [0.5, 0.5] with its root's size. The count is by a scan of the `.cns`, `.zss`, `.st`, `.cmd`, `.inc` and `.txt` files of `~/workspace/ikemen-quick-versus/chars`, read only.

## `samematch` moves

Green at the start. After this tree one match moves, `baiken` from tick 161. Proof by scratch copies of the tree: with the helper `size.*` switched off the first difference of baiken is tick 213 (the draws); with the draws switched off it is 161 (the sizes). Two other moves appeared on the way and were artifacts of the change, removed: rounding every `Explod` position to a float32 even without `random` moved morrigan 144, hiryu 144 and simul-corpus 141; adding a zero offset to a `ModifyExplod`'s position turned a `-0` into `0` and moved hiryu 300. The digest does not read the event parameters `sparkscale` and `randomoffset`, nor `Projectile.Scale`, `ProjectileSpawn.Scale` and `HelperSpawn.Size` (a new field changes every digest otherwise). `-update-samematch` was not run: baiken stays red.

## Shortcuts

- The draws ignore `ExplodMax` (512): past it Ikemen GO makes no explod and draws nothing. A `GameMakeAnim` is an event, not an explod, so it does not count towards `ExplodMax` or `NumExplod` as in Ikemen GO.
- `ModifyExplod` finds its explods by id at the controller's run from the live ids, the ones made and the ones removed this tick. Since version 2.131.1 `index` chooses one of them.
- `GameMakeAnim`'s `random` is evaluated by the event too: a `random` that itself reads `Random` draws twice.

## Left, named

- Aino 2's missing draw between tick 580 and 614 (above); the three draws of the table marked missing.
- An explod's `syncparams`.
- Item 117's six first differences (Akane 831, C18 803, Aino 629, Aino 2 628, Kira 602, Dark Phoenix 335) were not looked into in this round.
