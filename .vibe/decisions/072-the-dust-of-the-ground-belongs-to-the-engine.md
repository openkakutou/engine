---
date: 2026-12-28
status: accepted
---
# The dust of the ground belongs to the engine

**Context:** in the film of a match of Kakou, Ikemen GO v1.0.0 showed small clouds under a fighter pushed back, and the game none. `MakeDust` was an event nobody drew, and the clouds of a slide or a landing come from the `Statedef +1` of Ikemen GO's common states (`data/system.zss:32-41`), which only a Turns fighter loads here.

**Decision:** a `MakeDust` makes an explod of the common animation 120, and the engine runs the rule of that `Statedef +1` itself for every fighter and helper, after its other states.

```mermaid
flowchart LR
  states["states of the tick"] --> plus["Statedef +1 of the character"] --> ground["GroundDust: slides or lands?"]
  mk["MakeDust controller"] --> dust["makeDust: spacing passed?"]
  ground --> dust --> explod["explod F120, without an id"] --> host["drawn by the game"]
```

**Reason:** the clouds are explods there, held by the pauses and taking a place among the explods a player may have. They have no id, so neither `NumExplod` nor `RemoveExplod` reaches them (`Explod.matchId`, char.go:1849-1851). One rule in the engine serves both builds of the game. Loading `system.zss` for everyone would run its other rules (life recovery, the z axis) every tick for nothing.

**Rejected alternatives:** the game drawing the event (the spacing and the pauses would be written a second time in the game); loading `system.zss` for every fighter.

**Known:** the `pos2` of a `MakeDust` shows nothing in v1.0.0, as the first cloud has just set the count of `spacing` back to 0. The engine does the same.
