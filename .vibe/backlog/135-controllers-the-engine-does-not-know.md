---
status: todo
depends_on: [145]
---
# The controllers of Ikemen GO v1.0.0 the engine does not know

## Description
Checked on 2026-12-29: of the 159 controllers in the table of Ikemen GO v1.0.0 (`src/compiler.go`), `IsSupportedController` answers no for these 56 (`Zoom`, `SndPan`, `ScoreAdd`, `TargetScoreAdd`, `Text`, `ModifyText` and `RemoveText` were done since, then `ModifySnd` without its pan and loop and the eight of the dizziness and the guard, item 125, then `TargetAdd`, the seven of the maps and `RemapSprite`, decision 075, then `ModifyStageBG`, `ModifyBGCtrl` and `ModifyStageVar`: 29 are left). A character that uses one plays on without its effect.

- **Texts and output:** AppendToClipboard, ClearClipboard, DisplayToClipboard, PrintToConsole
- **Camera and stage:** Camera, Depth, GroundLevelOffset, ModifyBGCtrl3D
- **Sound:** ModifyBGM, PlayBGM
- **Attacks and boxes:** ModifyHitDef, ModifyReversalDef, OverrideClsn, TransformClsn
- **Inputs:** AssertAnalogVector, AssertCommand, AssertInput, ShiftInput, ChangeMovelist
- **Drawing:** ShaderSet, TransformSprite
- **Match:** MatchRestart, RoundTimeAdd, RoundTimeSet, Storyboard, LoadFile, SaveFile, LoadState, SaveState

Some may be read by the game instead: not checked.

The eight of item 125 act on the fighter that runs them alone: a `redirectid` that names another does nothing, and is reported. The `Target…` controllers, `HitAdd`, `LifeAdd`, `RedLifeAdd` and `RemapSprite` read theirs since decision 075. Not checked: the other controllers that take one.

**Use, counted on 2026-12-29** in the user's collections (folders whose `.cns`, `.st`, `.cmd` or `.zss` files name it): DisplayToClipboard 481, AppendToClipboard 125, SndPan 90, PrintToConsole 15, ScoreAdd 12, Text 4 (6 files counted again, all of one game, "SEGA vs CAPCOM"), the dizziness and guard points 2, RemoveText 2, and 1 each for ClearClipboard, MatchRestart, ModifySnd, TeamMapAdd, TeamMapSet, ModifyBGCtrl, GroundLevelOffset, ModifyStageBG, TransformClsn and ModifyStageVar. The others: none. The clipboard and the console only write text for the author of a character. What `Text` leaves out: `redirectid`, the fonts of the character and of the screenpack, `xangle`, `yangle`, `projection`, `focallength`; no text of the collection read on 2026-12-29 uses them.

**Triggers done** (2026-12-30, checked tick for tick by the game's `probe-*` matches): AirJumpCount, AnimLength, AttackMul, InCustomAnim, LeftEdge, NumText, Physics, PrevAnim, PrevMoveType, PrevStateType, RightEdge; then, by the `probe-match-*` matches, DecisiveRound, Defence, DefenceMul, FightTime, IsAsserted, LayerNo, SprPriority, StageBackEdgeDist, StageFrontEdgeDist, StageTime and TimeTotal. Counted again on 2026-12-30 over the 3,792 `.cns`, `.st`, `.cmd` and `.zss` files of both collections, each use read: all are done, the last being `StageBGVar`, for the interactive stage of SEGA vs CAPCOM (`interactivestageChar.zss`).

`AnimElemVar` (the Tag file of SEGA vs CAPCOM), `HitByAttr` and `MoveHitVar` are done; `ReversalDefAttr` (Akiha_TL) already was.

`ExplodVar` and `ClsnOverlap` are done too (the game's `probe-explods` and `probe-clsn`, 1,307 frames each). Left out of `ExplodVar`: the friction, x and y angles and `xshear` an explod writes, which the engine does not read, and the element of an animation of a common file. Left out of `ClsnOverlap`: the `p2clsnrequire` of the HitDef. An explod that a `redirectid` makes or changes is seen by `ExplodVar` once the turn is over only (decision 075). `root, map(x) := 1` is still lost: no file of the collections read on 2026-12-31 writes one.

`StageVar` (174 reads of the name or the author in 27 files of the quick-versus collection) and `StageConst` read the stage the host gives in `MatchInfo.Stage` (the game's `probe-stage`). Left out: `!StageVar(info.name) = "b"` and `StageConst` of a name that is also a redirection (`StageConst(enemy)`) are errors where Ikemen GO reads them, and a bound of the stage with a decimal part loses it; no file of the collections does any of it.

A stage that answers the fight is done: `StageBGVar`, `NumStageBG` and the controllers `ModifyStageBG`, `ModifyBGCtrl` and `ModifyStageVar` (the game's `probe-background` and `probe-stage-changes`, values and pictures). The engine knows nothing of how a background moves:

```mermaid
flowchart LR
  C[Character's code] -->|StageBGVar, ModifyStageBG,<br/>ModifyBGCtrl, ModifyStageVar| E[engine: an interface the host fills]
  E --> G[game: the match holds the background<br/>and its own copy of the stage]
  G --> S[stage library: BGPlay runs it, one tick at a time]
  S --> D[game: StageLayers draws what BGPlay shows]
```

The match runs a tick of the background before the characters' turn, so that a character reads the tick it is in and its change is drawn at once.

Left out: the angles, `xshear`, `focallength` and `projection` of an element; the colours a `ModifyBGCtrl` gives (its PalFX and palettes) and `ModifyBGCtrl3D`; the angles, `focallength`, `projection` and `window` of the shadow and the reflection in `ModifyStageVar`; in a team match, new starting places do not move those of the next round. No file of the collections uses any of it. Three slips of v1.0.0 are reproduced: `reflection.ydelta` writes the `yscale`, the first number of `reflection.offset` is not converted, and `StageVar(shadow.ydelta)` reads the `yscale`.

**Every trigger of the table of v1.0.0 is known** since 2026-12-31 (decision 076), most of the last forty checked by the game's `probe-triggers`: 1,307 ticks, every value the same. Left out:

- `HelperVar(ownprojectile)`, `preserve` and `clsnproxy` read back what was written, and the helper does nothing of it; a projectile's `ownpal` and `remappal` likewise.
- `HitDefVar(guard.dist.height…)` and `depth…` read what the HitDef writes, else the constants: neither an `AttackDist` nor an earlier HitDef of the same state.
- The `mul`, `dir`, `diradd` and `decay` of a `fall.envshake` are not kept from the HitDef.
- `AnimPlayerNo` and `SpritePlayerNo` do not read the `animplayerno` and `spriteplayerno` of a `ChangeAnim`.
- The x and y angles are kept and read, not drawn, nor `pivot`.
- The game does not answer `Analog`, the length, position, volume and loop points of the music, `MotifVar`, `GameVar(persistlife)` and `persistmusic`, the name and the author of the lifebar, and a sound of the common file in `SoundVar`.
- `SelfCommand` in the states of another reads the commands of the fighter, not of the owner of the state.
- `IsHost` is always 0: v1.0.0 has a host online and in a replay, and the game does not play online yet. That is why it is not in `probe-triggers`, a recording being a replay. The lifebar's values, the music, `Analog`, `MotifVar`, `ProjClsnOverlap`, `XAngle` and `YAngle` are not in it either: tests of the engine and of the game alone cover them.

## Acceptance Criteria
- [ ] The use of each in the collection is counted, and they are done in that order, each shown by a move of one of our characters (item 053) and a match recorded on Ikemen GO v1.0.0
