---
date: 2027-01-01
status: accepted
---
# The change of state is one sequence, and what is given to a projectile is one queue

**Context:** backlog item 151, small gaps with Ikemen GO v1.0.0. A `ChangeState` with `continue = 1` ran the rest of the old state before the new one. A first correction entered the new state from the middle of the run, in each dialect on its own: a HitDef and the counters of the old state then leaked into the new one.

**Decision:** the sequence of v1.0.0 (char.go:6561-6756, 11927-11996) is written once, in `state_runs.go`, for the `.cns` and the `.zss` states.

```mermaid
stateDiagram-v2
    [*] --> Changed: a controller changes the state (new number, new counters)
    Changed --> Entered: in the run of the current state
    Changed --> Waiting: in a negative state, or in a state run at once (with continue)
    Entered --> Run: the new state runs at once
    Run --> Changed: it changes the state too
    Run --> Rest: continue = 1, the rest of the old state runs, with its own counters
    Run --> [*]
    Rest --> [*]
    Waiting --> Entered: before the current state, or after state +1
```

- Each run reports its own HitDefs, sounds and warnings; what the old state did is handed over before the new one is entered, which then clears what it does not keep.
- A `TagIn` or `TagOut` on oneself does it while it reads its `stateno`, before its next parameter (bytecode.go:5274-5432).
- A change still waiting when the turn ends is entered in the next one, and the time it has waited counts.
- A hit pause delays the entry only (`stateChange2`), not the run.
- The throws and the changes of projectiles of a turn are one queue, `Context.ProjectileOps`, in the order they ran; each entry names the player that owns the projectile. Two lists with a count between them lost the order when a helper changed the projectiles of its player.
- The commands of `data/common.cmd` that have keys (`TagShiftFwd`, `TagShiftBack`) are stepped in every mode, with the character's `[Remap]`, as v1.0.0 appends them to every character (compiler.go:8189-8203). This ends the limit written in decision 055.
- `selfcommand` reads the list of the owner of the state that runs (bytecode.go:3564-3572). This ends the limit written in decision 086.
- `*.cornerpush.velmul` is no longer read: no source file of v1.0.0 names it.

**Rejected alternatives:** all 19 commands of `common.cmd` in the character's list (a tick asks for 6952 bytes instead of 5050, and the 17 others have no keys); fixing the guard times alone when a projectile is changed (the same rule holds for about twenty-five values: item 159).

**Known limits:** v1.0.0 clears the locals of a `.zss` state after a run made at once (bytecode.go:15558-15571), the engine keeps them. The values a projectile's HitDef leaves out are filled as it lands (item 159). In a hit pause, v1.0.0 also skips the block of a `.zss` state at the place where a MUGEN character changed its state (bytecode.go:4576-4583); the engine does it for `.cns` states only. `PalFXVar` reads only `bg.time` (item 160).
