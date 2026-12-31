---
date: 2026-12-31
status: accepted
---
# What the steps share is local to the tick
**Context:** decision 083 kept `tickRun`, what the steps of a tick share, in the package's `tickMemory`. It holds the `TickConfig`, whose pointers and camera function would then be kept by a global value.
**Decision:** this replaces that point of 083. `tickRun` is a local value of `tickSlots`. `tickMemory` keeps only what would send it to the heap: the match state, the frames, the sounds, the arrays behind the lists of slots and actors, and the phase of the hits.
**Reason:** nothing of the caller outlives the tick, and an error or a panic leaves nothing to empty but what was already there. Measured: a step of `RoundRunner` allocates 3 times and one of `TeamRunner` 8, as before the cut and with both designs (`runner_alloc_test.go`), so this is not about speed.
**Rejected alternatives:** the global kept with only the plain values of the configuration (two shapes of one thing).
