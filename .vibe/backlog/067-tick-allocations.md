---
status: todo
---
# Remove the per-tick heap allocations of a match step

## Description
`game` item 063 measured `testing.AllocsPerRun` on one match step through `Tick` (engine v2.24.0, `game/native/internal/core`): 6 heap allocations per tick. This repo's own convention (`.vibe/index.md`, decisions 009-011) is no per-tick allocation on the common path, since the WASM build runs GC synchronously inside the frame. Find the 6 with `go build -gcflags=-m` and an allocation profile on a reference-fixture match, and remove them.

## Acceptance Criteria
- [ ] A test pins `testing.AllocsPerRun` of a reference-fixture match step at 0 (or names each remaining allocation and why it cannot go)
- [ ] No behavior change: end-to-end scenarios unchanged

## Where it stands (decision 062)
The large ones are gone: the Context of a turn, the queues of explods, the commands' progress. Kung Fu Man against himself, played by the computer, still allocates 16 times and 3 KB a tick (`BenchmarkComputerMatch_KungFuMan`): the map of active commands and the keys of the computer first. With helpers alive the largest are the copies of the helpers and of their snapshots, made each tick so that the runtimes handed to `Tick` stay as they were.
