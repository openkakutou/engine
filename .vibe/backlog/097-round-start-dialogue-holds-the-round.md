---
status: todo
depends_on: []
---
# Round-start dialogue holds the round

## Description
The `dialogue` controller (Ikemen GO) opens the fight screen's character dialogue, and the round stays held while it plays (`src/fightscreen.go:3615-3625`, `sys.motif.di.active`, at the reference commit `54d4148a`). The engine does not model it: in the recorded kfm_zss mirror, kfm.zss's round-start dialogue (`testdata/reference/chars/kfm_zss/kfm.zss:175-190`) holds round state 1 until tick 383 in Ikemen GO, while the engine starts the fight at tick 208. The kfm-simul and kfm_zss-tag recordings diverge at the same point.

Found by engine#092's review (2026-12-06): that item made the kfm mirror match through tick 234 and left the kfm_zss mirror at 207.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO through the differential traces (roadmap decision 038).

## Acceptance Criteria
- [ ] The `dialogue` controller and the round hold it causes follow Ikemen GO (the dialogue's text and portraits are exposed for the game to draw; the engine only holds the round while it is active)
- [ ] The kfm_zss mirror, kfm-simul and kfm_zss-tag recordings match past their fight start (tick 383 for the kfm_zss mirror), baselines raised in the same change
- [ ] An end-to-end scenario through `Tick` on the kfm_zss fixture pins the hold
