---
status: done
---
# An Attack Nobody Armed, After a Projectile Touches From a Lying Owner

## Description
In Ikemen GO v1.0.0, a projectile that touches while its owner lies down gives the owner's HitDef the lying stance (char.go:12542-12545), even when the owner has no HitDef. Its attr is then 8, above 0, which passes for a real attack (char.go:10606): read in the source, the owner can hit with the default values of a HitDef if its state is not of the idle move type and its animation has an attack box, and it goes first in the order of the pushes (`getPr`, char.go:14167-14197). The engine leaves such a fighter without an attack.

## Acceptance Criteria
- [x] A match recorded on Ikemen GO v1.0.0 says whether the owner hits, and whether the push order changes
- [x] If the program does it, the product owner says whether it is a bug to correct (decision 058 of the roadmap) or to reproduce, before any code

## Notes
- Found by the review of item 163, in the source only. `markLyingTouch` in `evaluator/hitdef.go` holds the shortcut.
- Recorded on 2027-01-01 (the game's `probe-unarmed`, 480 ticks identical without a change): the owner does not hit, its attack asks for no kind of box (`p2clsncheck` -1, char.go:789), and the push of two fighters is the same. The order with three fighters or more was not recorded. No code to change, no decision to ask.
