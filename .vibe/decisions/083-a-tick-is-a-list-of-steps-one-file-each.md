---
date: 2026-12-31
status: accepted
---
# A tick is a list of steps, one file each
**Context:** item 145. `tick.go` had 4,806 lines and `tickSlots` 424: each rule added since the first tick joined the same function, and what a rule must come before or after could only be read by reading everything.
**Decision:** `tickSlots` becomes the list of the steps of a tick, in the order v1.0.0 runs them (`system.go:2660-2921`). What the steps share (the match state, the programs, the fighters, the inputs, the ones on the field, the run order, the pause) is one unexported type, kept in `tickMemory` and emptied after each tick like the rest of it; a step is a method of it. Each step has its file, with the functions only it uses; a function several steps use goes with the subject it is about.
**Reason:** the order is the rule that broke most often, and it must be read in one place.
**Rejected alternatives:** a package per step (the steps share the private state of `FighterRuntime`, which would become public); a list of functions run by a loop (one more thing to follow, for steps that never change at run time); steps as functions that take what they need (eight to ten parameters each).

```mermaid
flowchart TD
    A[1 start: who is on the field,<br/>what everyone reads this tick] --> B[2 commands: the keys of everyone]
    B --> C[3 before anyone acts:<br/>targets, flags, run order]
    C --> D[4 turns: players and helpers,<br/>one after the other]
    D --> E[5 after the turns: helpers gone,<br/>explods, texts, push, camera of the slow motion]
    E --> F[6 hits: projectiles, blows, hit pauses]
    F --> G[7 end: binds, camera, animations,<br/>pauses, clock, result]
```

The diagram shows the seven steps in the order they run; each box is a file.
