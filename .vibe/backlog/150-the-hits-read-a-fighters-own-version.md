---
status: in_progress
depends_on: [147]
---
# The Hits Read a Fighter's Own Version

## Description
A fighter that runs the states of its opponent reads the version of that opponent's character only while it runs those states: elsewhere v1.0.0 uses its own (`stWgi`, char.go:3679-3685, the owner of the states at `minus == 0` only). Here `Context.OutOfState` is left false after a turn (tick.go, end of `tickFighter`), so what runs later in the tick reads the owner's version: the push in the corner (`cornerpush.go`, v1.0.0 char.go:9746) and the guard times (`setGuardTimes`, tick.go) at least. It shows only between characters of different MUGEN versions, with a fighter in a custom state.

## Acceptance Criteria
- [ ] Every read of a version outside a turn is listed with the value v1.0.0 has there
- [ ] The corner push and the guard times of a fighter in its opponent's states follow its own version, each with a `Tick` test that fails before
- [ ] No match changes, or the change is proven closer to v1.0.0

## Notes
Read in the source on 2026-12-31 while correcting the same defect in `prepare` (item 146), not seen in a match.
