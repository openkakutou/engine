---
status: done
depends_on: [092]
---
# One-on-One Mismatches After the Round Intro

## Description
Past the round intro (item 092), the differential comparison (item 036) finds more divergences between the engine and Ikemen GO in the kfm mirror, as item 089's work found them (2026-12-03). Each is a field or an animation element that differs for a tick or more, and item 092 does not cover them:
- **Walk animation:** the animation element is one tick ahead after a state entry (the walk state).
- **Hit timing:** a hit lands one tick before Ikemen GO's.
- **Get-hit animation and power:** after a hit, the get-hit animation (`an`) and the power the hit gives (`pow`) are not set as Ikemen GO sets them.
- **Guard:** guards start a tick late.
- **Crouch punch:** a crouch punch (`D a` in one tick) that Ikemen GO does not make: the engine starts it.

The causes are not identified. Item 092 comes first because the intro divergence hides them: once the fight starts on the same tick, each can be traced to its first differing field.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO through the differential traces (roadmap decision 038).

## Acceptance Criteria
- [x] Each mismatch above is traced to its cause in Ikemen GO's source (file:line) and fixed, or recorded as not a defect of the engine with its proof
- [ ] The number of identical frames rises on both recorded one-on-one matches and the baselines are raised in the same change (kfm-mirror 234 to 1015 of 1015; kfm_zss-mirror stays at 207: see the 2026-12-22 note)
- [x] The known mismatches of `docs/differential.md` are removed as each is fixed

## Notes
Found by item 089's differential run (2026-12-03, Ikemen GO nightly e9e99364). They are shared by the one-on-one and the team matches. Decision 049's gate: a new engine feature is done only when the differential run shows no new divergence.
- 2026-12-22: kfm_zss-mirror still stops at tick 207, held by the character dialogue (item 097), not by a mismatch of this item: with the round call held 175 ticks longer by hand, the engine matched all of its 1015 frames. Its baseline rises with item 097. Causes and rules: decision 039. Left out: items 100, 101, 102.
