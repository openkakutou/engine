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
| fighter | its state's owner (its own character, or its opponent's in a thrown or custom state) | `x * Scl` | `DrawScale` (`DrawScl`, its sprites' character, times its own `size.xscale`, `size.yscale`); the offsets of its frame: `OffsetScale` (its animation's character) | `Runtimes[i].Context.Scl()`, `.DrawScale()`, `.OffsetScale()`; WASM `animations[i].scl`, `.drawScl`, `.drawScale`, `.offsetScale` |
| shadow, reflection | the fighter's | `x * Scl`, the offsets times `Scl` | `DrawScale`; the offsets: `ShadowOffsetScale` for a shadow, `OffsetScale` for a reflection | the fighter's (`.ShadowOffsetScale()`; WASM `shadowOffsetScale`) |
| helper | the space it was made in (its spawner's) | `x * Scl` | `DrawScale` (`DrawScl` times its own `size.xscale`, `size.yscale`); the offsets: `OffsetScale` (body), `ShadowOffsetScale` (shadow) | `Helpers[h].Context.Scl()`, `.DrawScale()`, `.OffsetScale()`, `.ShadowOffsetScale()`; WASM `helpers[i][].scl`, `.drawScale`, `.offsetScale`, `.shadowOffsetScale` |
| projectile | its thrower's, when thrown | `x * Scl` | `DrawScale` (`Scl` times `projscale`, and the thrower's `size.xscale`, `size.yscale` with `size.proj.doscale`) | `Projectile.LocalScl()`, `.DrawScale()`; WASM `projectiles[i][].scl`, `.drawScale` |
| explod | its owner's, when made | `x * Scl` | `Scl` | `Explod.LocalScl()`; WASM `explods[i][].scl`, `.drawScl` |
| hit spark (`HitSpark` event) | the attacker's | `x * Scl` of the attacker, nothing to add (the drawing offset is in it); facing the event's `facing` | the attacker's own character's ratio, 320 / localcoord (`FighterProgram.Scl()`, `Consts.RawLocalScl()`), times the event's `sparkscale` (`guard.sparkscale` when guarded; 1, 1 without): the spark is an explod made with the attacker's own sprites (char.go:11516-11535, 2226-2230), so not `DrawScl`, which follows the sprites of the picture the attacker is drawn with at that tick (in a hit pause the old one). A `fightfx` spark is drawn at 1 | the `Events` of the attacker's `Context` |

- A fighter in a custom state (thrown, `TargetState`, `p2stateno`) stands in its
  state owner's space and is drawn at the size of its sprites' character: `Scl` is the
  owner's, `DrawScl` that of the character whose sprites the picture drawn has (its own, or its opponent's when it
  shows the opponent's sprites; `ChangeAnim2` keeps its own). They are equal in a fighter's
  own states with its own sprites, whatever the state owner's width. A `ChangeAnim` in a hit pause keeps the old picture until the pause
  ends, so `DrawScl`, `DrawScale` and the `start_scale` in `OffsetScale` stay those of the old picture, while the animation part
  of `OffsetScale` and `ShadowOffsetScale` follow the new animation (`animBackup`, char.go:12962-12966).
- The size follows the sprites' owner (`basescale` times `start_scale`, char.go:12888-12898,
  7438-7444), times the fighter's own `size.*`: draw a fighter with `DrawScale`, not `DrawScl`.
  The AIR offsets of a frame follow the animation's owner (`airOffsetFix`,
  char.go:12941-12953): that character's ratio times its `size.xscale`, `size.yscale`, and for
  a helper times its own over its player's (`RootConsts`, kept when it is made). Two values,
  because v1.0.0 draws them two ways: `Draw` (the body, and the reflection, anim.go:2001-2010)
  leaves one `start_scale` in the offset (anim.go:951-952), the fighter's localcoord over its
  sprites' owner's, and `ShadowDraw` cancels it (anim.go:1067-1068). `OffsetScale` is for the
  body and the reflection, `ShadowOffsetScale` for the shadow; they are equal with the
  fighter's own sprites. A size of 0 gives 0 on that axis. A fighter thrown with `ChangeAnim2`
  is so drawn at its own ratio and offset at the thrower's. The boxes follow the animation's
  owner too (`ClsnScale`).
- A sprite's own pixels are the character's (`kfm.sff` of a 640-wide Kung Fu Man is
  drawn at 640 by 480): the ratio shrinks them into the common space. Draw everything
  in the common space, then apply the camera's zoom and the screen's scale to that.
- A helper made with `size.*` parameters reads them for itself, its boxes and pushes
  included, and the rest from its root; `DrawScale` already has its own `size.xscale`
  and `size.yscale` in it. A projectile's `DrawScale` is on the projectile when it is
  thrown, so a `projscale` written later does not change it.
- A `GameMakeAnim` is an explod like the others (`TickResult.Explods`), its `random` already in its place: there is
  no event to draw it from.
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
	sprite := ctx.DrawScale()    // draw the sprite scaled by this; the frame's AIR offsets by ctx.OffsetScale()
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
