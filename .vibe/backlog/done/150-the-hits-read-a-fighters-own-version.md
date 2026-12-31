---
status: done
depends_on: [147]
---
# The Hits Read a Fighter's Own Version

## Description
A fighter that runs the states of its opponent reads the version of that opponent's character only while it runs those states: elsewhere v1.0.0 uses its own (`stWgi`, char.go:3679-3685, the owner of the states at `minus == 0` only). Here `Context.OutOfState` is left false after a turn (tick.go, end of `tickFighter`), so what runs later in the tick reads the owner's version: the push in the corner (`cornerpush.go`, v1.0.0 char.go:9746) and the guard times (`setGuardTimes`, tick.go) at least. It shows only between characters of different MUGEN versions, with a fighter in a custom state.

## Acceptance Criteria
- [x] Every read of a version outside a turn is listed with the value v1.0.0 has there
- [x] Each read that differs follows v1.0.0, with a `Tick` test that fails before; the corner push and the guard times keep the owner's version, pinned by a test
- [x] No match changes, or the change is proven closer to v1.0.0

## Notes
Read in the source on 2026-12-31 while correcting the same defect in `prepare` (item 146), not seen in a match.
- 2026-12-31, read again in v1.0.0: the two examples above are wrong. The corner push is called from `posUpdate` (char.go:12029) and the guard times are set by the `HitDef` controller (bytecode.go:7997, char.go:880), both in the turn: they follow the owner of the states, as the engine did. What was wrong is what another fighter does to one in a custom state: the life left by a `LifeAdd` without `kill` (char.go:8724) and the counters kept by a state it is given (char.go:6654) follow its own version.
- Done on 2026-12-31 (decision 082). The reads outside a turn, with v1.0.0's value:
  - the fighter's own version: the life a `LifeAdd` leaves (`addLife`) and the counters of a state another gives (`ChangeCounters`), both corrected; the commands and the automatic turn, the triggers read through a redirection, and the hit checks, already right;
  - the owner of the states: the corner push and the guard times, already right, now asked by name (`StatesOwnerIsIkemen`); the `HitDef` read as it lands is item 153.
- The 628 fights are the same, and so is every recorded match.
