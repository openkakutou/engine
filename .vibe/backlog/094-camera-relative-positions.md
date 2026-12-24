---
status: done
depends_on: [089]
---
# Camera-Relative Positions

## Description
Ikemen GO's `posSet` x is relative to the camera: `x := sys.cam.Pos[0]/crun.localscl + exp[0].evalF(c)*redirscale` (bytecode.go:6377, commit 54d4148a). The engine has no camera, so `PosSet` x is stage-absolute. The differential comparison (item 036) feeds its engine runs a fixed screen of 145 either side of the centre (`teamScreenEdge`, `differential/team_run.go`), the value of stage0 at camera 0.

It matters for Tag: the fighters waiting on standby enter and leave from the camera's edge, `tag.zss` placing them at the camera less 480 (`posSet{x: const240p(-480) * facing ...}`, data/tag.zss:148), and the states of the entering and leaving fighters read the screen edges. In the recorded Tag match, with the camera of the recording fed to the engine the states, controls and leaders agree on every tick, and only the positions of the fighters waiting outside, entering and leaving differ by the camera's offset.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO through the differential traces (roadmap decision 038).

## Acceptance Criteria
- [x] The engine has a camera position that `PosSet` x (and the other camera-relative controllers Ikemen GO has, listed from its source) reads, set by the caller each tick (TickConfig.Camera, already there: PosSet x and the Pos X, ExplodVar and ProjVar positions read it; bytecode.go:2537, 2676, 4320, 4453, 6377)
- [x] A Tag match's standby fighters wait, enter and leave at the same positions as Ikemen GO's, with the camera of the recording
- [x] The differential run no longer needs a fixed screen of 145 for the team matches, and its baselines are raised in the same change
- [x] One-on-one behaviour is unchanged without a camera (the camera at 0)

## Notes
Found by item 089's Tag differential run (2026-12-03). The game keeps the camera today (`docs/differential.md`: the game keeps its camera, training and slow motion around the runner); the API shape (a TickConfig field or a runner input) is the item's first decision.

## Result (round 13)
The engine already read the camera; the team differential run gave it none (a fixed screen of 145). It now plays the camera of stage0 as the one-on-one run does. The kfm_zss Tag match goes from 279 to 480 identical frames (P4, the waiting partner, was put at the camera less 480 by tag.zss each tick: its steps were the camera's). It now diverges at tick 481, in the life a hit takes (ikemen 953, engine 948), not a position.
