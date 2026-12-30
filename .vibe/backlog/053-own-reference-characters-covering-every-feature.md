---
status: todo
depends_on: [035]
---
# Own Reference Characters Covering Every Feature

## Description
Author OpenKakutou's own reference characters under a free licence, in a `.cns` version and a `.zss` version. Once the combat milestone is done, they replace Kung Fu Man and the Elecbyte files as the test subjects. To make good test subjects, together they must exercise every feature: each controller and trigger that MUGEN 1.0/1.1 and Ikemen GO support, plus the Ikemen GO extensions.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility. The characters run unmodified in Ikemen GO, so the differential tests (item 036) can compare against them (roadmap decision `038`).

## Acceptance Criteria
- [ ] The characters (`.def`, `.air`, `.cmd`, `.cns`, `.zss` variant, `.sff`, `.snd`) are committed under a free licence
- [ ] A coverage check lists every controller and trigger supported by Ikemen GO (source commit cited) and shows each one used at least once by the characters, with no gap left unexplained
- [ ] They load through `character` and play a full scripted match in Ikemen GO without error
- [ ] The engine's tests and differential traces use them, and the Elecbyte fixtures (roadmap decision `044`) can then be removed

## Notes
Product Owner request, 2026-11-18: to be done once the current work is finished (combat milestone, item 035). Not to be confused with the abandoned item 053 of roadmap decision `043`, which was a minimal character with the same goal.

## Measure and plan (2026-12-29)
Our own characters now exist (`character-NAME` repositories, roadmap decision 060). The Product Owner recalled the goal on 2026-12-29: they are there to cover as many features as possible in the video tests. So a character's moves are chosen by what no reference match covers yet.

Counted by name in the files, against the controller and trigger tables of Ikemen GO v1.0.0 (`src/compiler.go`): written in a file, not proven to run in a match. The triggers are approximate, a parameter can have the name of a trigger.

| | Controllers, of 159 | Triggers, of 276 |
|---|---|---|
| Kakou v0.5.0 | 26 | about 36 |
| `.cns` and `.cmd` files of this repository | 69 | about 93 |
| In neither | 90 | about 179 |

The 628 matches recorded from the collection cover more, but their characters cannot be shipped.

A proposal of who carries what, each through a move that makes sense for the character:

| Character | Features |
|---|---|
| Kakou, robot | helper (a drone), armour (`HitOverride`), rotation and transparency (`Angle*`, `Trans`), screen effects (`EnvShake`, `EnvColor`, `AllPalFX`, `BGPalFX`, `Zoom`, `Pause`), `RemapPal`, `ModifyExplod`, `ModifyProjectile` |
| Brakk, the colossus (exists, `character-brakk`) | throws of several steps (`Target*`, `BindToTarget`), guard break, dizziness, red life, `Gravity`, `AttackMulSet`, `DefenceMulSet` |
| Kagé, the lynx ninja (exists, `character-kage`) | teleport, shadows (helpers that act for him), walls (`PosFreeze`, `ScreenBound`, `PlayerPush`), maps of parent, root and team, `TargetAdd`, `RemapSprite`, decoy (`HitOverride`) |
| Nomad with a staff | written in ZSS: `OverrideClsn`, `TransformClsn`, `AssertInput`, `ShiftInput`, `ModifyHitDef`, `ModifyReversalDef` |
| Redhead with tonfas | chains, `MoveHitReset`, texts, dialogue, victory quote, `Storyboard`, score |
| Spearwoman | depth, stage and camera (`ModifyStageVar`, `ModifyStageBG`, `Camera`), shadows and reflections |
| Athlete | MUGEN 1.0 only, no extension; tag team (`TagIn`, `TagOut`) |

Some features fit no move (`SaveFile`, `LoadState`, `MatchRestart`...): a training move or a test match of their own.
