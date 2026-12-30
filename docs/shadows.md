# What a host needs to draw every shadow and reflection

Ikemen GO draws a shadow and a reflection for each fighter, helper, explod and projectile
(`char.go:13630-13745`, `2496-2535`, `3352-3385`). The engine does not draw; it gives
the host these values, each with Ikemen GO's default (item 119, 2026-12-24).

| What | Where | Default |
|---|---|---|
| ModifyShadow, ModifyReflection | `Context.Shadow`, `Context.Reflection` (`evaluator.ShadowModifiers`) | the zero value: the stage's color, intensity, scale and projection; no offset; the fighter's own animation; its transform kept (`DropTransform` false). They go back to the zero value at each tick, a hit pause included (char.go:12437-12470), so read them after the tick that drew the fighter |
| Shadow alpha of a fighter | `Context.ShadowAlpha()` | 255 less the destination alpha of the frame's blend (`evaluator.FrameDstAlpha`), or of its Trans controller when `Trans` is set |
| Shake of a fighter being hit | `Context.HitShakeOffset()` | 0; else 1 unit against its facing on every other tick of its state, drawn on the sprite, its shadow and its reflection |
| A helper's own `size.shadowoffset` | `Context.Consts.Lookup("size.shadowoffset")` | the Helper controller's `size.shadowoffset`, else the player's |
| An Explod's `shadow` and `reflection` | `Explod.Shadow`, `Explod.Reflection`, `HasShadow()`, `HasReflection()`, `ShadowAlpha()` | shadow 0 0 0 (none), reflection -1 (follows the shadow); a ModifyExplod sets them |
| A Projectile's `projshadow` and `projreflection` | `Projectile.Shadow`, `Projectile.Reflection`, `HasShadow()`, `HasReflection()` | projshadow 0 0 0 (none), projreflection -1 |

A shadow color is the integer `r<<16 | g&0xff<<8 | b&0xff` of the three values: 0 is no
shadow, a negative one (the `-1` of `projshadow = -1`, written by 370 lines of the
collection) is the stage's own color. `ShadowModifiers.Offset` and `Window` are in the fighter's
own units, to be scaled by its localcoord like the rest.

An Explod with no Trans has its shadow alpha from its frame's blend, which the host reads in
the animation it holds: `255 - evaluator.FrameDstAlpha(frame.Blend)`, or, while an `Interpolate Blend` moves it, 255 less the
destination alpha `air.Interpolate` gives (character). `Explod.ShadowAlpha()` says so
(`fromFrame`). A projectile's shadow has no alpha of its own.

Not read: the shader parameters of ModifyShadow and ModifyReflection, `redirectid`, and
the interpolation parameters of an Explod.
