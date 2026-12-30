---
date: 2026-12-30
status: accepted
---
# The dizziness and the broken guard are the common states', the engine holds their flags and points

**Context:** Ikemen GO v1.0.0 splits the dizziness in two. Its program holds two flags (dizzy, guard break), two counts of points with their most, and what a hit takes off them. Everything else is in two state files it ships, `data/dizzy.zss` and `data/guardbreak.zss`: when a fighter becomes dizzy, for how long, how pressing keys shortens it, the birds, the recovery of the points.

**Decision:** The engine does the same. `evaluator.Stun` holds the flags and the points of a fighter; `noteStunPoints` and `takeStunPoints` (`stun.go`) take what a hit or a guard costs; the controllers and the triggers read and write them. No rule of those two files is in the engine: a host loads them with the other common states (`actionCommon`, `loader.go`).

```mermaid
flowchart LR
    hit["a hit or a guard lands"] -->|noteStunPoints| pending["points to take"]
    pending -->|"takeStunPoints, end of the next action"| points["dizzy points, guard points"]
    points -->|"dizzyPoints, guardPoints triggers"| files["dizzy.zss, guardbreak.zss (common states)"]
    character["a character's own states"] -->|"DizzySet, GuardBreakSet"| flags["dizzy, guard break flags"]
    files -->|"DizzySet, GuardBreakSet, SelfState"| flags
    flags -->|HasControl| control["no control; the combo goes on while dizzy"]
```

- The points move only when the host asks for it: `TickConfig.DizzyPoints` and `TickConfig.GuardPoints`, off by default as the options of v1.0.0 are. The flags work either way: a character may make an opponent dizzy by itself.
- `Context.Ctrl` stays the raw control. `Context.HasControl` is what `ctrl` reads and what the common keys (jump, walk, guard) ask: none while dizzy, with a broken guard, or standing by. The turn towards the enemy, the guard check and the end of the round read the raw one, as v1.0.0 does.

**Reason:** the engine is the core of a fight; what a dizziness looks like and lasts is content, which a game or a character may replace.

**Rejected alternatives:** the rules of the dizziness in Go: a character that brings its own states for it, as Ikemen GO allows (`Default.Enable.Dizzy = 0`), would fight against them.
