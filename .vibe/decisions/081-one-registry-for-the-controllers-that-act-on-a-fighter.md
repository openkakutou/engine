---
date: 2026-12-31
status: accepted
---
# One registry for the controllers that act on a fighter

**Context:** Decision 080 gave the controllers their form, one that runs and one acted on, and left the types not moved yet to a file made to disappear, `statemachine/legacy.go`. Backlog item 148 moved them all. Older decisions still describe the registry of before: 016 and 041 (`RegisterController`, `ControllerHandler`), 043 (`ResolvedHandler`, `registerResolved`).

**Decision:** a controller type is known to the engine in one place, the registry of `statemachine/redirect.go`, and enters it in one of three ways.

```mermaid
flowchart TD
    T[controller type] --> Q{does v1.0.0 read its redirectid?}
    Q -->|no: nine types, the match or the stage| M[registerForMatch]
    Q -->|yes| P{parameters read through the table?}
    P -->|yes| R[registerResolvedActing: ResolvedActFunc]
    P -->|no| A[registerActing: ActFunc]
    Q -->|yes, and it ends the run of the state| C[ChangeState, SelfState: outside the registry]
```

The diagram shows how the place of a new controller type is chosen.

- The nine types that read no `redirectid` in v1.0.0 run whatever is written on them: `AllPalFX`, `BGPalFX`, `EnvShake`, `EnvColor`, `Zoom`, `ModifyStageVar`, `ModifyStageBG`, `ModifyBGCtrl`, `Null`.
- `ChangeState` and `SelfState` stay direct: they need to know which states exist, and they end the run of the state.
- `statemachine/redirect_test.go` walks the registry: a type without a test of whom it acts on fails.
- A function never keeps the `Context` it was given: a helper moves in memory when another is made. What must be found again later is kept as a `TargetRef`.
- The registry is not open to other modules any more: none registered a controller.

**Reason:** a type written as acting on a fighter cannot forget the `redirectid`, since it never reads it. In the match `probe-named` recorded on v1.0.0 (`game` repository), 75 cases of 82 were wrong before item 148, none after.

**Rejected alternatives:** a list of the types that take a `redirectid`, checked before the function runs (a type missing from the list acts on the wrong fighter without a word, which is how the 75 cases came to be).

It replaces the last point of decision 080 (`legacy.go` is gone), the names and the shape of the functions in decisions 016 (points 2 and 3), 041 (point 2) and 043 (points 2 and 3). The rest of these decisions stands.
