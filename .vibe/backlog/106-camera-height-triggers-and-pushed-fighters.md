---
status: in_progress
depends_on: []
---
# The camera's height in the triggers, and which fighters were pushed

## Description
The game's camera now follows the fighters vertically (game item 106), which leaves two gaps in the engine:
- `CameraPos Y` and `ScreenPos Y` still assume a camera fixed in height (shortcut in evaluator/triggers.go): `TickConfig` only carries the camera's x edges.
- On a tick where two fighters are pushed apart, Ikemen GO's camera follows a fighter's previous position (src/char.go:13004-13010, 14673 @ 54d4148a). The engine does not report the push, so the game's camera is one tick early: ticks 424 to 440 of the kfm-mirror recording differ in `cam.y`.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `CameraPos Y` and `ScreenPos Y` give Ikemen GO's values with a raised camera
- [ ] The game can read which fighters were pushed on a tick, and its kfm-mirror comparison no longer differs on `cam.y`
