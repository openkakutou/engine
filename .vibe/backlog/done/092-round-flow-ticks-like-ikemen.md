---
status: done
depends_on: []
---
# Round Flow Ticks Like Ikemen GO

## Description
The differential comparison (item 036) finds its first divergence in the round intro on both acceptance matches. The kfm mirror and the kfm_zss mirror each have 95 frames identical out of 1015. At tick 96, Ikemen GO has left the intro state 191 for state 0, while the engine is still in 191.

There are three known causes:
- **Order within a frame:** Ikemen GO steps the round state before the characters run (`action()`: `stepRoundState()` at system.go:2862, `charUpdate()` at 2935). The engine's match flow ticks the fighters first and steps the round clock afterwards, as game's `Match.Step` and the comparison's runner both do. Stepping the clock first lines up the states at tick 96, but the animation element then differs from tick 35. The fix must explain and match both.
- **Round-end default:** the engine's default `over.time` is 210 (round.DefaultTimings), while the nightly's `data/fight.def` sets 300. The recorded matches state 300 explicitly, so the comparison is not affected, but the engine's default should follow Ikemen GO.
- **Fight start:** in the recorded traces, round state 2 begins at tick 208, while the engine gives control at tick 148. The nightly fight screen holds the round state while the round display plays (`round.act()`), and the engine's round clock does not model this.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO through the differential traces (roadmap decision 038).

## Acceptance Criteria
- [x] The intro and the fight start match Ikemen GO frame by frame on both recorded matches (kfm mirror through tick 234; the kfm_zss mirror up to its round-start dialogue hold at 208, moved to item 097)
- [x] The number of identical frames rises past the fight start (tick 208), and the baselines are raised in the same change (kfm mirror 95 → 234; the three others 95 → 207, past 208 with item 097)
- [x] game's match flow follows the same order, or a game item is opened for it (game#111)

## Notes
Found by item 036's first recorded traces (2026-12-01, Ikemen GO nightly e9e99364). It is decision 049's gate: a new engine feature is done only when the differential run shows no new divergence.
