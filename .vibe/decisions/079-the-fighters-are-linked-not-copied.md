---
date: 2026-12-31
status: accepted
---
# The fighters are linked, not copied
**Context:** Until item 146 each fighter held copies of the others (`evaluator.Opponent`), as decisions 009 and 016 asked: a pointer to a `Context` would have been moved to the heap at every tick. Some forty places made or refreshed those copies, and a field or a moment one of them forgot was a defect (decisions 077 and 078). The runtimes of a tick have since got a memory of their own, kept from one tick to the next (`tickWork`), so the reason for the copies is gone.
**Decision:** `Context.P2`, `Parent`, `Root`, `Helpers` and `Players` are links to the real `Context`s, and `Opponent` no longer exists.

- The links are set in `link.go`, when a tick begins and again each time a list of helpers changes, since that moves the `Context`s. While a turn makes helpers, `helperBatch` links them.
- What a tick hands back holds no link: they would point into the memory of the next tick. A host that reads one fighter through another between two ticks calls `TickResult.Link` or `TeamMatch.Link`. What it needs of the owner of a custom state is kept on the fighter (`StateOwnerCharacter`).
- Nothing is written on a fighter because it is read: who reads, in which scale, and the P2 of the one read are kept beside the reading (`evaluator/reading.go`).
- No fighter means a nil link, checked where the case is decided. There is no empty fighter standing in for it.
- What must be read as it was at an earlier moment is kept as a value: `TickStart` on the fighter it belongs to, for the start of the tick, and `P2Place` in what a `Helper` or `Projectile` controller asks for, since a bind may move P2 before the end of the turn.

**Reason:** v1.0.0 holds pointers (`*Char`): a field added to `Context` is now read on any fighter with no other line, and a write is seen by all at once. The 19 reference matches of `samematch` and the recorded matches of the `game` repository play the same. Of the 628 control fights, one changed over the whole of item 146, that of Kyo XIII, before the links came: a player now sees at once the command the computer gives to its helper, as v1.0.0 does (`commandUpdate`, char.go:13296-13315). The links themselves changed none. The figures of a tick are in `docs/tick-cost.md`.
**Rejected alternatives:** Keeping the links in the match handed back: a host that keeps a match to play it again would read the fighters of a later tick. Indices looked up at each reading, instead of pointers: every trigger would go through the lookup, and a helper has no fixed place in its list. One shared empty `Context` for "no opponent": a write on it would be seen by everyone.

```mermaid
flowchart LR
  subgraph tick [During a tick]
    P1[Context of P1] <-->|P2| P2[Context of P2]
    P1 -->|Helpers| H[Context of a helper of P1]
    H -->|Root, Parent| P1
    H -->|P2| P2
  end
  tick -->|links cut| R[match handed back]
  R -->|links set| tick
```

The diagram shows who points to whom during a tick, and that the match kept between two ticks holds no link.

This replaces what earlier decisions say of the copies (`Opponent`, snapshots), and only that:

- 009 and 016: no pointer from one `Context` to another. The care for what a tick makes on the heap stands.
- 034 and 037: fighters see each other through snapshots. The rest stands.
- 062: a trigger read straight from the copy. It is now read straight from the fighter.
- 075: a fighter in its turn is not given the real `Context`s of the others. That a controller with a `redirectid` runs at the end of the turn stands, until item 147.
