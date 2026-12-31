---
date: 2026-12-31
status: accepted
---
# The copies of the fighters can go, two things first
**Context:** Item 144 read every trigger that looks at another fighter twice, through the copies and with the values of the fighters where they stand, before deciding whether item 146 replaces the copies. 3,685,480 readings on the 19 reference matches, about 273,000 on the recorded matches of the `game` repository (its own tests, built with the tag), 7,818,290 on 1,800 ticks of the computer against itself with Ash and with Felicia. The plan agreed with the Product Owner says to stop and explain when a difference is not an old defect, or when the direct reading is slower. Both happened, and the Product Owner decided on 2026-12-31: reliability first, speed improves afterwards as long as the tests are there.
**Decision:** Go on with item 146. Before the triggers read the real fighters, two things are done for real on them: what v1.0.0 does to everyone before anyone acts, and the writes a fighter makes in its turn to another's variables and to its root's projectiles, which move from item 147 to item 146.
**Reason:** No difference is an old defect of the copies. Every one has one of two causes, and in both the copy is right and the real fighter late, so the order of the work matters.

| Read on another fighter | Cause | Differences: reference, game, computer |
|---|---|---|
| `StateNo`, `P2StateNo`, `PrevStateNo`, `Time`, `IsAsserted` | the copy shows ahead of its turn the basic action of a fighter yet to act (`showBeforeTurn`), as `actionPrepare` does in v1.0.0 (char.go:11717-11780, 13376-13393); with the same correction on the real side they all vanish | 3,369 / 135 / 1,101 |
| `Var`, `FVar`, `NumProjID` | the write is made at once in the copies and only at the end of the turn on the fighter (`WriteVarOf`, `ThrowProjectile`); v1.0.0 writes at once (bc.go:2402-2405, char.go:7556-7568) | 81 / 18 / 2,088 |

The speed is not the reason to go on. A reading on the real `Context` takes 32 to 45 ns against 137 to 182 through the copy for a trigger on the general path, but 40 to 52 against 21 to 28 for one that reads its field straight in the copy (`docs/tick-cost.md`). Making a copy takes about 264 ns and a tick makes 6 to 37 of them, which would go. The whole tick can only be measured once they are gone: item 146 must not make it dearer. The reason is upkeep: a field or a moment that one of some forty places forgets is a defect, and those files are the most corrected of the engine (decision 077).
**Rejected alternatives:** Reading directly first and writing at once later, as item 146 said: 2,187 readings would have been wrong meanwhile. Keeping the copies: no match is wrong today because of them, but every new trigger or moment must go on being carried by hand.

```mermaid
flowchart LR
  A[everyone prepared<br/>before anyone acts] --> C[triggers read<br/>the fighters]
  B[variables and projectiles<br/>written at once] --> C
  C --> D[copies removed] --> E[the other actions<br/>at once: item 147]
```

The diagram shows the order: both corrections come before the change of reading.

**Limits:** a trigger that no match played reads on another fighter was not compared, nor what controllers and the tick read themselves (listed in `docs/tick-cost.md`). The second reading used a fresh copy of each fighter: it proves the values, not yet the reading of the real `Context` with the reader's marks, which item 146 builds.
