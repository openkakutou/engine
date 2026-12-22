---
status: in_progress
depends_on: []
---
# A projectile counts as soon as it is spawned, and a player has 256 at most

## Description
In Ikemen GO a projectile joins its player's list the moment its controller runs, so `NumProj` and `NumProjID` count it in the rest of the same tick, for the player and its helpers alike (src/char.go, `numProj`, `numProjID`, `spawnProjectile` 7848 @ 54d4148a), and a player never has more than `ProjectileMax` of them, 256 by default (src/char.go:7853, src/resources/defaultConfig.ini:118).
Here Felicia (`Darkstalkers/Felicia` of the `ikemen-quick-versus` collection) shows both gaps: her helper's state 60000 (Helper.st) fires a projectile while `Root,NumProjID(60000) = 0`, then starts itself again under the same condition. The count stays 0, so the state runs 2500 times in every tick and 47519 projectiles exist at tick 60 (measured on 2026-12-22). This, not the search in state 66666, is what makes her too slow (item 108).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `NumProj` and `NumProjID` give Ikemen GO's count at every moment of a tick, read by the player, a helper, or through a redirection
- [ ] A player's 257th projectile is not spawned, with a warning
- [ ] A tick of Felicia's match stays under 16 ms (item 108)
