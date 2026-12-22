# Drawing a fighter written in another localcoord

A character writes its positions, speeds, boxes and offsets in the space of its
`.def` `[Info] localcoord` (Kung Fu Man 320 by 240, Ash XIII 854 by 480). The engine keeps
each fighter's numbers in that space and converts only where two spaces meet
(`.vibe/decisions/045`). This page is for the one who draws the match: for each
thing on the screen, which space its `x` and `y` are in and which ratio draws it. The
ratios are on the values you already read; you compute none.

```mermaid
flowchart LR
    own["a fighter's own space<br/>x, y of its FighterState"] -- "x Scl" --> common["common space, 320 wide<br/>stage, camera, screen"]
    common -- "x zoom, + camera" --> screen["the screen"]
```

`Scl` is 320 over the localcoord width: 1 for a 320-wide character, 0.5 for 640, 0.3747
for 854, 1.7778 for 180. A position times `Scl` is where it stands in the common space,
the one the stage, the camera (`Camera`, `Screen`) and the edges are in.

| thing drawn | its `x`, `y` are in the space of | place it at | draw its sprite with | read it on |
|---|---|---|---|---|
| fighter | its state's owner (its own character, or its opponent's in a thrown or custom state) | `x * Scl` | `DrawScl` (its animation's character) | `Runtimes[i].Context.Scl()`, `.DrawScl()`; WASM `animations[i].scl`, `.drawScl` |
| shadow, reflection | the fighter's | `x * Scl`, the offsets times `Scl` | `DrawScl` | the fighter's |
| helper | the space it was made in (its spawner's) | `x * Scl` | `DrawScale` (`DrawScl` times its own `size.xscale`, `size.yscale`) | `Helpers[h].Context.Scl()`, `.DrawScale()`; WASM `helpers[i][].scl`, `.drawScale` |
| projectile | its thrower's, when thrown | `x * Scl` | `DrawScale` (`Scl` times `projscale`, and the thrower's `size.xscale`, `size.yscale` with `size.proj.doscale`) | `Projectile.LocalScl()`, `.DrawScale()`; WASM `projectiles[i][].scl`, `.drawScale` |
| explod | its owner's, when made | `x * Scl` | `Scl` | `Explod.LocalScl()`; WASM `explods[i][].scl`, `.drawScl` |
| hit spark (`HitSpark` event) | the attacker's | `x * Scl` of the attacker | the attacker's `DrawScl` times the event's `sparkscale` (`guard.sparkscale` when guarded; 1, 1 without) | the `Events` of the attacker's `Context` |

- A fighter in a custom state (thrown, `TargetState`, `p2stateno`) stands in its
  state owner's space and is drawn at its own character's size: `Scl` is the owner's,
  `DrawScl` its own character's (or its opponent's while it plays the opponent's
  animation). They differ only then.
- A sprite's own pixels are the character's (`kfm.sff` of a 640-wide Kung Fu Man is
  drawn at 640 by 480): the ratio shrinks them into the common space. Draw everything
  in the common space, then apply the camera's zoom and the screen's scale to that.
- A helper made with `size.*` parameters reads them for itself, its boxes and pushes
  included, and the rest from its root; `DrawScale` already has its own `size.xscale`
  and `size.yscale` in it. A projectile's `DrawScale` is on the projectile when it is
  thrown, so a `projscale` written later does not change it.
- A `GameMakeAnim` event carries a `randomoffset` parameter, the x and y the engine drew
  for its `random`: add it to `pos`. The engine draws it, from the match's one
  generator, so the game must draw nothing of its own for that effect.
- `FighterProgram.Scl()` is the same ratio before any match runs (portrait, select
  screen), `LocalcoordWidth` and `LocalcoordHeight` the raw size. `StartX(stageX)` is the
  start position in the fighter's space for a stage that gives it in the common one:
  put `starting[i].x` there, not the stage's number. In WASM, give each program
  `"localcoord": [854, 480]` in `programs[i]`; omitted, it is 320 by 240.

## Example

```go
for i, rt := range result.Fighters {
	ctx := &rt.Context
	scl := ctx.Scl()             // 0.3747 for Ash XIII in its own states
	x := ctx.Position.X * scl    // where it stands in the common space
	y := ctx.Position.Y * scl
	sprite := ctx.DrawScl()      // draw the animation's sprite scaled by this
	draw(i, ctx.Anim, x, y, sprite)
	for _, p := range rt.Projectiles {
		draw(p.Anim, p.Position.X*p.LocalScl(), p.Position.Y*p.LocalScl(), p.DrawScale()) // x and y sizes
	}
}
```

The same in a WASM response: `x = fighters[i].position.x * animations[i].scl`.

## What the engine does not give you

- An explod's `syncparams`: Ikemen GO copies the scale, sprite priority and angle of the
  fighter named by its sync id each tick (char.go:2209-2218). No character of the
  collection writes it (0 of 470), and the engine does not read the sync id.

- The camera: you feed `TickConfig.Camera` and `Screen` in the common space. If you
  derive them from where the fighters stand, use `x * Scl`, not `x`.
- The stage's own localcoord is taken as 320 wide.
