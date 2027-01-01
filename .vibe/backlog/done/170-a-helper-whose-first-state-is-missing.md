---
status: done
---
# A Helper Whose First State Is Missing

## Description
A `Helper` whose `stateno` the character does not have is skipped with a warning (`helper.go`, `spawnHelper`, decision 034). Ikemen GO v1.0.0 creates it and it enters the missing state empty (`helperInit`, char.go:6936-6939; `stateChange1`, 6636-6647): `NumHelper` counts it and it stays (read in the source, not recorded).

## Acceptance Criteria
- [x] A match recorded on Ikemen GO v1.0.0 shows such a helper, and the engine plays the same

## Notes
- `enterMissingState` and `warnIfMissing` already do it for a fighter.
- Recorded on 2027-01-01: the game's `probe-helper-empty`, 360 ticks identical once corrected.
