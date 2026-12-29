---
status: todo
depends_on: []
---
# The controllers of Ikemen GO v1.0.0 the engine does not know

## Description
Checked on 2026-12-29: of the 159 controllers in the table of Ikemen GO v1.0.0 (`src/compiler.go`), `IsSupportedController` answers no for these 56. A character that uses one plays on without its effect.

- **Texts and output:** Text, ModifyText, RemoveText, AppendToClipboard, ClearClipboard, DisplayToClipboard, PrintToConsole
- **Camera and stage:** Zoom, Camera, Depth, GroundLevelOffset, ModifyBGCtrl, ModifyBGCtrl3D, ModifyStageBG, ModifyStageVar
- **Sound:** SndPan, ModifySnd, ModifyBGM, PlayBGM
- **Dizziness, guard, score:** DizzySet, DizzyPointsAdd, DizzyPointsSet, GuardBreakSet, GuardPointsAdd, GuardPointsSet, ScoreAdd, TargetAdd, TargetDizzyPointsAdd, TargetGuardPointsAdd, TargetScoreAdd
- **Attacks and boxes:** ModifyHitDef, ModifyProjectile (item 134), ModifyReversalDef, OverrideClsn, TransformClsn
- **Inputs:** AssertAnalogVector, AssertCommand, AssertInput, ShiftInput, ChangeMovelist
- **Maps:** MapReset, ParentMapAdd, ParentMapSet, RootMapAdd, RootMapSet, TeamMapAdd, TeamMapSet
- **Drawing:** RemapSprite, ShaderSet, TransformSprite
- **Match:** MatchRestart, RoundTimeAdd, RoundTimeSet, Storyboard, LoadFile, SaveFile, LoadState, SaveState

Some may be read by the game instead: not checked.

## Acceptance Criteria
- [ ] The use of each in the collection is counted, and they are done in that order, each shown by a move of one of our characters (item 053) and a match recorded on Ikemen GO v1.0.0
