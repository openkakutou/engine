---
status: todo
depends_on: []
---
# The controllers of Ikemen GO v1.0.0 the engine does not know

## Description
Checked on 2026-12-29: of the 159 controllers in the table of Ikemen GO v1.0.0 (`src/compiler.go`), `IsSupportedController` answers no for these 56 (`Zoom`, `SndPan`, `ScoreAdd`, `TargetScoreAdd`, `Text`, `ModifyText` and `RemoveText` were done since, then `ModifySnd` without its pan and loop and the eight of the dizziness and the guard, item 125: 40 are left). A character that uses one plays on without its effect.

- **Texts and output:** AppendToClipboard, ClearClipboard, DisplayToClipboard, PrintToConsole
- **Camera and stage:** Camera, Depth, GroundLevelOffset, ModifyBGCtrl, ModifyBGCtrl3D, ModifyStageBG, ModifyStageVar
- **Sound:** ModifyBGM, PlayBGM
- **Targets:** TargetAdd
- **Attacks and boxes:** ModifyHitDef, ModifyReversalDef, OverrideClsn, TransformClsn
- **Inputs:** AssertAnalogVector, AssertCommand, AssertInput, ShiftInput, ChangeMovelist
- **Maps:** MapReset, ParentMapAdd, ParentMapSet, RootMapAdd, RootMapSet, TeamMapAdd, TeamMapSet
- **Drawing:** RemapSprite, ShaderSet, TransformSprite
- **Match:** MatchRestart, RoundTimeAdd, RoundTimeSet, Storyboard, LoadFile, SaveFile, LoadState, SaveState

The `ZoomVar` trigger is not read either: the zoom's state is the game's (no character of the collection uses it).

Some may be read by the game instead: not checked.

The eight of item 125 act on the fighter that runs them alone: a `redirectid` that names another does nothing, and is reported. None of the `Target…` controllers reads `redirectid`, `TargetScoreAdd` included: they act on the targets of the fighter that runs them, where Ikemen GO acts on those of the one named (`getRedirectedChar`, `src/bytecode.go`). None of the 400 files of the collection searched on 2026-12-29 writes it.

**Use, counted on 2026-12-29** in the user's collections (folders whose `.cns`, `.st`, `.cmd` or `.zss` files name it): DisplayToClipboard 481, AppendToClipboard 125, SndPan 90, PrintToConsole 15, ScoreAdd 12, Text 4 (6 files counted again, all of one game, "SEGA vs CAPCOM"), the dizziness and guard points 2, RemoveText 2, and 1 each for ClearClipboard, MatchRestart, ModifySnd, TeamMapAdd, TeamMapSet, ModifyBGCtrl, GroundLevelOffset, ModifyStageBG, TransformClsn and ModifyStageVar. The others: none. The clipboard and the console only write text for the author of a character. What `Text` leaves out: `redirectid`, the fonts of the character and of the screenpack, `xangle`, `yangle`, `projection`, `focallength`; no text of the collection read on 2026-12-29 uses them.

## Acceptance Criteria
- [ ] The use of each in the collection is counted, and they are done in that order, each shown by a move of one of our characters (item 053) and a match recorded on Ikemen GO v1.0.0
