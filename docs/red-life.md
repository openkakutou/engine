# Red life: what a host reads

Ikemen GO keeps a red life for each fighter (`char.go:3698`): the part of the life a hit took that the
fighter can still win back. The engine keeps it as `Context.RedLife` (item 094, 2026-12-24).

| What | Where |
|---|---|
| The red life of a fighter | `Context.RedLife`, between its life (`Health`) and its life max; 0 when it has no life. It is what the `redlife` trigger reads. A host that draws a red bar draws from the life to `RedLife` (Ikemen GO's `redVal = redLife - life`, `fightscreen.go:557, 711`) |
| The bar being off | `TickConfig.NoRedLife` (zero value: on, as the nightly's `RedLife = 1`). The fighter's red life is then its life (`char.go:9005-9007`) and a hit takes none |
| Where it starts | the life of the fighter when its runtime is made (`char.go:4421-4424`) |
| What a hit takes | `redlife = hit, guard` of the HitDef; by default `default.lifetoredlifemul` (0.75) of the written `damage` (the hit and guard values), `super.lifetoredlifemul` for a hyper; scaled by the attack and defence like the damage, 1 at least, no more than the life left. Taken with the damage in the fighter's action, when it is in a hit state (`char.go:11978-11998, 12618-12623`). `AssertSpecial noredlifedamage` takes none |
| What the controllers do | `RedLifeAdd` (divided by the defence unless `absolute`) and `RedLifeSet` (`char.go:9082-9110`); `TargetLifeAdd` takes `default.lifetoredlifemul` of the life it took unless `redlife = 0`; `TargetRedLifeAdd` moves only the red life. `LifeAdd` and `LifeSet` leave it alone, except that a KO clears it (`char.go:8997`) |
| What brings it back | nothing in the engine: Tag's `tag.zss` (343-349) gives the waiting leader `lifeAdd 5` every 30 ticks while `life < redLife` |

A red life never goes below the life: it is clamped at each change made through these rules, but a
`LifeAdd` that heals past it leaves it under the life, as in Ikemen GO.

The game's lifebar must read `Context.RedLife` for each fighter shown, and draw the part between its life and it
(`../lifebar`'s red life), with `Context.LifeMax` as the bar's full length.
