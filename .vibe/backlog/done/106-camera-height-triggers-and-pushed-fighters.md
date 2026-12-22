---
status: done
depends_on: []
---
# The camera's height in the triggers, and which fighters were pushed

## Description
The game's camera now follows the fighters vertically (game item 106), which leaves two gaps in the engine:
- `CameraPos Y` and `ScreenPos Y` still assume a camera fixed in height (shortcut in evaluator/triggers.go): `TickConfig` only carries the camera's x edges.
- On a tick where two fighters are pushed apart, Ikemen GO's camera follows a fighter's previous position (src/char.go:13004-13010, 14673 @ 54d4148a). The engine does not report the push, so the game's camera is one tick early: ticks 424 to 440 of the kfm-mirror recording differ in `cam.y`.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `CameraPos Y` and `ScreenPos Y` give Ikemen GO's values with a raised camera
- [x] The game can read which fighters were pushed on a tick, and its kfm-mirror comparison no longer differs on `cam.y`

## Result
The camera is given in `TickConfig.Camera`; `Context.InterPos` is the position Ikemen GO's camera follows. In a copy of the game reading it, the five recordings of game/native/testdata/differential that move or raise the camera become identical on every frame (kfm-mirror 1015, the four camera ones 1424). A caller that gives no camera gets the old values. The distance to an edge is now cut to a whole number, as in Ikemen GO. A move made by PosSet, PosAdd, TargetBind or BindToTarget is seen at once: Otherworldly Forest is identical too (1424 frames).
