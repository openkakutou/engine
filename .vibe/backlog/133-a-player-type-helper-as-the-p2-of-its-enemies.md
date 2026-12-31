---
status: todo
depends_on: [145]
---
# A helper of the player type as the P2 of its enemies

## Description
Ikemen GO v1.0.0 looks for a fighter's P2 among its enemies of the player type, the helpers made with `helpertype = player` included (`enemyNear` with the P2 list, char.go:14283; `isPlayerType`, 5573). An enemy that stands nearer such a helper than its player turns to the helper, and its `P2Dist`, `P2StateNo`... read it. The engine gives helpers of that type their states -3 and -2, the screen, the push and the power of a player, but nobody takes one for its P2 (`evaluator.Context.PlayerType`).

33 characters of the collection write `helpertype = player` (text scan of 2026-12-28). No recorded match shows a difference yet: the opponent of the built matches stands still.

## Acceptance Criteria
- [ ] A match recorded on Ikemen GO v1.0.0, where an enemy is nearer the helper than its player, is identical
