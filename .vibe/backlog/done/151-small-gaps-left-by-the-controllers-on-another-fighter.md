---
status: done
depends_on: [148]
---
# Small Gaps Left by the Controllers on Another Fighter

## Description
Item 148 made every controller act at once on the fighter its `redirectid` names. Reading Ikemen GO v1.0.0 beside it showed small differences that no character of the collection was seen to meet. Each has to be recorded on v1.0.0 or read in its source before it is corrected.

## Acceptance Criteria
- [x] `ChangeState` with `continue = 1` on oneself runs the new state before the rest of the old one, as v1.0.0 does (`src/char.go:6746-6755`)
- [x] `SelfState` with a `readplayerid` that names a third player, in a team match, runs the states of that player
- [x] An event given to a fighter that a pause holds is not lost (`tickOrFreeze`, `pause.go`)
- [x] `StopSnd` with `channel = -1` stops the sounds v1.0.0 stops (`stopAllCharSounds`)
- [x] For each other point of the notes: corrected with its proof, or written down as a known difference

## Notes
Corrected: the order of a change of state, `SelfState` of a third player, events given to a helper, `StopSnd` of every channel, `selfcommand`, the commands of `data/common.cmd` and their `[Remap]`, `PosSet` and `PosAdd` on a bound fighter, the order of `Projectile` and `ModifyProjectile`, the names of the commands of a third player, `*.cornerpush.velmul` removed, the old numbers of `char.go` lines (decision 088).

No difference found:
- The quirk of a MUGEN command gave the same result in its two places; the rule is now written once.
- The tick a WinMUGEN character's commands last longer follows its own version in v1.0.0 too: `commandUpdate` runs before any state (`minus` 3), where `stWgi` is the character itself.
- The bounds of a projectile as 32-bit numbers: only one above 16,777,216 is rounded; no fight was found where it shows.

Left:
- The HitDef of a projectile changed in flight: item 159. `PalFXVar`: item 160.
- `ModifyShadow` and its `anim` through a `redirectid`: read in the source, no picture taken.
- `AfterImage` on a helper is not reported to the game (game item 196).
