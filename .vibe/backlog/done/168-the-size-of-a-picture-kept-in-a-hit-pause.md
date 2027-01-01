---
status: done
---
# The Size of a Picture Kept in a Hit Pause

## Description
A fighter whose `ChangeAnim` runs in a hit pause keeps its old picture until the pause ends (`animBackup`, Ikemen GO v1.0.0, char.go:12494, 12962-12966), at the size that picture had (`start_scale`, char.go:7438-7444). Since 2.153.0 the engine gives the size of the sprites just borrowed: a fighter 1280 wide that borrows from one 640 wide in a hit pause is drawn twice too large until the pause ends (`DrawScale` 0.5 for sprites of ratio 0.25). The place of the frame does follow the new animation (char.go:12941-12953).

## Acceptance Criteria
- [x] `DrawScl`, `DrawScale` and the sprite part of `OffsetScale` follow the owner of the sprites drawn (`Context.Drawn.Source`); the animation part stays that of the animation played
- [x] The pictures of `probe-borrow-stop` are those of v1.0.0 in its four hit pauses

## Notes
- Found by the review of the game's use of item 164. `evaluator/localscl.go`.
- The four hit pauses of `probe-borrow-stop` were filmed beside v1.0.0. The place of a shadow was corrected in the game.
