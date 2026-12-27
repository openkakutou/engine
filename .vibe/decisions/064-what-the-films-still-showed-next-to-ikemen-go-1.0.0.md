---
date: 2026-12-27
status: accepted
---
# What the films still showed next to Ikemen GO v1.0.0
**Context:** eight fights filmed tick by tick on Ikemen GO v1.0.0 and on the game. The states of the fighters were the same; the effects, the shake of the screen and two messages were not.

**Decision:** each follows v1.0.0. Lines are those of v1.0.0.

| What | Ikemen GO | The engine before |
|---|---|---|
| `ignorehitpause = 0` of an Explod | its update does nothing while its owner did not act for its own hit pause: `acttmp` is worked out in the action, before the hits (`char.go:1925-1931, 12189`) | the parameter was not read |
| Bind of an Explod | the update of the tick it is made in binds it and counts one tick (`char.go:1987-1992, 2099-2107`); a `ModifyExplod` comes before the update of its tick | the first tick was not counted |
| `envshake.*` of a HitDef | set as the hit lands, neither for a guarded one nor for one a HitOverride catches (`char.go:11637-11690`) | only `fall.envshake.*` was read |
| Counter hit | the move type of the fighter hit once it has acted; H when the hit sends it into a custom state (`char.go:10979, 11444-11446`); a projectile's hit counts | the move type it began the tick with (decision 059, a review's reading that no recording showed) |
| `WinClutch`, `WinSpecial`, `WinHyper` | the winners' life and the attack that last hit their targets (`system.go:3510-3630`) | always false |

```mermaid
sequenceDiagram
  participant A as Fighters act
  participant S as Screen shake
  participant H as Hits
  participant E as Explods
  A->>A: controllers (EnvShake, Explod), hit pause read
  A->>S: EnvShake: worked out this tick
  S->>H: the shake of this tick is fixed
  H->>S: envshake of a HitDef: from the next tick on
  H->>E: update: bind, hold, step
```

The diagram shows the order inside one tick of Ikemen GO, which decides when each of these is seen.

**Reason:** the shake of a hit is an event of its own, `HitEnvShake`, because it starts one tick later than a controller's: with the same name a host could not tell. The clutch threshold belongs to the lifebar, which the engine does not read: the host gives it.

**Rejected alternatives:** holding the explods by a pause of the match: the hit pause is one fighter's. Giving the shake at the next tick's beginning: the events of a tick are emptied as the fighter acts, and an `EnvShake` of that tick must win.

**Consequences:** the kind of the win is decided once, with the round; Ikemen GO asks for perfect and clutch again until `over.hittime` has passed. `dir` and `mul` of a `fall.envshake` are still not kept.

Seen on the way, not the engine's: Ikemen GO draws one random number as a stage's music starts, each round (`music.go:415-417`). A host whose stage names a music draws it before the first tick of the round, or every later `Random` of the match is another number.
