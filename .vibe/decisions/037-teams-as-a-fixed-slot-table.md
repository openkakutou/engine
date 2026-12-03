---
date: 2026-12-03
status: accepted
---
# Teams run as a fixed slot table indexed like Ikemen GO's player numbers

**Context:** Item 089 adds team play (Single, Simul, Turns, Tag) with several fighters per side. `Tick` is built around exactly two fighters, and decision 034 kept that shape for helpers. Ikemen GO keeps one flat list `sys.chars[playerNo-1]` where side is `index&1` and member slot is `index>>1` (`src/system.go:268, 6233`), up to `MaxSimul = 4` per side (`src/system.go:31-33`). Ratio is not a team mode at the reference commit (`src/system.go:208-216`), so it is left out.

**Decision:**
- A team match is a fixed table of `match.MaxPlayers = 8` slots. Slot `i` is player number `i+1`, its side is `i&1`, its member index is `i>>1`.
- `TickTeams` runs that table. Today's per-pair helpers take slot indices. `Tick` stays the one-on-one entry: it fills slots 0 and 1, runs the same loop, and copies back, so its API, its results and the WASM contract do not change.
- Triggers reach the other players through `Opponent` snapshots indexed by slot, as helpers already do (decision 034). P2 is the nearest valid enemy (`src/char.go:15015-15080`).
- Turns replaces a side's slot in place with the next member (`src/system.go:6444-6454`), in a team round runner.
- Ikemen GO's own common state files `data/system.zss` (Turns survivor recovery) and `data/tag.zss` (default tag switching) are loaded as common states, as Ikemen GO's `[Common] States` does (`src/resources/defaultConfig.ini:18`), rather than ported to Go.

**Reason:** Fixed arrays keep the hot path free of allocations, and the redirection formulas of Ikemen GO port literally. Wrapping `Tick` around the same loop keeps one-on-one byte-identical, which the differential baselines check. Loading Ikemen GO's own `.zss` files keeps team behaviour that Ikemen GO writes in script, not in Go, identical without a second copy of it.

**Rejected alternatives:**
- *A slice roster returned fresh each tick*: allocates every tick, or needs caller-owned buffers.
- *A mediator running today's `Tick` once per pair*: fighters would step several times per tick and a hit could not reach three fighters, so a Simul run cannot match Ikemen GO.
- *Porting tag.zss and system.zss to Go*: a second copy of Ikemen GO's script that would drift from it.
