---
status: todo
depends_on: [148]
---
# Small Gaps Left by the Controllers on Another Fighter

## Description
Item 148 made every controller act at once on the fighter its `redirectid` names. Reading Ikemen GO v1.0.0 beside it showed small differences that no character of the collection was seen to meet. Each has to be recorded on v1.0.0 or read in its source before it is corrected.

## Acceptance Criteria
- [ ] `ChangeState` with `continue = 1` on oneself runs the new state before the rest of the old one, as v1.0.0 does (`src/char.go:6746-6755`)
- [ ] `SelfState` with a `readplayerid` that names a third player, in a team match, runs the states of that player
- [ ] An event given to a fighter that a pause holds is not lost (`tickOrFreeze`, `pause.go`)
- [ ] `StopSnd` with `channel = -1` stops the sounds v1.0.0 stops (`stopAllCharSounds`)
- [ ] For each other point of the notes: corrected with its proof, or written down as a known difference

## Notes
- `PosSet` and `PosAdd` given to a bound fighter: the offset of the bind.
- `ModifyShadow` and its `anim` through a `redirectid`: read in the source, no picture taken.
- `AfterImage` events left on a helper.
- `addComboHits` finds the side by the parity of the slot, not by `Context.Side`.
- Bounds of a projectile: v1.0.0 goes through 32-bit numbers (99999999 becomes 100000000), the number is kept as written here.
- The order of a `Projectile` and a `ModifyProjectile` run for the same other fighter in one turn.
- `PalFXVar`: some arguments may be unknown here (not verified, `compilePalFXVar`).
- Citations of `char.go` in the numbering of an older Ikemen GO are left in comments: `char.go:5814-5827` for `powerOwner` (v1.0.0: 5486-5495), `char.go:6943-6944` and `6985` for `stateChange2` and `changeStateEx` (v1.0.0: 6704-6725, 6746).
