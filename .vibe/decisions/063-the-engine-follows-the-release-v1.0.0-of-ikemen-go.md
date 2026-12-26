---
date: 2026-12-26
status: accepted
---
# The engine follows Ikemen GO's release v1.0.0 on the rules of a fight
**Context:** the engine was written from the source of a development version of Ikemen GO (commit `54d4148a`, November 2026) and compared with recordings of a nightly. The reference is now the last stable release, v1.0.0 (`81c6da71`): it is what players have. 113 matches were recorded on the published v1.0.0 (`differential/record/record.sh`, whose default it is) and compared with the engine; every difference came from six rules and two faults of the engine, and one more fault was found on the way.

**Decision:** each rule of v1.0.0 replaces the one of `54d4148a`. There is no switch between the two.

| Rule | v1.0.0 | What it replaces |
|---|---|---|
| A fighter that leaves a hit state | acts from the next tick on: state -1 runs once a tick (`data/system.zss:23-41`) | states -1 and -2 ran again in the tick of the exit |
| A hit with `p1stateno` or `p2stateno` on a `HitOverride` that catches it | misses, unless `missonoverride = 0` (`char.go:10930-10935`) | landed, `missonoverride` 0 by default |
| Persistent counters carried into another state in a hit pause | corrected for the controllers of that state (`char.go:6632-6702`) | kept as they were |
| The push box, the body distances and the edge widths | settled at the end of an action, before the movement, and read as they are until the next one ends (`char.go:7786-7820, 11997-12015`): `evaluator.Body` | read from the state type and the `Width` controllers of the moment |
| Corner push | the whole distance once the fighter hit is at the edge (`char.go:9764-9780`) | the part of it that did not fit |
| Push of two fighters | each pair twice, once from each side (`char.go:13846-14146, 14193-14200`) | each pair once, the free fighter taking the whole overlap when the other is held by the edge |

```mermaid
flowchart LR
  subgraph action["each fighter's action"]
    states["states run<br>Width, Height write the body"] --> settle["the body is settled"] --> move["movement, landing"]
  end
  move --> push["push, twice a pair<br>reads the body"] --> hits["hits"]
  settle -. "read by the others, and by the fighter in its next action" .-> next["P2BodyDist, edge body distances"]
```

The diagram shows, inside one tick, when the body is settled and who reads it.

The faults, where the two versions of Ikemen GO agree and the engine did not: the attacker a ReversalDef catches kept the get-hit variables of an older hit (`char.go:13571-13616`); a push ignored the edge widths (`char.go:10035-10041`); in the slow motion of a KO the push and the hits read positions not yet held on the screen (`system.go:2888-2921`).

The review of these found more places that were not as v1.0.0, corrected with a test each:
- The stage's limits are a clamp of their own (`char.go:10043-10045`): they hold a fighter without `ScreenBound`, unless its `stagebound` is 0. In `54d4148a` one flag governs both (`char.go:10326-10343` there). `Context.StageBound`; the clamp is made at the end of an action, after each push and at the end of each frame, no longer in `physics`.
- The players are held by the screen again before anyone acts, not each at its turn (`char.go:11787-11793`): the corner push reads it of the fighter hit.
- A hit that sends into a state gives its lengths in the space of that state (`char.go:10969-10976`).
- A fighter a hit of the tick already sent into a state meets the later ones without its HitOverrides (`char.go:10903`).
- A body turned inside out by `Width` or `Height` has its sides swapped for everyone who reads it (`char.go:10185-10198`).
- Any `missonoverride` but 0 makes the hit miss (`bytecode.go:7669-7670`).

**Consequences**
- With the rules the engine plays the 113 matches as v1.0.0 to the last frame, the 15 committed ones among them.
- A recorded replay of the game plays differently: its format number has to go up.
- `Context.Body` and `Context.CountersCarried` are kept from tick to tick, so a rollback saves them with the rest of the Context.
- What was read in the two sources and never seen in a match still follows `54d4148a`: item 127.
- A later release may bring some of the rules of `54d4148a` back, since that commit is newer than v1.0.0. That is an expectation, not something checked: the same 113 matches recorded on it will tell.
