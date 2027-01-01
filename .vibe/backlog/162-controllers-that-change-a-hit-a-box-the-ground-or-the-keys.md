---
status: in_progress
---
# Controllers That Change a Hit, a Box, the Ground or the Keys

## Description
The first group of the controllers of Ikemen GO v1.0.0 the engine does not know (item 135): `ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `RoundTimeAdd`, `RoundTimeSet`, `AssertCommand`, `ShiftInput`. They change the fight itself, so a character that uses one plays another fight here.

## Acceptance Criteria
- [ ] Each does what its `Run` does in v1.0.0 (`src/bytecode.go`), on the fighter its `redirectid` names, and everything that reads what it changed follows
- [ ] `IsSupportedController` answers yes for each, and the triggers that read them (`GroundLevel`, `ClsnVar`, `HitDefVar`…) give the changed value
- [ ] One of our characters uses each in a match recorded on Ikemen GO v1.0.0, the same tick for tick
- [ ] No match that uses none of them changes, and an ordinary tick costs no more

## Notes
- `ModifyHitDef` and `ModifyReversalDef` write onto a HitDef already filled, without filling again; a part left out of a value keeps what it was (decision 089).
- `ShiftInput` writes the keys of the fighter that runs it even with a `redirectid` (bytecode.go:15378-15416 uses `c`, not `crun`): reproduced as it is.
