---
date: 2026-12-31
status: accepted
---
# A fighter is out of its state unless it says otherwise
**Context:** decision 069 marks a fighter with `Context.OutOfState` while what reads it is not the state it is in, and the mark was forgotten after its turn: what another fighter did to it then read the version of the owner of its states, where v1.0.0 reads its own (`stWgi`, char.go:3679-3685; `minus` is 1 after `actionRun`, 2 after `actionFinish`, 3 after `update`, char.go:12191, 12254, 12472).
**Decision:** this replaces the field of decision 069, not its rule. `Context.InState` is true only while the fighter runs its current state and what follows it in its turn; `tickFighter` clears it when it returns. What v1.0.0 reads during the turn and the engine works out after it (the corner push, the guard times) asks for the owner by name, `StatesOwnerIsIkemen`. It also replaces the line of decision 054 on the cheated command: `noaicheat` is read with the trigger, and a fighter whose keys do nothing keeps the command it had.
**Reason:** the case that must be said is the short one, so forgetting it gives what v1.0.0 has everywhere else.
**Rejected alternatives:** setting `OutOfState` after the turn as well (a new fighter or helper would start on the wrong side); choosing the version at each reader (a list to keep by hand).

```mermaid
stateDiagram-v2
    [*] --> Out
    Out: out of its state - reads its own version
    In: in its state - reads the version of the states' owner
    Out --> In: its turn reaches its current state
    In --> Out: state +1 runs
    Out --> In: state +1 is over
    In --> Out: its turn is over
```

The diagram shows when a fighter reads the version of the character whose states it runs, and when its own.
