---
date: 2026-12-31
status: accepted
---
# A controller acts on another fighter at once

**Context:** Since decision 079 the fighters read each other where they stand, but what a fighter did to another still waited for the end of its turn: the controllers with a `redirectid` (decision 075), the flags of `AssertSpecial`, the targets added in the turn, the combo of a `HitAdd`, the power of a helper. Each had its own list of things to do later. In Ikemen GO v1.0.0 they are done at once (`getRedirectedChar`, `src/bytecode.go:4858-4874`), so a trigger read right after saw the change there and not here. A match recorded on v1.0.0 (`probe-act`, `game` repository) showed fifteen such cases, all wrong here.

**Decision:** the function of a controller receives two fighters: the one that runs it, on which its parameters are read, and the one it acts on. They are v1.0.0's `c` and `crun`.

```mermaid
flowchart LR
    C[controller of a state] --> D{redirectid?}
    D -->|none| S[acts on the fighter that runs it]
    D -->|names a fighter| O[acts on that fighter, at once]
    D -->|names nobody| N[a warning, nothing done]
    O --> T[the next trigger of the turn reads the change]
```

The diagram shows that the fighter named is found in one place, before the controller runs, and that nothing waits.

- `statemachine/redirect.go` resolves `redirectid` once, before the controller runs.
- The seed, the score and the flags of the match are those of the fighter that runs the controller, whoever it acts on.
- A target is looked up when a controller acts on it, among the fighters of the match and the helpers made in the turn.
- A helper has no power and no combo of its own: they are its player's (`Context.Player`).
- The controllers that have not taken this form yet go through `statemachine/legacy.go`, which reports a `redirectid` that names another fighter instead of acting on the wrong one; a few of them (the maps, `TagIn`, `ModifyProjectile`…) still read it by themselves. Backlog item 148 moves them and deletes that file.

What v1.0.0 delays too stays so: the entry of a state given to another, the placing of a bound target, the damage and power of a hit, the pauses, the KO, the removal of destroyed helpers.

**Reason:** the fifteen cases of `probe-act` are the same as v1.0.0, tick by tick, and the lists of what to do later, which each needed its own care, are gone.

**Rejected alternatives:** keeping the lists and running them sooner (they would have to run after every controller, on fighters the runner still held copies of); one function that reads its parameters and acts on the same fighter, with the values written back as text for the other (what decision 075 did: a value lost its precision or its meaning on the way).

It replaces decision 075.
