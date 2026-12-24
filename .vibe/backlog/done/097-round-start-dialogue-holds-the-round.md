---
status: done
depends_on: []
---
# Round-start dialogue holds the round

## Description
The `dialogue` controller (Ikemen GO) opens the fight screen's character dialogue, and the round stays held while it plays (`src/fightscreen.go:3615-3625`, `sys.motif.di.active`, at the reference commit `54d4148a`). The engine does not model it: in the recorded kfm_zss mirror, kfm.zss's round-start dialogue (`testdata/reference/chars/kfm_zss/kfm.zss:175-190`) holds round state 1 until tick 383 in Ikemen GO, while the engine starts the fight at tick 208. The kfm-simul and kfm_zss-tag recordings diverge at the same point.

Found by engine#092's review (2026-12-06): that item made the kfm mirror match through tick 234 and left the kfm_zss mirror at 207.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO through the differential traces (roadmap decision 038).

## Acceptance Criteria
- [x] The `dialogue` controller and the round hold it causes follow Ikemen GO (the dialogue's text and portraits are exposed for the game to draw; the engine only holds the round while it is active)
- [x] The kfm_zss mirror, kfm-simul and kfm_zss-tag recordings match past their fight start (tick 383 for the kfm_zss mirror), baselines raised in the same change
- [x] An end-to-end scenario through `Tick` on the kfm_zss fixture pins the hold

## Result (round 12)
`round.Dialogue` follows `MotifDialogue.step` (motif.go:4894-5124): start time, the typewriter at each side's `textdelay`, `<wait=N>` tags, switch time, end time, the cancel keys (b, c, x, y, z, s) and the skip key (a) of any player. The player whose lines it plays is drawn with `RandI(0, n-1)` on the match's seed, a draw even for one player (motif.go:4358-4372), which the recorded matches show. It starts in round 1 when the intro reaches ctrl.time and holds the round clock while active (fightscreen.go:3615, system.go:3333-3336). `RoundRunner.Dialogue()` and `TeamRunner.Dialogue()` give the game the lines to draw and `HideBars`.

The reason the recorded hold is 175 ticks and not the 330 ticks of the `<wait>` tags: the recording's script presses P1's `a` at tick 233 and P2's `x` at tick 273, and `x` is a cancel key. The kfm_zss mirror, played with those keys, matches Ikemen GO on all 1015 frames (the fight starts at 383), kfm-simul on all 822, and the kfm_zss tag match now on 279 frames instead of 207 (see below).

shortcut: `redirectid` is not acted on (`force` is, since the second review); a helper's lines are its own; `<name=...>` and `<displayname=...>` read as empty, which shortens a line by the name's length; the portraits and the text are not modelled (the game draws them). No character of the collection except the reference kfm_zss uses the controller.

The kfm_zss tag match still diverges at tick 280, after its fight start (tick 211): P4, the opponent's waiting partner, moves from x 480 to 467.75, 458, 450.5... in Ikemen GO while the engine keeps it at 480. It is not the dialogue (the dialogue has been over since tick 100); not looked into.
