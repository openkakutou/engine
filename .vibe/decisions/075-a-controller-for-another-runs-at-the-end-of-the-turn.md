---
date: 2026-12-30
status: superseded by 080
---
# A controller for another fighter runs at the end of the turn

**Context:** Kagé, the third character of the project, has shadows (helpers) that act for him: a shadow makes its victim a target of the player (`TargetAdd` with `redirectid`), and writes in the player's maps (`RootMapAdd`, `TeamMapAdd`). In Ikemen GO v1.0.0 every fighter is a pointer: a controller with a `redirectid` changes the one named at once (`getRedirectedChar`, `src/bytecode.go:4858-4874`). Here a fighter in its turn sees the others through copies (`Opponent`), and a change in a copy is lost.

**Decision:** two ways, by what is written.

```mermaid
sequenceDiagram
    participant S as Shadow (in its turn)
    participant E as Engine
    participant K as Kagé (named by redirectid)
    S->>K: RootMapAdd: the map is shared, written at once
    S->>S: TargetAdd redirectid = Kagé: parameters evaluated
    S->>E: RedirectedOp (controller, values, who)
    Note over S,E: the shadow's turn ends
    E->>K: runs the controller on Kagé
    E->>K: refreshes what the others see of him
```

The diagram shows what reaches the other fighter during the turn, and what waits for its end.

- **Maps** are shared by a fighter and all that show it (`Context.Maps`, made with the fighter): a write is seen by everyone at once, as in Ikemen GO.
- **Controllers with a `redirectid`** (`TargetAdd`, the other `Target…`, `BindToTarget`, `HitAdd`, `LifeAdd`, `RedLifeAdd`, `RemapSprite`): the parameters are worth what the runner reads, places are scaled to the space of the one named, and the engine runs the controller on that one once the turn is over (`runRedirectedOps`).
- A fighter that adds a target counts it at once (`NumTarget`); what it then does to its targets in the same turn waits for the end of the turn too.

**Reason:** the matches `kage-shadows`, `kage-flurry` and `kage-decoy` of the `game` repository, recorded on Ikemen GO v1.0.0, are identical tick by tick. No reference match of `samematch` changed.

**What differs from Ikemen GO:** a trigger that reads, later in the same turn, what the controller changed on the other fighter still reads the old value.
- a heal by a `LifeAdd` with a `redirectid` is divided by the defence, or not, by the version of the states of the one named, not of the one that runs the controller (v1.0.0, `src/bytecode.go:10082-10107`): it shows only between a MUGEN character and an Ikemen GO one.

**Rejected alternatives:**
- Giving a fighter in its turn the real contexts of the others: every trigger that reads a copy would have to be checked again, for a difference no match shows.
