# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

## [2.157.0] - 2027-01-02

### Added

- `LoadModeFighterProgramFS` loads, after the common states of the action loader, the further common states files a game names for its mode, so that a mode's rules can live in a file as in Ikemen GO.
- The round clock takes `SkipCalls`, and the round and team runners give it what the fighters assert of `skipRoundDisplay` and `skipFightDisplay`: a round whose fighters skip the calls starts its fight as soon as the introductions are over, as Ikemen GO's does.
- `differential.Match` reads an optional `mode`, the game mode of Ikemen GO a match was recorded in.
- `TickConfig.GameMode` gives every fighter and helper the name of the game's mode, which the `GameMode` trigger reads; it used to read an empty name in a match played through `Tick`.

### Removed

- `TickConfig.Asserted` and `AssertFlags.With`: the host that used them (Training's flags) gets its rules from a common states file now.

### Fixed

- A fighter or a helper that a Pause or a SuperPause holds still runs its `Statedef -4`, as in Ikemen GO v1.0.0 (`data/training.zss` relies on it); its current state and the other negative states wait for the pause to end.
- The power a helper earns is given to its player in the helper's next action, as in Ikemen GO v1.0.0: the `givepower` of a hit that a helper of type `player` takes, and the `getpower` of a hit by its `ReversalDef` or its own projectile. It was never given.
- The time since a projectile last touched (`ProjHitTime`, `ProjContactTime`, `ProjGuardedTime`, `ProjCancelTime`) counts for a helper that owns its projectiles; it stayed at its first value.
- A helper that a pause holds reads the match's present round timer and pause time, and no longer those of the tick before the pause.

## [2.156.0] - 2027-01-01

### Added

- `CameraTargetOf` gives what a fighter or a helper gives the camera for a tick, so that a game that holds a frame on its own gives it the same.

### Fixed

- The edges of a body that the camera follows are summed in the order of Ikemen GO v1.0.0: those of a character whose space is not 320 wide could differ by the last bit.
- A `Helper` whose `stateno` the character does not have now makes its helper, as Ikemen GO v1.0.0 does: it is counted by `NumHelper`, stays in that empty state and can be sent to a real one by a `ChangeState` with `redirectid`; it used to be skipped with a warning. A negative `stateno` starts the helper in state 0.

## [2.155.0] - 2027-01-01

### Added

- `FighterProgram.CnsStates` and `MapCnsStates` give every `.cns` state a character runs, a negative state once per file that adds to it.

### Fixed

- A character of Ikemen GO (`ikemenversion`) keeps the states -4 to -1 of every `.cns`, `.cmd` and `.zss` file, run in the order of the files as in Ikemen GO v1.0.0: those of a later `.cns` or `.cmd` file were ignored.
- `TargetState` gives the states of the character whose state runs it, and the fighter's own only from -2 and -4.
- A guard without its state 150, 152 or 154, and a fighter lying in 5110 without 5120, enter the missing state empty.
- A fighter in another character's states gets up in that character's 5120 and lands in its 52.
- A `ChangeState` with `continue = 1` in a negative state leaves what the next files add to that state running.
- A guard that kills follows the get-hit states: 5070 for a trip, 5080 when lying.

## [2.154.0] - 2027-01-01

### Added

- `p2getp1state` is applied, for a `HitDef`, a `ReversalDef`, a `Projectile` and their `Modify` controllers: with 0 the fighter hit enters its own state `p2stateno`, in its own space; with 1 and no `p2stateno` it takes the attacker's common get-hit states.

### Fixed

- A state the character does not have is entered empty, as in Ikemen GO v1.0.0, where the engine refused it after a `p1stateno` or a `p2stateno`, and cleared the armed attack and the contact counters after a `ChangeState`.
- `p1stateno` and `p2stateno` give the states of the character whose state ran the attack, when the attacker was in another character's state.
- A projectile with `p1stateno` does not hit when its thrower was hit in the same tick.
- A fighter that changes what it borrows in a hit pause keeps the size of the picture it still shows (`DrawScl`, `DrawScale`, `OffsetScale`).

## [2.153.1] - 2027-01-01

### Fixed

- A `HitDef` is spent at the end of the tick of its contact, as in Ikemen GO v1.0.0, and no more one tick later: `HitDefAttr` reads it on the next tick.
- A projectile that touches while its owner lies down takes the stance off the attack the owner still holds, as in v1.0.0. It still does not hit.
- `GetHitVar(attr)` reads the attack as it stands when it hits, with the changes made since it was armed.
- The spark of a `ReversalDef` that reverses another `ReversalDef` is placed with the `sparkxy` of both.

## [2.153.0] - 2027-01-01

### Added

- `Context.OffsetScale` and `Context.ShadowOffsetScale` give the size the offsets of a frame are drawn at, for the body and for its shadow. The WASM output has them (`offsetScale`, `shadowOffsetScale`), and the `drawScale` of a fighter.

### Fixed

- `Context.DrawScl` and `Context.DrawScale` follow the character whose sprites are shown, as Ikemen GO v1.0.0 does, and no more the one whose animation is shown: a fighter thrown by a character of another width keeps its size.

## [2.152.0] - 2027-01-01

### Added

- `ModifyPlayer` reads `powermax`, as Ikemen GO v1.0.0 does: the power comes down to it at once, and it lasts in the next rounds. `Context.PowerMax()` is the largest power the fighter has now.

### Fixed

- In a team match, a largest life changed by `ModifyPlayer` lasts: it was undone at the next tick. The score of a team at the end of the time takes it, and the next round keeps it.
- A round starts with a red life equal to the life, whatever the largest life, and a Turns winner that stays keeps its red life.

## [2.151.0] - 2027-01-01

### Added

- `ChangeAnim` and `ChangeAnim2` read `animplayerno`, `spriteplayerno` and `readplayerid`, in the order of Ikemen GO v1.0.0: `elem` and `elemtime` are read before `value`.
- The WASM output says whose sprites a fighter shows, `spritesFromOpponent`.

### Changed

- `Context.AnimSource` keeps the player an animation came from and the one whose sprites it is drawn with. It replaces `Context.AnimFromOpponent`, and `DrawnAnim.Source` replaces `DrawnAnim.FromOpponent`. `Context.AnimCharacter` replaces `OpponentAnims`. `Context.ChangeAnim` takes the source.

### Fixed

- In a team match, a fighter that shows the animation of an opponent keeps it when another opponent comes nearer.
- `SpriteVar` reads the sprite file of the player whose sprites the fighter shows.

## [2.150.0] - 2027-01-01

### Added

- `ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `RoundTimeAdd`, `RoundTimeSet`, `AssertCommand` and `ShiftInput`, as Ikemen GO v1.0.0 runs them. What reads the boxes, the ground, the clock, the commands and the HitDef follows the change.
- `Context.ClsnSideOf`, `ClsnEdges` and `evaluator.BoxesTouch`: the boxes of a fighter as they are tested, scaled, turned and overridden.

### Changed

- A fighter has one HitDef, `Context.HitDef`, set where its controller runs. It replaces `HitDefAttr`, `HitDefWritten`, `HitDefIkemen`, `HitDefGuardDist`, `HitDefSide`, `ReversalParams` and the event that armed it at the end of the turn; `ReversalAttr` is now a method.
- `Context.SizeBoxAt` also returns whether there is a size box. `hitdetect.Space` has an `Angle`. `combat.HitDefParams.FallShakePhase` is gone.
- `combat.HitDefParams.Overlay` writes parameters onto a HitDef already resolved. `Projectile.HitDefIkemen` is gone: the version is in the resolved HitDef.

### Fixed

- A HitDef without a valid `attr` arms nothing and forgets the one before, a ReversalDef with an empty `reversal.attr` reverses nothing and hits with the `attr` it writes, a HitDef run in a negative state is cleared by the state entered in the same tick, and a negative `hitonce` counts as 1, as in Ikemen GO v1.0.0.
- A HitDef that was reversed is spent, whatever its `hitonce`, and no longer cancels projectiles. An `attr` with a state and no attack arms nothing.
- A projectile keeps its HitDef as it was thrown: a `ModifyProjectile` writes only what it names, and no longer moves the values that depend on it (guard velocities and times, types of animation, corner push, power, red life, dizzy and guard points). It ignores the parameters Ikemen GO v1.0.0 ignores there.
- The default phase of `fall.envshake` is chosen as the shake runs, from the frequency it has then, and `GetHitVar(fall.envshake.phase)` reads 0 until one is written.

## [2.149.0] - 2027-01-01

### Changed

- `NewFighterRuntime` is gone: `FighterProgram.NewRuntime` and `NewRoundRuntime` make every runtime, with what the program knows.
- The controllers that name a map are told by their registration, no longer by lists written by hand.
- The longest functions of `evaluator`, `statemachine`, `combat` and `input` are cut into named parts. No match changes.

## [2.148.0] - 2027-01-01

### Changed

- `Context.ProjectileOps` replaces `NewProjectiles`, `ProjectileChanges` and `ThrowsFor`, and `ProjectileOp` the `ProjectileChange`: one list of throws and changes, in the order they ran.
- The `*.cornerpush.velmul` HitDef parameters are no longer read, as no source file of Ikemen GO v1.0.0 names them; `HitDefParams.CornerPush` returns only the distances.

### Fixed

- A `ChangeState` with `continue = 1` runs the new state before the rest of the old one, in `.cns` and `.zss` states, and in a hit pause.
- A `TagIn` or `TagOut` with a `stateno` runs the new state before it reads the parameters that follow: its `ctrl` wins over the one of the new state.
- A `SelfState` whose `readplayerid` names a third player runs the states of that player at once.
- `SelfCommand` reads the commands of the character whose state runs.
- The keys of `TagShiftFwd` and `TagShiftBack` (`data/common.cmd`) are read in every mode, with the character's `[Remap]`.
- `StopSnd` with `channel = -1` stops the sounds of every player.
- A `PosSet` or `PosAdd` on a fighter another one binds moves it from the place of the bind for the tick, and the distances count it.
- A `Projectile` and a `ModifyProjectile` act in the order they ran, those of a helper for its player too.
- A `PalFX` given to a helper is reported whether it has acted, is to act, or is held by a pause.

## [2.147.0] - 2027-01-01

### Changed

- For a program that uses the Go module: a fighter with no enemy has a nil `Context.P2` and a `P2Slot` of -1, also once its enemies are knocked out; `Context.P2Last` is gone, `evaluator.DistX` and `DistXAtTickStart` are `TurnDistX` and `TurnDistXAtTickStart`; the `Decided` of a runner can go back to none during a round; `LoadActionFighterProgram` and `LoadTurnsFighterProgram` read `tag.zss` too, and name it when it is missing.

### Fixed

- A fighter made neutral, or sent to the other side, no longer stops the match: a fighter with no enemy goes on acting, reads nobody and turns to the last enemy it had, as in Ikemen GO.
- A round decided by a KO or by a side with only neutral fighters goes back to the fight when the reason is gone in time, as in Ikemen GO.
- After a knock-out, a winner that has lost life since an earlier decision of the round no longer wins a "perfect".
- The bonus of the first attack is given to nobody when a fighter enters a hit state by itself or is hit by its partner: player 1 got it.
- A combo counts for the side a fighter is on, and a helper chooses its enemy from its own side.
- The raised defence of a `SuperPause` covers neutral fighters too.

## [2.146.0] - 2027-01-01

### Changed

- A tick costs a little more, as every player now steps the commands of every other one, as in Ikemen GO: 0.03 to 0.18 ms on the three characters measured, and about twice the memory asked for in a duel.

### Fixed

- A player held or thrown by a MUGEN character can get out with the commands that character defines, as in Ikemen GO: holding a button to recover against the wall in the states of Eko (Arcana Heart), pressing directions to shorten Blanka's hold (Capcom vs. SNK 2).
- A MUGEN character that reads the command of another one (`enemynear, command = "x"`) reads the one at the place this name has in its own list, as in Ikemen GO.

## [2.145.0] - 2026-12-31

### Changed

- For a program that uses the Go module: `FighterProgram.CommonCommandNames` is `CommonCommands`, the commands themselves, given with `WithCommonCommands`; `Context.CheatCommand` is the index of the command plus one; `input.DistinctNames` is `input.CheatList`; `HitDefParams.CornerPush` no longer takes the version, which is `HitDefParams.IkemenStates`.

### Fixed

- A computer held or thrown by its opponent is given a command drawn among those of the opponent's list, as in Ikemen GO: it recovered from some throws when it should not, and missed other recoveries.
- The commands of `data/common.cmd` that a character does not have can be given to its computer-played helpers.
- A hit keeps the rules, MUGEN's or Ikemen GO's, it was made with: how long a guard slides and how far the attacker is pushed back at the edge of the screen no longer depend on what the attacker does when the hit lands. The same goes for a projectile.

## [2.144.0] - 2026-12-31

### Changed

- For a program that uses the Go module: `Context.OutOfState` is `Context.InState`, the other way round; `Context.CheatCommand` is kept until the commands of the fighter are updated again, and is read by `Context.CommandReads`.

### Fixed

- `noaicheat` counts when the `command` trigger is read, so only one asserted earlier in the same tick stops the command the computer is given, and a helper held by a pause is given it too, as in v1.0.0.
- What a fighter does to one in a custom state follows the version of that fighter, no longer that of the states it runs: the life a `LifeAdd` leaves without `kill`, and the `persistent` counters kept by a state it is given.

## [2.143.0] - 2026-12-31

### Changed

- Every controller written with a `redirectid` acts at once on the fighter it names, and a later trigger of the same turn reads what it did, as in v1.0.0. A length is converted to the space of the fighter named. The seed, the score and the flags of the match stay those of the fighter that runs it. An id nobody has warns and does nothing.
- What `PosFreeze`, `PlayerPush`, `Width`, `Height`, `ModifyShadow` and `ModifyReflection` set is cleared for everyone before anyone acts, as in v1.0.0, so one fighter can set it on another whichever acts first.
- `AllPalFX`, `BGPalFX`, `EnvShake`, `EnvColor`, `Zoom`, `ModifyStageVar`, `ModifyStageBG`, `ModifyBGCtrl` and `Null` run whatever `redirectid` is written on them, as in v1.0.0, which reads none.
- For a program that uses the Go module: `Context.ActOnTarget` and `Context.SpawnHelper` take the fighter that runs the controller and the one it acts on; `Context.AssertOps`, `Context.RedirectedOps`, `evaluator.RedirectedOp`, `evaluator.TagOp`, `Context.TagOps`, `statemachine.RegisterController`, `ControllerHandler` and `ResolvedHandler` are gone.
- For a program that uses the Go module, `statemachine.ApplyController` changes the `Context` it is given even when it fails; `RunCompiled` still leaves it as it was. `zssexec.RunState` and `RunStateDuringHitPause` run a state on the `Context` itself.

### Fixed

- `root, Power` and `helper(5), Power` read at once what a `PowerAdd`, a `PowerSet`, a hit or the header of a state gave to the player or to its helper, as in v1.0.0.
- The combo counted by a `HitAdd` is read at once by every fighter of the side.
- A helper made by a helper counts at once in `NumHelper` for the player and its other helpers.
- `ChangeState` and `SelfState` with a `redirectid` change the fighter named, which enters the state at its next action; they changed the one that ran them. `continue` and `readplayerid` are read.
- `RootVarSet` and `RootVarAdd` run by a player write nothing, a player having no root: they wrote on the player.
- `HitFallSet` leaves `xvel` and `yvel` out for a fighter that nobody holds as a target.
- `ParentVarSet`, `ParentVarAdd`, `RootVarSet` and `RootVarAdd` read their value even where nothing is written, so a `Random` in it draws a number.
- A hit counts in the combo of the side its `teamside` names, and in none for `teamside = 0`.
- A fighter that `ModifyPlayer` puts in no team, or in the other one, keeps its own place in the match: its helpers, its projectiles and its pauses are its own.
- `TagIn` and `TagOut` act at once, parameter by parameter, and leave the control as it is when they are given none.
- A `HitDef` given to a fighter that has already run its own in the tick replaces it.
- A `ChangeAnim` given to a helper that has acted shows its new boxes in the same tick.
- `ChangeState` with `continue = 1` leaves the `persistent` counters of the new state alone.
- A `ReversalDef` counts its hits in the combo of its side.
- A `SuperPause` gives its power as it runs, no longer at the next tick.
- A `Dialogue` without `force` no longer takes away the `force` of one before it.
- An event a helper is given by another fighter (a trail, a sound) is no longer lost.
- A `HitDef` run in state -3, -2 or -1 hits.
- A `ChangeAnim` given to a fighter that has acted in the tick counts for the hits of that tick.
- A helper pushes the enemies, not everyone, in the tick it is made.
- `GetHitVarSet` sets `chainid`, `fall.xvel`, `fall.yvel`, `fall.damage`, `fall.envshake.time`, `freq`, `phase`, `ampl` and `yaccel`; `ModifyPlayer` sets `lifemax`.
- `TargetAdd` of a fighter that is a target already notes its holder as the last one, as in v1.0.0.
- A helper written in ZSS that reads or writes itself through another fighter (`root, helper(5), var(1)`) sees what its turn has done so far, and what it writes stays, as in Ikemen GO v1.0.0.
- Once the round takes no more damage, a trigger read after a `LifeAdd` or a `LifeSet` sees the life unchanged at once, no longer at the end of the turn.
- A target added by `TargetAdd` is reached by the controllers that follow in the same turn: its life changes and `TargetBind` places it in that tick, as in v1.0.0.
- A helper destroyed earlier in the tick is no longer a target: `TargetLifeAdd` with `index = 0` takes the next one.
- A fighter that is its own target is moved by `BindToTarget`, and is bound to no one.
- A `TargetDrop` with `redirectid` that keeps one target draws it in the random sequence of the match.

## [2.142.0] - 2026-12-31

### Changed

- For a program that uses the Go module, the fighters are linked instead of copied (decision 079). `evaluator.Opponent` and `Context.Snapshot` no longer exist: `Context.P2`, `Parent` and `Root` are `*Context`, `Helpers` and `Players` are `[]*Context`, nil for none. `P2: evaluator.Opponent{Valid: true, Consts: c}` becomes `P2: &evaluator.Context{Consts: c}`, and `P2.Valid` becomes `P2 != nil`. `HelperSpawn.P2From` and `ProjectileSpawn.P2From` are an `evaluator.P2Place`: where P2 stood when the controller ran. `Context.VarOps` and `RedirectedVarOp` are gone, the write reaching the fighter itself. `Context.Valid`, `ReaderScl`, `ReaderHitID` and `ReaderIsIkemen` are gone too: who reads is kept beside the reading.
- The match a tick hands back holds no link between its fighters. To read one through another between two ticks (`p2, StateNo`), call `TickResult.Link` or `TeamMatch.Link` first.
- `Context.StateOwnerCharacter` says what a fighter reads of the character whose states or animations it runs, which was read in `P2`.

### Fixed

- A player sees at once the command the computer gives to its helper, as in Ikemen GO v1.0.0.
- `root, map(x) := 3` writes the map of the player, as in v1.0.0: the value was lost.

## [2.141.0] - 2026-12-31

### Added

- Every trigger of Ikemen GO v1.0.0 is known; a character that read one of these stopped the match. New ones: `HitDefVar`, `ProjVar`, `HelperVar`, `ClsnVar`, `ProjClsnOverlap`, `SpriteVar`, `DrawPal`, `ZoomVar`, `EnvShakeVar`, `SoundVar`, `BGMVar`, `GameVar`, `FightScreenVar`, `FightScreenState`, `MotifVar`, `MotifState`, `IntroState`, `OutroState`, `DebugMode`, `IsHost`, `Analog`, `Angle`, `XAngle`, `YAngle`, `Scale`, `Offset`, `Alpha`, `Attack`, `Index`, `LocalCoord`, `AnimPlayerNo`, `SpritePlayerNo`, `IkemenVersion`, `DisplayName`, `HelperName`, `SelfCommand`, `LastPlayerID`, `PlayerIndexExist`, `HelperIndexExist` and the older names `StageBackEdge` and `StageFrontEdge`. What a few of them leave out is in the backlog item 135.
- `MatchInfo.Host` (`HostReads`), `MatchInfo.Shake` and `FighterProgram.Sheet`: what the host answers for the triggers that read what it holds (decision 076).
- `Clock.IntroState`, `Clock.OutroState` and `SlowTime`: the step of the round before and after the fight.
- `AngleSet`, `AngleAdd`, `AngleMul` and `AngleDraw` keep their `x` and `y`, which `XAngle` and `YAngle` read.

### Fixed

- A helper without `keyctrl` guards with the keys of its player, as in Ikemen GO v1.0.0: one that stands with control and is struck while its player holds back blocks the blow.
- `guard.dist.width` is read as `guard.dist`, a distance left out is 0 and a negative one changes nothing, as in v1.0.0.
- The y of `down.velocity` and `airguard.velocity` is no longer lost when a z is written after it.
- What `AngleDraw`, `Offset` and `Trans` made of a fighter is no longer read of one whose turn is still to come.

## [2.140.0] - 2026-12-31

### Added

- `MatchInfo.Background`: the stage's moving background, which the host runs. The triggers `StageBGVar` and `NumStageBG` read it, and the controllers `ModifyStageBG` and `ModifyBGCtrl` change it, as in Ikemen GO v1.0.0 (the projection, and the colours of a background controller, left out).
- `MatchInfo.ChangeStage` and the controller `ModifyStageVar`: a character changes the settings of the stage, which the host keeps (the angles, projection, focal length and window of the shadow and the reflection left out). `RoundRunner.PlaceStart` moves the place a fighter starts its next round from.
- `TickConfig.Limits`: the ends of a stage finer than the common space, with their decimals.

### Fixed

- A stage whose limits are closed on each other no longer stops the match: the fighters are held there, as in Ikemen GO v1.0.0.
- The `alpha` of `trans = sub` is only read for a character made for Ikemen GO, as in v1.0.0; the others always subtract in full.
- Nobody turns by themselves on a stage of `autoturn = 0`, as in Ikemen GO v1.0.0.

## [2.139.0] - 2026-12-31

### Added

- `MatchInfo.Stage` (`evaluator.StageInfo`): what the host tells of the stage, for `StageVar` and `StageConst`.
- The trigger `StageConst`, as in Ikemen GO v1.0.0: a character that read it stopped the match.

### Fixed

- `StageVar` reads the stage's name, author and numbers, as in Ikemen GO v1.0.0; the texts were empty and the numbers 0.

## [2.138.0] - 2026-12-31

### Added

- The triggers `ExplodVar` and `ClsnOverlap`, as in Ikemen GO v1.0.0: a character that read one stopped the match.

### Fixed

- The arguments of a trigger written after a redirection are read on the fighter whose expression it is, as in Ikemen GO v1.0.0: `enemy, Var(Var(0))` took the number of the variable from the enemy, and `root, Ceil(FVar(1))` the variable from the root.
- A variable written through a redirection is written, as in Ikemen GO v1.0.0: `root, Var(20) := 5` in a helper changed nothing.
- `Random` and `RandomRange` after a redirection draw from the match's seed: they gave the same number every time.
- A helper lying down gets up sooner when its player presses a key, as in Ikemen GO v1.0.0, and draws a random number for it.
- A helper has its `RunOrder` as soon as it is made.
- `RunOrder` read through a redirection to a helper, or in a team match, is the one of the tick, not of the tick before.

## [2.137.0] - 2026-12-30

### Added

- The triggers `AnimElemVar`, `HitByAttr` and `MoveHitVar`, as in Ikemen GO v1.0.0: a character that read one stopped the match.

### Fixed

- The `HitBy` and `HitOverride` slots of every fighter count down before anyone acts, as in Ikemen GO v1.0.0: one given to a fighter that acts later in the tick lost a tick.

## [2.136.0] - 2026-12-30

### Added

- The triggers `DecisiveRound`, `Defence`, `DefenceMul`, `FightTime`, `IsAsserted`, `LayerNo`, `SprPriority`, `StageBackEdgeDist`, `StageFrontEdgeDist`, `StageTime` and `TimeTotal`, as in Ikemen GO v1.0.0: a character that read one stopped the match.
- `TickConfig.MatchInfo` is what the host tells every fighter of the match: the stage's edges and time, the decisive round, the fight time of the matches before.

### Fixed

- `TimeElapsed` counts the ticks of fight of a round without a time limit; it read 0.
- A fighter that has not acted yet in a tick shows the others none of its `AssertSpecial` flags of the tick before, but those a pause keeps, and shows at once those another has given it.

## [2.135.0] - 2026-12-30

### Added

- The triggers `AirJumpCount`, `AnimLength`, `AttackMul`, `InCustomAnim`, `LeftEdge`, `NumText`, `Physics`, `PrevAnim`, `PrevMoveType`, `PrevStateType` and `RightEdge`, as in Ikemen GO v1.0.0: a character that read one stopped the match.

### Fixed

- Every fighter turns to face its opponent before any acts, as in Ikemen GO v1.0.0: the first to act read the other's facing and animation of before its turn.
- `ScreenWidth`, `ScreenHeight`, `GameWidth`, `GameHeight`, `FrontEdge`, `BackEdge`, `BottomEdge` and the `Const240p` family of a fighter in the states of another count in that one's localcoord.
- The `anim` of a `ChangeState` or a `SelfState` is the fighter's own animation, after a `ChangeAnim2` as well, and one the fighter does not have changes nothing.

## [2.134.0] - 2026-12-30

### Added
- `RemapSprite` reads its `preset`, a `[RemapPreset name]` section of the constants file (`Constants.RemapPreset`), and its `redirectid`.

## [2.133.0] - 2026-12-30

What a fighter does through another: the shadows of Kagé, the third character of the project, act for him as in Ikemen GO v1.0.0.

### Added
- Controllers `TargetAdd`, `ParentMapSet`, `ParentMapAdd`, `RootMapSet`, `RootMapAdd`, `TeamMapSet`, `TeamMapAdd`, `MapReset` and `RemapSprite` (without its `preset` and `redirectid`). `Context.SpriteRemaps` holds the sprites to show in place of others: a host draws `SpriteRemaps.Shown(group, image)`.
- `redirectid` of `MapSet`, `MapAdd`, the `Target…` controllers, `BindToTarget`, `HitAdd`, `LifeAdd` and `RedLifeAdd`: they act for the fighter it names.
- Triggers `Clamp`, `Lerp`, `Sign`, `Rad`, `Deg`, `Atan2` and `ParentExist`. A character that used one stopped the match.
- `FighterRuntime.HeldColours`, the `PalFX` and palette remaps an explod or a helper without `ownpal` is drawn with.

### Fixed
- An explod or helper drawn with the colours of a helper keeps them, as they were last shown, once that helper is gone.
- A helper or a target bound to a fighter that another pushes is drawn where that fighter is, on the ticks of the push too: it was some pixels behind.

## [2.132.0] - 2026-12-30
### Added
- `Explod.Angle`, the `angle` of an Explod and of a ModifyExplod, and `Explod.DrawnAngle`, the turn a host draws it with.

## [2.131.3] - 2026-12-30
### Fixed
- A dizzy fighter, or one whose guard is broken, gets its control back in a Tag match and in a match with a Turns side: their fighters now load Ikemen GO's `dizzy.zss` and `guardbreak.zss`, as those of the other modes do.

## [2.131.2] - 2026-12-30
### Fixed
- An Explod whose animation has the prefix `GO` and draws a random number (`GO 5400 + randomRange(0, 2)`) is made: it stopped the match, so a broken guard did as soon as the host gave the effects of `data/gofx`.

## [2.131.1] - 2026-12-30
### Fixed
- `ModifyExplod` reaches only the explod its `index` names, as in Ikemen GO v1.0.0: the four stars above a dizzy fighter turn each on its own instead of lying on one another. The same for `RemoveExplod`.

## [2.131.0] - 2026-12-30

Dizziness and guard break, as Ikemen GO v1.0.0 plays them. A host that loads `data/dizzy.zss` and `data/guardbreak.zss` with its common states has both.

### Added

- `DizzySet`, `DizzyPointsAdd`, `DizzyPointsSet`, `GuardBreakSet`, `GuardPointsAdd`, `GuardPointsSet`, `TargetDizzyPointsAdd` and `TargetGuardPointsAdd`; the parameters `dizzypoints` and `guardpoints` of a `HitDef` and of an `AttackMulSet`, `dizzy` of a `TargetLifeAdd`, `dizzypointsmax` and `guardpointsmax` of a `ModifyPlayer`.
- A dizzy fighter, or one whose guard is broken, has no control; the hits it took go on counting in the same combo while it is dizzy.
- `TickConfig.DizzyPoints` and `TickConfig.GuardPoints`: whether hits and guards take the points. Off by default, as in Ikemen GO.
- `InputTime`, `PalFXVar(bg.time)`, and `GetHitVar` of `frame`, `dizzypoints`, `guardpoints`, `air.velocity.x`, `air.velocity.y` and `down.recover`.
- `GetHitVarSet` of `xvel`, `yvel`, `fall`, `fall.recover`, `fall.recovertime`, `down.recover`, `down.recovertime`, `dizzypoints` and `guardpoints`.
- `ModifySnd` for the volume, the speed and the priority of a sound that plays: an event the host applies.
- `SelfStateNoExist`: whether a character has a state itself, the common ones included.
- The `GO` prefix of a `PlaySnd` (`SoundEvent.GoFx`): a sound of Ikemen GO's `data/gofx/gofx.snd`.

### Fixed

- A fighter held in the states of a character of another `localcoord` falls at its own gravity there too: `Gravity` and the physics of the air gave it the number of its own space, four times too weak for a character of 320 in one of 1280.

### Changed

- `AttackMulSet`'s `value` also multiplies the dizzy and guard points.
- `LoadActionFighterProgram` also asks for `dizzy.zss` and `guardbreak.zss`, in the order of Ikemen GO's `Common.States`. A host that has no such file must add them.

## [2.130.0] - 2026-12-30

### Fixed

- `AssertSpecial` gives its flags to the fighter `redirectid` names, reads `flag4` to `flag8`, and `enabled = 0` takes a flag of the whole match away from all, as in Ikemen GO v1.0.0.
- A pause drops the `Intro`, `RoundNotSkip` and `RoundNotOver` of a fighter it holds, as in v1.0.0: a round won ends in time though a pause holds its winner.

## [2.129.0] - 2026-12-30

### Added

- `GlobalAsserted`: whether a fighter or one of its helpers asserted an `AssertSpecial` flag of the whole match (`NoBarDisplay`, `SkipRoundDisplay`...) in the last tick. As in Ikemen GO v1.0.0, one that a pause holds asserts none.

## [2.128.0] - 2026-12-30

What changes is for a host (the game that runs the engine): the fights are the same.

### Added

- `TickConfig.Asserted`: the `AssertSpecial` flags the host asserts for everyone at each tick, once all have acted (knock-outs, hits, what the round reads of them).
- `RoundRunner.Progress()` and `TeamRunner.Progress()`: the rounds of the match won and drawn, the one that is over included. A host has no count of its own to keep.
- `RoundRunner.Before` and `TeamRunner.Before`: the count of the rounds before the one being played. A host sets the draws it allows there, and gives it to the new runner that starts a round again.

### Removed

- `TickConfig.NoKO`: give `Asserted` the flags of Ikemen GO's training, `evaluator.AssertFlagSet("globalnoko", "nokofall", "nokovelocity")`.
- `RoundRunner.MaxDraws` and `TeamRunner.MaxDraws`: set `Before.MaxDraws`.

## [2.127.1] - 2026-12-29

### Fixed

- The sound of a `SuperPause` comes from the middle of the screen, not from the side of the character.
- A sound tells where its character stood (`SoundEvent.X`): a helper that destroys itself in the same tick is heard from there.

## [2.127.0] - 2026-12-29

### Added
- The `Text`, `ModifyText` and `RemoveText` controllers, as Ikemen GO v1.0.0 plays them: each fighter and helper keeps its texts (`evaluator.Context.Texts`), which move and leave with the ticks, a pause included; a helper's stay after it unless its `DestroySelf` has `removetexts`. `FighterRuntime.EachText` gives a host those to draw. A `redirectid` is reported as not supported.

## [2.126.0] - 2026-12-29

### Added

- `RoundRunner.MaxDraws`, `TeamRunner.MaxDraws` and `Progress.MaxDraws`: the draws a match allows, 1 by default as in Ikemen GO v1.0.0. `Progress.Draws` counts them, `RoundResult.Winners` tells who wins a round.

### Changed

- `Progress.MatchOutcome` gives `NoWinner` (-1) for a match that ends in a draw.

### Fixed

- A round drawn after the one draw a match allows is won by both sides, and both Turns sides lose their member, as in Ikemen GO v1.0.0. Two Turns teams knocked out together each round never ended their match.
- A fighter that stays against a Turns side has its life full again after such a draw.

## [2.125.0] - 2026-12-29

### Added

- `TickConfig.MatchNo`: the number of the match in its run, that the trigger `MatchNo` reads. It read 1 always.

## [2.124.1] - 2026-12-29

### Added

- `RoundRunner.ConsecutiveWins` and `TeamRunner.ConsecutiveWins`: the matches each side has won in a row without losing a round, as Ikemen GO v1.0.0 counts them. A host gives those won before the match and reads them after it.

### Fixed

- The trigger `ConsecutiveWins` read 0 always.

## [2.124.0] - 2026-12-29

Released by mistake without its code: use 2.124.1.

## [2.123.0] - 2026-12-29

### Added

- The score of a match, as Ikemen GO v1.0.0 counts it, compared with it tick by tick (`drill-score`): `MatchState.Score` and `TeamState.Score`, the points of the round of each side, and `ScoreBefore`, those of the rounds before, which a host may set. In a match with a Tag or a Turns side, the bonuses of `score.zss` are not given yet.
- `ScoreAdd` (with its `redirectid`), `TargetScoreAdd` (without it), and `score` of a HitDef, a ReversalDef and a Projectile; none gives points under `AssertSpecial noscore`.
- The triggers `Score` and `ScoreTotal`, and of `GetHitVar`: `score`, `playerid` (or `id`), `playerno` and the comparison `GetHitVar(attr) = SCA, NA`.
- `switch` in a `.zss` file, with its `case`, of one or several values, and its `default`.

### Changed

- `LoadActionFighterProgram` also loads Ikemen GO's `data/score.zss`, which gives the points of the first attack, the counters, the damage, the combos and the wins: a host must ship it next to `action.zss`, or it is named among the files not found.

### Fixed

- A hit that follows, in the same tick, the one that sent a fighter into a state (a throw, a `p2stateno`) gives it its damage and nothing else, as in Ikemen GO v1.0.0: it no longer changes its hit count, its attr, its drawing priority nor the way it turns, and its attacker does not enter its `p1stateno`.

## [2.122.0] - 2026-12-29

### Added

- `SoundEvent.Mix`: how a sound plays, as Ikemen GO v1.0.0 computes it from `PlaySnd`: volume, speed, repeats, side, priority, and what ends it. A hit's sound, a super pause's and a K.O.'s have theirs.
- `SoundEvent.At`: the character a hit's sound is heard from, the one hit; `SoundEvent.From` and `ControllerEvent.From`: the helper that asked for the sound, whose channels are its own (`inheritchannels` is not read).
- `SndPan`: reported as an event, for the sounds that already play; it also moves those asked for earlier in the tick.
- `Context.SoundCuts`: the fighter was hit or changed state in this tick, which ends the sounds that ask for it (`stopongethit`, on by itself on channel 0, and `stoponchangestate`); `FighterRuntime.EachSoundCuts` gives those of a player and of its helpers.
- The echo of a K.O. (`ko.echo`): its sound again at 50 % then 25 %, 59 and 119 frames later, slow motion or not.

### Fixed

- The channel of a hit's sound (`hitsound.channel`, `guardsound.channel`) is read.

## [2.121.0] - 2026-12-29

### Added

- `Zoom`: reported as an event, its `pos` in the common space, for the game to draw the match nearer.
- `TickResult.IntrosSkipped` and `TeamTickResult.IntrosSkipped`: the intros were skipped in this tick, and the effects of the screen end, as in Ikemen GO.

### Fixed

- What a helper asks of the screen (`EnvShake`, `EnvColor`, `BGPalFX`, `Zoom`...) is no longer lost when the helper acts before its player, as an attacking helper of an idle player does.
- The `AfterImage` of a helper is no longer reported as its player's.
- The spark of a hit is where the fighter is drawn, no longer where it is going: a fighter pushed in the tick before, whose blow jumps as it lands, had its spark too high (Ikemen GO v1.0.0, a spark is an explod bound to it).

## [2.120.1] - 2026-12-29

### Fixed

- `ModifyProjectile`: its `id` names the projectiles to change and no longer replaces the id of their `HitDef`; a new `projid` is counted by `NumProjID` at once; its values are not read when no projectile matches.

## [2.120.0] - 2026-12-29

### Added

- `ModifyProjectile`, as in Ikemen GO v1.0.0: it changes the live projectiles of the fighter, or of the player `redirectid` names, all of them or those of an `id` and an `index`. It changes what `Projectile` reads: speed, animation, bounds, hits, drawing, and the parameters of its `HitDef`. A helper needs `redirectid` to change the projectiles it threw, which are its player's.
- `projangle`: how far a projectile's sprite is turned (`Projectile.Angle`).

## [2.119.0] - 2026-12-28

### Changed

- A `MakeDust` is an explod of the engine (`TickResult.Explods`), as in Ikemen GO v1.0.0, no longer an event: the common dust 120, at most one every `spacing` ticks, none with the `nomakedust` flag. It has no id: neither `NumExplod` nor `RemoveExplod` reaches it.
- Every fighter that slides on the ground in a hit state, or lands, makes the ground dust of Ikemen GO v1.0.0's common states (`data/system.zss`), in every mode.

## [2.118.0] - 2026-12-28

### Added

- `Context.BeforeHits`: the combo, the hits received and the hit state as Ikemen GO v1.0.0's lifebar reads them, before the hits of the tick are found. A lifebar that reads the `Context` itself shows a combo a tick early.

## [2.117.0] - 2026-12-28

### Added

- What a host needs to darken the screen during a `SuperPause` as Ikemen GO v1.0.0 does: how bright it leaves the screen (`SuperBrightness` of the state: half with `darken`, or the `brightness` parameter over 256, now applied), and who is left out of it (`Context.UndarkenedTime`: the fighter or the helper that asked for it and those that share its palette).

### Fixed

- When two chars ask for a `Pause` or a `SuperPause` in the same tick, the last one to run gives the `endcmdbuftime`, the darkening and the brightness, even when the pause that runs is the other's, as in Ikemen GO v1.0.0.

## [2.116.1] - 2026-12-28

### Fixed

- The round timer stops a tick after a `Pause` or a `SuperPause` begins and starts again a tick after it ends, as in Ikemen GO v1.0.0, which counts the time before the pauses. The fight time (`TickResult.FightTime`) follows the timer, and `TimerFreeze` holds it too. In a match played by a `RoundRunner` or a `TeamRunner`; `Tick` alone has no clock to order them and stops at once.

## [2.116.0] - 2026-12-28

### Fixed

- A sound that a `StopSnd` stops later in the same tick is no longer among the sounds of the tick, in whichever state either is, as in Ikemen GO v1.0.0, where nobody hears it (match `ice-ryu-vs-kfm`, tick 727). A host stops first, then plays: a `StopSnd` followed by a `PlaySnd` on its channel leaves the new sound.
- What a character reads of something that is not there is undefined, as in Ikemen GO v1.0.0: a redirection to nobody, an element the animation lacks, a division by 0, a `P2` when every enemy is over KO. It counts as 0, but `!` of it (`!target,ishelper` without a target) and an interval that reads it are undefined too, so false. An invalid `Ln` or `Log` is undefined too, not an error.
- `Max` and `Min` give a float, and whole numbers are 32-bit ones: a number written past their end is that end.
- A projectile keeps the attack multiplier of its throw, faces the way it goes when thrown backward, takes its thrower's animation when its own does not exist, and hits in the order it was thrown.
- A helper counts itself in the parameters that make it (`NumHelper` in its `pos`). One made with `helpertype = player` runs the states -3 and -2 of its character and stands on the screen as a player.
- A `SuperPause` raises the defence of the enemies being hit before its tick, not of the one that tick hits.
- A fighter bound to a helper that destroys itself stays in its state.
- In the slow motion of a KO the camera moves on every frame: `FollowCamera` is called once for each, `TickConfig.Shown` saying how much of the movement each shows. A host that moved its camera on the held frames must no longer do it.
- A parameter the engine makes nothing of, such as the `freqmul` of a `PlaySnd`, still draws its `Random`, and a `ModifyExplod` without its explod draws those of its `remappal` and `id` only.
- The `size.*` parameters of a `Helper` are read in one order: two of them with a `Random` gave a different match from one run to the next. A helper refused for want of room reads nothing.
- A `TargetPowerAdd` on a helper of the player type gives its power to the player; `IsHelper(-1)` is false for a MUGEN character; assigning a variable of negative number is undefined.
- An `ExplodBindTime` leaves the explod its next step; a `ModifyExplod` with a postype no longer turns one that faces left.

## [2.115.0] - 2026-12-28

### Added

- The tags of a `Dialogue` act as in Ikemen GO v1.0.0: `<map=…>`, `<state=…>` and `<anim=…>` change the player they name, for the tick after (matches `drill-dialogue` and `drill-dialogue-skip`, recorded on v1.0.0). `<state=…,-1>`, which takes a player out of the match, is not followed.
- For a host that draws a dialogue: `RoundRunner` and `TeamRunner` give `DialoguePlayers` and `DialogueTags`, `round.Dialogue` its texts, how much of them is typed, and the side that talks. `FighterProgram.DisplayName` and `ShownName`.

### Fixed

- `<name=…>` and `<displayname=…>` stand in the text of a dialogue: they were dropped, so the line was shorter and the fight started too early.
- A `<wait=…>` whose time is not a whole number waits for nothing, and a `<clear=…>` empties its line, as in Ikemen GO.

## [2.114.0] - 2026-12-28

Matches built on purpose from the characters' own commands, and recordings that also hold helpers, projectiles, explods and sounds (decision `070`), showed what follows; each is played by a match recorded on Ikemen GO v1.0.0.

### Added

- A helper has a player id of its own: `ID`, `PlayerIDExist` and `playerid(n)` read it.
- `bindid` of `Explod` and `ModifyExplod`.
- The sound of a KO (11,0, unless `AssertSpecial` `nokosnd`) and the `sound` of a `SuperPause` are among the sounds a tick asks for.
- The variables from `IntPersistIndex` and `FloatPersistIndex` on, and the named ones (`map`), go on to the next round: a gauge a character keeps in a variable is no longer empty at each round.
- For a host: `Context.MaxPowerMode` keeps a fighter's power full (Ikemen GO's `-maxpowermode`), and `Context.LifeMax` set by a host in a match of two is kept; both last the whole match.
- The trigger `RoundsWon`: it used to stop a match.
- `AssertSpecial` `noinput` and `postroundinput`.
- A `redirectid` may name a helper in `RemapPal`, `TagIn`, `TagOut` and `LifebarAction`.
- For a host: `FighterProgram.GoFxAnimLengths`, the animations of `data/gofx/gofx.def` with their length, and `Explod.GoFx`: with them, the explods whose animation has `GO` before its number are made, as the one of a Tag change.
- `ikemen-trace coverage` tells what the recorded matches show, `build` makes matches from a character's commands, and `new` makes team matches and matches against the computer.

### Changed

- Five bugs of Ikemen GO v1.0.0 are corrected, as in its development version and in MUGEN 1.1 (`docs/departures.md`, roadmap decision `058`). They are the only wanted departures from v1.0.0:
  - A guard holds for the attack's `ground.hittime` when it gives no `guard.hittime`, for characters without an `ikemenversion` too: they held for the `ground.slidetime`, most often shorter.
  - A hit with a `p1stateno` that is not a throw and a hit of the same priority both land, whichever is looked at first.
  - An attack that a `ReversalDef` reverses hits nobody else: neither the partner nor the owner of the helper that reverses it. When the `ReversalDef` has a `p1stateno`, another attack that touches its fighter in the same tick lands one tick later, if it still stands.
  - The second attacker of a fighter whose `ReversalDef` of `hitonce = 1` has reversed the first one hits in the same tick, not in the next.
  - The enemy behind counts 30 of the common units farther when the nearest is chosen, 60 for a character of 640 by 480.
- For a host: `TickConfig.Ikemen100Bugs` plays v1.0.0's five rules, to check matches recorded on it. A game leaves it off.
- `GameMakeAnim` makes an explod, that `NumExplod` counts. For a host: it is in `TickResult.Explods`, no longer an event.
- For a host: `Explod.SuperMoveTime` and `PauseMoveTime` replace `MovesInPause`: `supermovetime` lets an explod go on in a `SuperPause` only, `pausemovetime` in a `Pause` only, each until the explod is that old.
- `ScreenWidth` and `ScreenHeight` are decimal numbers: half of 641 is 320.5.
- An explod with bind time does not move by its velocity.
- `MatchOver` holds from `over.hittime` after the decision of the round, no longer at once.
- Members of a team that share their power have the highest power cap of the team.
- Nobody jumps between the decision of a round and `over.waittime`, and the keys do nothing once the time is over.

### Fixed

- A hit's spark is moved by the drawing offset (`size.draw.offset`, `Offset`) of who hits, a helper's own included, and a reversal's by that of the fighter reversed. For a host: the place of a `HitSpark` event includes it, so a host that added the fighter's offset stops doing so; its new `facing` (1, -1) is the way to draw it.
- An explod placed on the opponent (`postype = p2`) follows it for its `bindtime`.
- A bound explod is drawn where its fighter is once the bodies are pushed apart, no longer one push behind.
- `postype` is read by its first letter, as in `postype = L`.
- An explod placed on a fighter counts its `size.draw.offset` and its `Offset`, as the fighter's drawing does.
- A `hitsound`, `sparkno` or `anim` whose file letter is before a function (`sIfElse(...)`) is read, and the `Random` in it drawn when the attack is made.
- `HitDefAttr` reads a `HitDef` from the next controller on.
- `HitAdd` no longer changes the target's `GetHitVar(hitcount)`; it counts in the combo of its side and, without a target, for the enemies being hit.
- A hit that makes a fighter of another `localcoord` fall gives it the same small speed as in Ikemen GO.
- Once a round is decided, a fighter whose opponent is behind it turns, control or not.
- `GameTime` goes on from a round to the next.
- `RoundTime` starts again at each round.
- `P2Dist` and the like of a character that a bind holds no longer read its place of the tick before.
- `ReceivedHits` and `ReceivedDamage` of a helper go back to 0 once it is no longer hit, a combo goes on while only a helper is hit, and the damage of a hit counts when it is taken, a tick after the hit.
- With several enemies, a `PosSet`, a `PosAdd` or a `BindToTarget` that goes past one changes `P2` at once.
- A helper bound to a fighter that was pushed is no longer drawn a tick behind.
- The skip of the intros leaves no explod to `NumExplod`: a character makes its gauge again.
- A `ModifyExplod` with a `postype` frees a bound explod, and one with a `bindtime` holds it for a tick.
- The effect of a `SuperPause` follows the `localcoord` and the `size.draw.offset` of the fighter.
- An `anim` that begins with a trigger (`stateno + 1`) or a `GameMakeAnim` without `value` no longer stops a match.
- An explod made during a pause no longer disappears before it has played.

## [2.113.0] - 2026-12-27

The rules that still followed the development version of Ikemen GO, each shown by a match recorded on v1.0.0 (decision `065`). 30 recorded matches are added, played by characters of our own: from now on every one of them must be played tick for tick. A second reading of these rules, and 19 more matches of real characters, corrected more (decision `067`), then a hundred matches of real characters recorded at random, of which 95 are kept: they are played tick for tick as well (decision `068`). A third reading corrected some of these corrections (decision `069`).

### Added

- The trigger `RunOrder`.
- `AssertSpecial` `timerfreeze` stops the round's time.
- A `ReversalDef` can reverse a helper's attack, a helper can have one, and `reversal.guardflag`, `reversal.guardflag.not`, `forcenofall` and a `HitDef`'s `ignorereversaldef` are read. A `HitOverride` can catch a `ReversalDef` that has an `attr`.
- `forcenofall` of a `HitDef`: the fighter hit forgets that it was falling.
- For a host: `CameraTarget.Helpers`, the helpers the camera must follow too (`ScreenBound` with `movecamera`): a camera that does not read them stays behind.
- For a host: `TickConfig.ViewLimits`, how far the edges of the camera's view can ever go (`sys.cam.XMin` and `XMax`).
- For a host: `TeamState.Joined`, the order in which the members of Turns sides joined.
- For a host: `TickConfig.NoKO`, nobody is knocked out, for training; `FighterProgram.Revive`, which puts a fighter back on its feet with a life; `match.FighterState.KnockedOut`, the KO flag.

### Changed

- The KO is a flag, `FighterState.KnockedOut`, no longer a life of 0: `NoKO` and `GlobalNoKO` keep the round going, a fighter that a pause or a hit pause holds is knocked out when it ends, and `LifeAdd` or `LifeSet` on a knocked out fighter changes its life only. `round.CheckOutcome` and `CheckTeamOutcome` read the flag.
- When two attacks touch each other and one of them has a `p1stateno`, as most throws have, the first one looked at lands and the other fails: both used to land, without the throw. Only two throws against each other are drawn.
- An attack that reaches several fighters takes them by their ids, those that attack too first, no longer the nearest first; several attacks on one fighter land in the order the fighters acted.
- A reversed fighter cannot be hit for the `ReversalDef`'s `pausetime` + 1 ticks, or for the second number of `unhittabletime`; the first number protects the one that reversed.
- An attack in the air of an Ikemen GO character does not push it back from the corner.
- `map(x)` is always a decimal number: `map(x) / 2` of 3 is 1.5.
- `P2BodyDist Y` in the states of an Ikemen GO character is the gap between the two bodies.
- A member that joins a Turns side takes an id above the others': the fighter that stayed acts first at equal priority.
- For a host: the constants are `Default.LegacyGameDistanceSpec` and `Default.LegacyFallYVelYAccel`; `Legacy.CornerPushDefaults` is gone. A `common.const` of the development version must be replaced by the one of v1.0.0.
- For a host: `RoundRunner.Decided` and `TeamRunner.Decided` can still change until `over.hittime` has passed: count the win once the round is `Over`. A KO in the tick after the end of the time replaces it, one later or in the very last tick of the fight ends as a win on time, and a life lost after the time changes the winner.
- `Alive` stays true until the end of the action that finds the fighter without life. One that loses its last life out of a hit (`LifeAdd`, `LifeSet`) falls from state 5030 and bounces.
- A `ReversalDef` takes the place of the fighter's `HitDef`; one of `hitonce = 1`, or with the `attr` of a throw, reverses one attacker only; its `teamside` is read. Two that meet follow Ikemen GO.
- For a host: a round's time counts before the clock steps, so a round that ends on time leaves the fight one tick earlier, and its poses with it.

### Fixed

- A fighter that moves in a `SuperPause` or a `Pause` keeps its time to move while its own hit stops it, and a `movetime` longer than the pause gives none.
- A state entered in a hit pause runs its `ignorehitpause` controllers twice a tick until the pause ends, as in Ikemen GO: a counter kept there was half of what it should be.
- A `HitDef` that a controller with `ignorehitpause` gives in a hit pause can hit in it.
- Two projectiles that meet: the one that survives stops for its `pausetime` and hits nobody meanwhile; projectiles with no hit left meet too, one that has just been cancelled included, and those of one side or one player do when their `affectteam` says so.
- `ProjHit(1201) = 1`, an id in parentheses, is any projectile's hit; it was never true.
- `EnemyNear, ID` and the like gave the wrong id to player 1 in a match of two.
- The nearest enemy of a character of another resolution counts one behind it 30 of its own units farther, and compares the distances in its own space.
- The spark of a hit is on the edge of the body hit, as wide as its `Width` controllers make it, behind it when it is hit from behind; a projectile's is where the projectile is.
- Nobody alive loses life once `over.hittime` has passed, by a helper's own `LifeAdd` or an enemy's `TargetLifeAdd` neither.
- A member that `ModifyPlayer` puts on no side is left out of the KO, of the score on time and of the poses.
- One on one, the winner on time is the one with the greater part of its life, to a thousandth, no longer the one with more points; `TimeRemaining` and `TimeElapsed` read the round's time.
- A HitDef number given by an expression with many decimals (`pausetime = 12+time/20.0`) was read as 0.
- `AttackDist` read no parameter: the enemy stood guarding too far, or too long.
- A `ReversalDef` with a `p1stateno` reversed one attacker of two when its fighter was not player 1.
- An attack that hits and is reversed in the same tick has no `MoveContact`.
- A fighter hit under a `HitOverride` with `keepstate` before its own attack lands in the tick is not stopped by it.
- The spark of a reversal is on the fighter that reverses, at the height of the attacker.
- Getting up and the end of the guard come after the body of the tick is settled.
- `EnemyNear, P2Dist X`, `Enemy, P2StateNo` and the like read the nearest enemy of the fighter they name; they were always 0.
- A helper with `keyctrl` walks, jumps, crouches and guards from its player's keys, unless the computer plays it, and everyone sees it in its new state before anyone acts: a player that waits on its stand no longer lags behind it.
- A character without state 5900 waits for the fight in it, without control, instead of standing ready from the first tick.
- A helper enters its first state when its turn comes, and is idle until then; one made in a pause acts once before the pause holds it.
- Attack, defence and the push between two bodies are computed with Ikemen GO's precision: a guard damage of 2 on a defence of 80 is 2, no longer 3.
- `airguard.velocity` without a y keeps the default one, half of `air.velocity`'s.
- A `Pause` and a `SuperPause` of the same tick both start.
- `guard.dist` of a `ReversalDef` is read.
- The end of a guard turns the fighter toward its opponent.
- A lying fighter that a hit throws up starts lower, by `movement.down.gethit.offset`.
- A hit that takes a fighter out of another's states gives it its own resolution back at once.
- `NoKO` of a MUGEN character spares everyone, as in Ikemen GO.
- The `[Remap]` section of a `.cmd` file is applied: a character that gives its commands other buttons (Eko, Koichi Hirose, Rohan Kishibe) answered to the wrong ones.
- `projstagebound` is counted from where the camera can go, for a host that gives `TickConfig.ViewLimits`: a projectile thrown to find the wall flew past it.
- A projectile that is over keeps its opponent within guard distance while its last animation plays, when it has a hit left.
- A fighter in the states of another follows the version of their owner as long as they run (the distances cut to whole numbers, the explods, `LifeAdd`, `DefenceMulSet`..., and its own in its states -4 to -1), and `guard.hittime` left out follows the attacker's version.
- A helper whose `pausemovetime` or `supermovetime` is a number too big (`999999999999999`) moves in every pause, instead of in none.
- Two fighters at the same place are out of each other's guard distance, as in Ikemen GO.
- A `HitDef` or a `ReversalDef` without `guard.dist` keeps the reach an `AttackDist` of the state gave: the enemy started to guard for a tick against an attack that asks it not to.
- An `Explod` of an Ikemen GO character without `postype` is placed on the screen, no longer on its character.
- `movement.down.gethit.offset` goes to the right whichever way the fighter faces, and a `PosFreeze` does not hold it.
- A helper sees the enemy in the state its keys have just given it, and a `TargetState` finds its target there.
- Of a `HitDef`'s `guard.dist` and an `AttackDist` in the same tick, the last one decides.
- `EnemyNear, NumEnemy`, `EnemyNear, Enemy, StateNo` and the like read 0; `EnemyNear, P2BodyDist Y` follows the version of the character that reads it.

## [2.112.0] - 2026-12-27

What a film of eight fights still showed next to Ikemen GO v1.0.0 (decision `064`).

### Added

- A hit whose `HitDef` or `ReversalDef` has an `envshake.time` shakes the screen when it is not guarded. For a host: the event `HitEnvShake` (`time`, `freq`, `ampl`, `mul`, `dir`, `decay` and, when written, `phase`), whose shake moves the screen from the next tick on.
- The triggers `WinClutch`, `WinSpecial` and `WinHyper`, always false until now: the lifebar's "Clutch" message can show. For a host: `RoundRunner.ClutchThreshold` and `TeamRunner.ClutchThreshold` are the lifebar's `clutch.threshold`, 10 by default.
- `Context.Drawn` is the animation a fighter or a helper is drawn with: the one of its last step, or the element a ChangeAnim gave during a hit pause, as Ikemen GO v1.0.0 draws it. A host that worked it out from `AnimElapsed` alone held an attacker on the wrong picture for the whole hit pause.

### Changed

- For a host: the `ampl` of an `EnvShake` event is a length of the common space (320 wide), like Ikemen GO's: a character drawn for a higher resolution no longer shakes the screen several times too much. `freq` and `phase` come within their limits.

### Fixed

- An effect with `ignorehitpause = 0` stands still while the fighter that made it is stopped by its own hit, instead of going on and being over: the slashes of a sword vanished as they touched.
- An effect tied to its owner for one tick (`bindtime = 1`, the default) stays tied for one tick, no longer two: it moved a tick late, or began in the wrong place. The bind time a `ModifyExplod` gives counts from its own tick.
- An effect made during a pause that holds it starts after the pause, where its owner is by then, with all its time left. One a pause holds loses the step it had prepared, as in Ikemen GO, and the velocity of one tied to its owner grows meanwhile.
- `MoveCountered`, and the lifebar's "Counter hit", are right when the fighter hit has just begun its attack, or just ended it, in that very tick; a projectile can counter too.

## [2.111.0] - 2026-12-27

The engine follows the last stable release of Ikemen GO, v1.0.0, no longer a development version of November 2026 (decision `063`). Six rules of a fight change, and the faults of our own found on the way go.

### Changed

- A fighter who has just been hit acts one tick (1/60 s) later, as in Ikemen GO v1.0.0: the earliest counter-attack comes out on the tick after the hit ends, no longer on that tick. For a host: `evaluator.Context.ReversalHit` and `ReversalCtrl` are gone.
- A hit that puts either fighter in a state of its own (a throw, most often) misses a fighter whose `HitOverride` catches it: it used to go through. For a host: `combat.HitDefParams.MissOnOverride` is a number, -1 when not written; ask `MissesOverride`. Any `missonoverride` but 0 makes the hit miss.
- Hit against the edge of the screen, the attacker is pushed back the whole distance as soon as the victim reaches the edge: they end a few pixels farther apart.
- A fighter who stands against the edge of the screen lets the other out over several ticks (three quarters of what they overlap in the first), no longer at once.
- A MUGEN character sent into another state while it is frozen by a hit runs the controllers of that state which a `persistent = 0` of the state before used to stop: some of its moves, sounds or effects could be missing.
- The room a fighter takes, which pushes the others and gives `P2BodyDist`, is the one its last action left: a fighter who lands is as narrow as in the air for that tick, and the widths of a `Width` or `Height` controller hold until its fighter's next action has ended. For a host: `evaluator.Context.Body` replaces `WidthEdge`, `WidthPlayer` and `HeightPlayer`.

### Fixed

- An attacker caught by a counter (a `ReversalDef`) falls as the counter says: it kept the fall, the recovery and the hit id of the last hit it had taken.
- Pushed against the edge of the screen by the other fighter, a fighter stops where the edge widths of its `Width` controller say, as when it walks there.
- In the slow motion of a KO, a fighter held past the edge of the screen by a throw pushes the other from the edge. For a host that runs `Tick` or `TickTeams` itself: `TickConfig.Frames` says how many frames the tick takes (`round.Pacer.Next`); the runners set it.
- `ScreenBound` with `value = 0` lets a fighter out of the screen but no longer lets a throw or a bind leave it outside the stage, and its `stagebound = 0`, which was not read, lets it out of the stage for the tick. For a host: `evaluator.Context.StageBound`; `physics.Move` replaces `physics.StepPushed` and has no stage limits.
- Hit against the edge of the screen, a fighter whose state asks for `ScreenBound` 0 pushes the attacker back all the same when the attacker acts first.
- Between characters drawn for different resolutions, a hit or a counter that sends into a state gives its fall shake, its `snap` and the speed of a KO at the scale of that state.
- A fighter thrown into a state in this tick by one hit is no longer caught by its own `HitOverride` at the next hits of the same tick.
- `P2BodyDist X` is right for a fighter whose `Width` numbers turn its box inside out.

## [2.110.0] - 2026-12-25

### Added

- `cmd/matchcost`: what a tick of a character against itself costs in CPU time, native and in WebAssembly, or the digests of every tick to compare two versions of the engine (`docs/tick-cost.md`).
- For who reads expressions: `evaluator.Expression.Reader`, the function of an expression that cannot fail, draw or assign, and `AlwaysHolds`. `statemachine.RunCompiledInPlace` runs a compiled state on the Context given, without a copy.

### Changed

- A tick costs up to 3 times less CPU, with the same matches: in WebAssembly, C18 against herself 0.58 ms for 1.90, Ash 2.08 for 4.63, Mai (XIII) 5.25 for 17.53, Kung Fu Man 0.27 for 0.38 (`docs/tick-cost.md`). It is for slower machines and heavier characters: a calm desktop already held 60 frames a second.
- For a host: `evaluator.ExplodSpawn.P2` is an `evaluator.Placement` (how the opponent stood and the ratio of its space), no longer a whole `evaluator.Opponent`.

## [2.109.0] - 2026-12-25

What a player sees first, then what a host (the game that runs the engine) has to do.

### Changed

- For a host: the engine needs `character` 0.43.0. A command file built by hand writes a zero time with `cmd.Command.ZeroTime` or `ZeroBufferTime` (`cmd.CommandDefaults` has both too); a negative `Time` no longer stands for one.
- For a host: `hitdetect.BoxesOverlap` and `BoxesOverlapIn` count boxes that only touch.
- For a host: a tick changes nothing of the runtimes it is given: played again from a saved copy it gives the same (helpers and `input.State` did not). A copy of a `RoundRunner` still shares its `Clock` and its dialogue, which are pointers.

### Removed

- For a host that reads or builds an `evaluator.Context` by hand (one that only runs `Tick` or `TickTeams` has nothing to do):
  - `HasTarget`, `TargetSlot` and `TargetHeld`: read `Targets`, the players and helpers the fighter holds, each a `TargetRef` (`Slot`, and `Serial`, 0 for the player). `TargetedBy` is who holds it.
  - `GetHit.BindTime`: read `GetHit.Bind` (`Held`, `Slot`, `Serial`, `Time`).
  - `TargetOps`: `ActOnTarget` is called with each `TargetOp` as its controller runs.
  - `TargetState`, `NoteTargetState` and the type `TargetStateNote`: the target itself has its new state at once.
  - `HelperMaker`: `Hooks`, which the engine sets for the turn.
  - `ProjContacts`: `ProjContact`, the last contact of the player's projectiles; its `Kind` (`ProjContactHit`, `ProjContactGuarded`, `ProjContactCancel`) and `Time` replace `HitTick`, `Guard` and `Cancel`.

### Fixed

- A match with helpers made by helpers no longer takes more memory at each tick (Felicia against Baiken: 7 MB a second).
- A helper is hit, held, thrown and pushed as a player is, and holds targets of its own; its Pause and its SuperPause stop the match (Batman's slow motion).
- An attack needs the juggle points its state costs, reads `chainID` and `noChainID`, and hits the nearest first; an attack that could not land beats nothing in a trade, and one of two throws at the same time wins by a draw.
- The Target controllers act where they stand in their fighter's state, no longer after its turn.
- `mindist`, `maxdist` and `snap` leave the fighter hit where the attack wants it (Kirby's stone).
- A fighter keeps every target it holds, not the last one: `NumTarget`, `target(id)`, `index` and `keepone` count them all.
- Boxes that only touch overlap, and stand where `size.draw.offset` and the Offset controller put the fighter.
- A fighter hit in the middle of a combo keeps the count of its falls; its fall damage is divided by its final defence.
- A state entered in a hit pause keeps the `persistent` counters of a MUGEN character, as the engines do: a projectile that comes back into its state counts a hit once (B. Jenet).
- A hit on a fighter lying down reads `down.velocity` and `down.hittime`, and lets it bounce again only with `down.bounce`.
- The flags a character asserted, its transparency, its angle and its Offset are taken back in a hit pause too; a WinMUGEN character keeps them there, as it does in the engines.
- A fighter knocked out next to its partner pushes nobody, and nobody pushes before the intros or in the win poses.
- `TargetDrop` frees a target from its bind whoever of those that hold it bound it.
- A projectile goes at its own bounds (`projedgebound`, `projstagebound`, `projheightbound`) and moves through a pause for its move times.
- Lengths and speeds read through a redirection (`enemynear,Vel X`, `GetHitVar(xvel)`) are in the space of the fighter that reads them, for fighters of two localcoords.
- What a redirection reads is all there: `root,NumTarget`, maps, `sysfvar`, hit counts and explods read 0.
- `P3name != "..."` is true when there is no such player.
- Two directions pressed one after the other are two keys, not a diagonal.
- `2 ** n` in a character for WinMUGEN reads as it does there.
- A command with `time = 0]` or `buffer.time = 0` reads as in Ikemen GO (four characters of CVS, `character` 0.43.0).
- The camera and the edges of the screen hold the fighters after the hits, no longer before them.

## [2.108.0] - 2026-12-25

What a player sees first, then what a host (the game that runs the engine) has to do.

### Added

- The palette effect of a hit: a HitDef's, a Projectile's or a ReversalDef's `palfx.*` colours the fighter it lands on (Sanji's kick burns its victim yellow).
- The round fades out before it ends, and a button pressed in the win poses skips the rest of them, unless a fighter asserts `roundnotskip`.
- For a host: `Timings.FadeOut` is the length of the fade out (`fadeout.time` of the fight.def's `[Round]`), and `RoundRunner.FadeFrames` / `TeamRunner.FadeFrames` say how many frames ago it started, -1 before it (`docs/slow-motion.md`). A host that gives no `FadeOut` has no fade, and `roundnotover` then has no effect.
- For a host: `TickConfig.HomeSide`, the side `IsHomeTeam` is true for. It is 1 (P2) in most of Ikemen GO's modes and 0 in versus, training and watch: `docs/home-side.md` has the side of each mode. Left at 0 everywhere, characters such as Haohmaru (CVS) do not know that the computer plays them.
- `AssertSpecial` with `nokoslow` keeps the KO at full speed.
- The Target controllers read `id` and `index`, and TargetDrop `excludeid` and `keepone`.

### Changed

- During the slow motion of a KO the round's clock counts ticks, not frames: the time before the win poses, the poses and the winner's last inputs last as long as without the slow motion. 2.107.0 counted frames and cut them short; the real program, dumped frame by frame, counts ticks. The slow motion also starts one tick later than it did. A host reads `Frames` as before.
- `roundnotover` holds the round where its fade out would start, no longer at its very end.
- A hit gives the fighter it lands on the draw priority of its `p2sprpriority` (0 when not written), and the attacker that of its `p1sprpriority` when written.

### Fixed

- A state's `sprpriority` is applied when the state is entered: characters that draw a body over another (GohanZ2) no longer show the wrong one.
- A throw lets go of the right fighter: `TargetDrop excludeID = N` keeps its victim (Fire Ken's no longer stays held for ever).
- A parry stance reverses another attacker after the first, and no longer the next hits of the one it has already reversed. A ReversalDef keeps its target, on which the Target controllers act, and ends when its fighter runs a HitDef.
- `TargetState` on a target in a hit pause sends it to the state when it next acts.
- `TargetLifeAdd` divides by the defence, does nothing for 0, and without `kill` leaves 1 life to a target that has none.
- An explod with `removeongethit` goes on the tick its fighter is hit, a hit that a HitOverride's `keepstate` catches included; one on a missing animation, or on one that lasts no time, goes at once.
- An animation element of no time where the loop starts shows for one tick at each turn, and a held element in the middle restarts the animation's length.
- A fighter in a hit state no longer moves through the Pause it asks for itself, and one that was never hit falls by the default `yaccel` in a hit state.
- `ScreenPos Y` is measured from the ground.
- A member who stays on for the next round of a Turns match carries its red life. A KO held by a dialogue has its slow motion when the dialogue ends.

### Known

- The Target controllers act after their fighter's turn, where Ikemen GO's act in the middle of it.

## [2.107.0] - 2026-12-24

### Added

- Red life (`docs/red-life.md`): the share of a hit and of a guarded hit, RedLifeAdd, RedLifeSet, TargetRedLifeAdd, the part TargetLifeAdd takes, the `redlife` trigger, and `Context.RedLife` for a lifebar.
- The slow motion of a KO (`docs/slow-motion.md`): `Timings.Slow`, and `RoundRunner.Frames` / `TeamRunner.Frames`, how many frames the tick just played lasts. The round's clock counts those frames, as Ikemen GO's does. A host that slowed the match down itself stops doing so.

### Changed

- The numbers of a HitDef and of a Projectile, hitsound, guardsound and the value of priority among them, are evaluated where the controller runs, in a `.cns` and a `.zss`, in the order of Ikemen GO's compiler.
- An animation element of no time, or a held one before the last, lasts no time.
- ChangeAnim, or a state's `anim`, that names an animation the character lacks keeps the one that plays; ChangeAnim still moves its element. A fighter just hit keeps the opponent's animation until a valid one of its state replaces it.
- An explod of `removetime = -2` is gone the tick after its animation's last one.
- `helper(0)` and a negative id match any helper; a helper read through `helper(id)` has its parent and root.

### Fixed

- A HitDef followed by a ChangeState into a state with `hitdefpersist` is kept.
- An attack multiplier of 0 deals nothing.
- A state's `anim` is the fighter's own after a ChangeAnim2.
- The second bounce of a fall halves the time spent lying down, and a short one makes the fighter invulnerable.
- ModifyShadow and ModifyReflection are reset each tick, in a hit pause too.

### Known

- The Target controllers read neither `id`, `index`, `excludeid` nor `keepone`: a throw that runs `TargetDrop excludeID = N` lets its own victim go, which can stay held until the time runs out (Fire Ken's state 1530; 41 controllers in 8 of the 473 folders looked at).

## [2.106.0] - 2026-12-24

### Added

- What a host needs to draw every shadow and reflection, described in `docs/shadows.md`: ModifyShadow and ModifyReflection, the shadow and reflection of explods and projectiles, the opacity of a shadow under a blended frame, the shake of a fighter that is hit.
- `CameraTarget.Left` and `Right`: the edges the camera follows, a character's `Width` edges included. A host that keeps its own camera reads them.

### Changed

- Every HitDef that runs evaluates all its parameters, in the order of Ikemen GO's compiler, so that a Random in one of them draws as many times and in the same order (Sagat (CVS2) goes from 1304 to his 1520 recorded frames identical, Ranko against herself with seed 34 to 1318).
- A fighter's `Width` edges keep its body inside the screen.
- `NumHelper` and `helper(id)` no longer count a helper that destroyed itself earlier in the tick.
- ModifyExplod evaluates its `palfx.*` once for each explod it reaches that has a palette of its own.
- A forced dialogue that starts on the tick of a KO or of a time over holds the decision until it ends, and one that starts with the winner's pose takes control away once.

### Fixed

- An expression nested a million times stopped the process; past 1000 levels it is an error.

## [2.105.0] - 2026-12-24

### Added

- The Dialogue controller holds the round, as Ikemen GO's fight screen dialogue does: before the first fight call, or at any moment with `force`, until its lines are played, skipped (a) or cancelled (b, c, x, y, z, start). `RoundRunner.Dialogue()` gives the lines to draw and `DialogueHidesBars()` whether the lifebars are hidden. The recorded Kung Fu Man (.zss) mirror goes from 207 to its 1015 frames identical, the Simul one from 207 to 822.
- `RootVarSet` and `RootVarAdd`; a state numbered by a constant of the character (`[Statedef const(name)]`); a ModifyExplod's `remappal` and `palfx.*`.
- The match a host gives a camera to places everything that Ikemen GO places from the screen's edges.

### Changed

- A helper or a projectile whose `postype` is front, back, left, right or none starts at that edge of the screen, or at the stage's origin, not next to its player (Blanka's truck came 14 ticks too early).
- A helper's opponent is the one nearest to the helper, not to its player, in a match of more than two: `P2Dist`, `EnemyNear`, and what it makes with `postype = p2`.
- A side's combo ends when the knocked out fighter reaches state 5150, so that its end is told after a KO as before one.
- A VarSet or VarAdd of a .cns file with both `value` and `var(n)` sets variable 0 to 0 (adds 0) and not `n`; in a .zss file, a `value` with no variable refuses the character, as Ikemen GO.

## [2.104.0] - 2026-12-24

### Fixed

- A hit of type none (`ground.type = none`) takes no life and gives no power, and still counts as a contact, as Ikemen GO. Guarded, it only stops the attacker for the guard's pause: no guard state, no push, no chip. Caught by a HitOverride, guarded or not, it sends the defender to the override's state with its control kept (407, 318 and 324 frames identical to the real program's recordings).
- An explod is placed from where its owner and its opponent stood when its controller ran, not from where they are at the end of the tick.
- An explod whose `removetime` is lowered by ModifyExplod is gone in that tick, one made with `removetime = 0` is never seen, and `bindtime = 0` stops it following in that tick. A bound explod whose helper is gone holds still.
- `NumProj` counts the projectiles the tick ends with.

### Added

- Two recorded matches in the differential suite, compared frame by frame with Ikemen GO: one that ends by KO, through the winner's pose, and a double KO followed by the next round.

## [2.103.0] - 2026-12-24

### Fixed
- A fighter's position adds its velocity in float32, as Ikemen GO does: the camera's quarter-pixel rounding of x no longer differs by 0.25 for a tick at a tie (Baiken at frame 640, the film of Kira). Every samematch digest changes.
- A Helper controller makes its helper at once: the helper counts for NumHelper from then on and its header draws Random before the controllers that follow. A helper in an attack move type acts with the attacking players, before the idle ones. A `StateTypeSet` with `value` and no `statetype` sets the state type. A hit's `p1facing` and `p2facing` turn the fighter at the end of its next action, not at the hit. A helper's header `poweradd` and its power controllers give the player the power. Players and helpers act in one run order (attacking chars, idle players, idle helpers). `ProjHitTime`, `ProjGuardedTime` and `ProjContactTime` with an id of 0 or less read the last contact of any projectile; a projectile's hit makes its target a target of its owner. A ReversalDef's facings are asked for the next action. `MatchState.HelpersMade` and `TeamState.HelpersMade` count the helpers made, which orders them; the power a helper changes joins the team's pool at once; a char that acts after a helper reads it as it now stands; `ProjHitTime` and its siblings read the player's last contact only.

## [2.102.1] - 2026-12-24

### Fixed
- `Version` names the release: 2.102.0 still said 2.101.0, so its own release checks failed and it has no WASM build. Nothing else changes.

## [2.102.0] - 2026-12-24

### Added
- `RoundRunner.NextRound`: the next round of a one-on-one match, each fighter keeping its power (Ikemen GO resets it in round 1 only). `round.ResetRound` keeps the power it is given after round 1 and the WASM `resetRound` carries the session's, where both zeroed it (decision 015 is superseded for later rounds).
- `RoundRunner.InFightAfterStep`, `TeamRunner.InFightAfterStep`, `TickResult.FightTime` and `TeamTickResult.FightTime`: whether a step leaves the clock in the fight, and whether a tick counted as fight time.
- `round.Timings.OverForceWinTime` (`over.forcewintime`, 0 is 900); `HitDefParams.MissOnOverride` and `NumHits`; `HitOverride.ForceAir`, `GuardFlag` and `GuardFlagNot`; `Context.ReceivedHits` and the `ReceivedHits` trigger; `combat.ParseGuardFlag`.
- The differential harness reads `rounds`, `p1life`, `p2life`, `overHitTime` and `overForceWinTime` of `match.json`.

### Fixed
- A HitOverride reads `forceguard` (it makes a guard of any hit it catches), `forceair`, `guardflag` and `guardflag.not`; a HitDef's `missonoverride` makes the hit miss.
- `ReceivedDamage` counts what `LifeAdd`, a fall's damage and `TargetLifeAdd` take; `ReceivedHits` and the combo count add the HitDef's `numhits`, and not for a hit a HitOverride caught.
- A hit of type trip sends a fighter to 5070 and any hit on a fighter lying on the ground to 5080 (the matches of Jojo, Hiryu, Naruto, Sasuke and Felicia change); a ReversalDef gives its reverser its `getpower`.
- The tick after a KO counts on the round timer; a round ended by time, or whose timer reached 0 in the KO's tick, is unchanged.
- `HitCount` adds the HitDef's `numhits`; new `UniqHitCount` (1 per hit) and `GuardCount` (the `numhits` of a guard) triggers. `TargetLifeAdd` without `kill` counts the life it took in `ReceivedDamage`. The winner's inputs are ignored on the tick it enters its win pose.
- A round ends `over.waittime + over.time` ticks after its decision, not `over.wintime` ticks later.

## [2.101.0] - 2026-12-23

### Added
- `LoadActionFighterProgramFS` and `LoadActionFighterProgram`: a host that shows the lifebar's action messages loads Ikemen GO's `data/functions.zss` and `data/action.zss` with its fighters; each `lifebarAction` they run (First attack, Counter hit, Just defended, Danger, Combo...) is reported as a `LifebarAction` event with its side (`side`, 1 or 2) and parameters. A character's own `lifebarAction` is reported the same way. The other loaders load neither file.
- The triggers `FirstAttack`, `MoveCountered`, `HitOverridden`, `ComboCount` and `ReceivedDamage`; `ConsecutiveWins`, `Dizzy` and `GuardBreak` read 0 or false.
- `HitDefParams.ForceStand` and `ForceCrouch`.

### Fixed
- A HitOverride compares its S, C and A with the attacker's state type (a projectile HitDef's own), not with the defender's; one that names a state the character lacks enters it empty; a later hit of the tick does not undo it.
- A crouching fighter a hit knocks out enters 5000; a hit into a custom state gives the previous state of its stance (5000, 5010, 5020, 5070 or 5080); the HitBy and NotHitBy times wait through a hit pause.
- A HitOverride of time 1 written this tick catches the hit of this tick: its slots count down when the fighter next acts, not at the end of its own turn (Blanka at tick 791 of the random inputs). The state it sends the fighter to is entered when the fighter next acts and reads the get-hit state as its previous state (Demitri at tick 1000). Kung Fu Man's blocks last one tick longer.
- A HitDef with `forcestand` (by default when `ground.velocity` has a y component) makes a crouching defender stand before the get-hit state is chosen: it enters 5000, not 5010 (Sasuke at tick 818).
- `lifebarAction` is no longer an unsupported controller: the partner change message of `tag.zss` is reported as an event (the samematch digest of the Tag match changes).

## [2.100.0] - 2026-12-23

### Added
- `FighterProgram.CommonAnimLengths`: the ticks each animation of the common fightfx lasts, given by the host. An explod of the common fightfx with a remove time of -2 now goes when its animation ends, as in Ikemen GO; it stayed for the whole round (the dust of a recovery in the air). Without the lengths nothing changes.

## [2.99.1] - 2026-12-23

### Fixed
- A helper enters its first state knowing who it is: the header reads its own `IsHelper(id)`, its root and parent, the enemy, the camera and the round, and draws `Random` from the match's seed. Two helpers of one state told apart by `IsHelper` were the same: Dark Phoenix had one wing of fire twice instead of two.
- An explod on the screen from its edge (`postype` left, right or none) keeps its row when the ground of the camera changes after it was made: made on the first tick, the bars of Kira's gauge were drawn below the screen.
- A command file the host lists and refuses to open no longer refuses the character (since 2.99.0).

## [2.99.0] - 2026-12-23

### Added
- `pausebuf`: a fighter held by a Pause or a SuperPause still reads its commands, and those done in the last `endcmdbuftime` ticks start when the pause ends, as in Ikemen GO (`PauseEndCmdBufTime`, `SuperEndCmdBufTime` in the state).
- A computer's commands ignore their time limits, and a helper with `keyctrl` reads the computer's jammed keys (`JamAI`), as in Ikemen GO.

### Changed
- A projectile starts from where its thrower stood when the controller ran, not from where it is after its move.
- The walk, the crouch, the jump and the guard of every fighter are prepared, and the widths reset, before any of them acts: the one that acts first reads the other in its new state.
- `TargetState` puts the target in its state at once for the controllers after it. `TargetBind` and `BindToTarget` place the target once the binder has acted and has been kept on the screen, and give it the binder's velocity; a `TargetDrop` or a time of 0 binds nothing.
- `Pos X` is read, and `PosSet`'s x written, from the camera, as in Ikemen GO.
- Of 32 matches recorded in the real program with random inputs, 25 are identical end to end; two computers now play Kung Fu Man's mirror and Konoha against Kung Fu Man alike over 1500 frames.

### Fixed
- A fighter that leaves state 5120 is no longer marked as reversing.
- A command whose `time` is written 0 has no time left after its first step; it took the default time.
- `P2BodyDist X` counts the `player` widths of the `Width` controller.

## [2.98.0] - 2026-12-23

### Added
- The palette remaps in force, as state: `Context.PalRemaps` (and `Explod.PalRemaps` for an explod with `ownpal`) is what Ikemen GO keeps in the fighter's PalFX, in palette numbers and in the order asked: `RemapPal` (with `redirectid`, `source -1`, `dest -1`, both, an invalid number), a helper with `ownpal` and an explod with `ownpal` starting from their maker's, a new round keeping them (`TeamRunner.NextRound`; `resetRound` of the WASM module). New: `evaluator.PalRemap`, `PalRemaps` (`AfterRemapPal`, `AfterForce`), `MaxPalRemaps`, `PalRemapOp`, `ExplodStepRemap`; the WASM `palFX` objects carry `remaps`. The `RemapPal` event is still reported. What depends on the sheet is the host's: see docs/palremap.md.

### Fixed
- Two parameters of an event controller (`EnvColor`, `EnvShake`, `AfterImage`...) that both read `Random` draw in the same order in every run: the order followed a Go map, so two players of a netplay match could part ways.

## [2.97.0] - 2026-12-23

### Added
- The attacker's corner push, as in Ikemen GO: a char whose hit (or guarded hit) lands on a fighter that stands at the screen's edge is pushed back by the HitDef's `ground`, `air`, `down`, `guard` or `airguard` `.cornerpush.veloff` of the fighter's stance, times `.cornerpush.velmul` each tick (a negative multiplier, the default of an Ikemen GO character, is the friction of the fighter hit). The defaults of the five distances and multipliers follow the character's version (`legacy.cornerpushdefaults`). New: `combat.HitDefParams.CornerPush`, `CornerPushVelOff`, `CornerPushVelMul`, `HasCornerPushVelOff`, `HasCornerPushVelMul`; `Context.CornerVelOff`, `CornerVelMul`, `CornerDist`, `CornerMul`; `GetHit.StrikerSlot`, `StrikerSerial`, `ByProjectile`; `physics.StepPushed`; `evaluator.IsAirAttack`.
- The `Width` controller's `player` and `value`, and the `Height` controller, change the size box two fighters are pushed apart by, for the tick (`Context.WidthPlayer`, `HeightPlayer`).
- `round.Timings.OverHitTime` (`over.hittime`, 0 reads the default 10), `round.Clock.NoDamage` and `RoundProgress.NoDamage`, `Context.RoundNoDamage`; `Context.OverKO`.

- Ikemen GO's button jamming for a computer player: `input.AIJam` and `FighterRuntime.JamAI`. A fighter with an `AILevel` and `JamAI` is given the keys of `AiInput.Update` in place of its input, drawn from the match's seed right after its cheated command and before the next fighter's (the real program's order), outside the fight none. `differential.Match.AI` sets the level of a recorded computer.

### Changed
- A fighter still alive loses no life from `over.hittime` ticks after the round is decided until `over.waittime` (Ikemen GO's `roundNoDamage`): a hit still shakes it.
- Power does not change once the round is decided (RoundState 3 and 4): a KO'd fighter hit again no longer gains the power of the hit.
- RoundState 4 waits for a fighter without life to reach state 5150 (`over_ko`), not only for its life to be 0; a round that ends with a fighter still falling lasts longer.
- The corner push follows the facing the attacker has when it hits (`p1facing` turns it afterwards); a hit or guard caught by any HitOverride gives none; `NoCornerPush` is read from the tick the push is applied in. `Width`, `Height` and the screen-edge width are reset only by an action outside the hit pause. `TargetLifeAdd` and the other target operations also respect the no-damage window.
- Two fighters whose `Width` or `Height` of the tick widens their size boxes are pushed apart (Kung Fu Man's 1200, Akane's tick 1028).

## [2.96.0] - 2026-12-23

### Added
- `FighterProgram.CommonAnims` and `Context.CommonAnims`: the animation numbers of the common fightfx the game draws `F` animations from. An `Explod` of an `F` animation outside them is not made, as in Ikemen GO (nil, the default, makes every one). `Opponent.ActiveCommands`, `HelperSpawn.From`, `FromFacing` and `OwnClsnScale`, `Context.ClsnOfMaker` and `ClsnConsts`.

### Changed
- A helper is made where its player stood when its `Helper` controller ran, not where the player is when its tick ends: a helper made by a player that is moving (a jump, a dash) was a step off.
- Every helper whose hit boxes touch the enemy in a tick hits it in that tick, their damage adding up, not one a tick.
- A helper's hit boxes are scaled by its player's `size.xscale` and `size.yscale`, as in Ikemen GO, unless its `Helper` writes `ownclsnscale`; its own `size.*` only draws it. A helper with `size.xscale = .3` reached too short.
- An animation steps when the tick ends, once every fighter has acted: the enemy and the helpers that act after a fighter read its animation element as the fighter did.
- A fighter whose hit takes its whole life falls, with its HitDef's `fall.animtype`, and its knock-back gets the KO velocities of its constants (`velocity.*.gethit.ko.*`), unless it asserts `nokofall` or `nokovelocity`.
- `command = "name"` read through a redirection (`root,command`, `p2,command`) reads the commands of that fighter: it read false, so a keyctrl helper never saw its player's keys (Kira, Akane).
- A helper's `ParentVarSet` and `ParentVarAdd` take effect at once for the helper's own reads of `parent` and `root`.
- `RoundState` and the round clock read the same through a redirection: `root,RoundState = 2` in a helper read 0.
- A target bound by `TargetBind` takes the velocity of its binder once the binder has acted, unless the state it was sent into in that tick writes `velset`.
- A state a `TargetState` or a HitOverride sends a fighter into starts its animation at time 0 at the fighter's next action; a guard that takes the whole life gets the KO velocities as a hit does; a second hit of a tick sees the fighter as it was when the tick began (`hitflag` `-` and `F`) and a fighter thrown in the tick takes no other hit; `GetHitVar(damage)` adds up the tick's hits.
- A helper whose parent helper is gone has no parent: its `ParentVarSet` writes nothing. Helpers read the round clock; a helper of postype `p2` is placed from where the enemy stood when its controller ran.
- A HitDef's `kill = 0` leaves one life (`combat.HitDefParams.Kill`). An `Explod` of an animation the character lacks is not made.
- A computer player (`AILevel` above 0) is given a command as in Ikemen GO: the engine draws it each tick of the fight from the match's random numbers, and it reads true (`command = "x"`, `!=`, through a redirection, in `.zss`) for one tick when it has several steps or keys, or for the fighter's keyctrl helpers, unless `noaicheat`. `Context.CheatCommand`, `input.Cheatable`, `input.DistinctNames`. A human is unchanged.
- Every command is updated before any fighter acts, so `p2,command` is of the same tick; a player reads its helpers as the tick's animation step left them.

### Fixed
- A trace recorded from Ikemen GO keeps the first dump of a tick that the KO slow motion repeats (`differential.ParseStdout`).
- Conditions of real characters that were refused, and stopped the match when they ran, are read as Ikemen GO reads them: `TimeMod = 12,[3,5]`, `AnimElem = 2 [0,66]`, `AnimElem = 1, < = 80`, `AnimElem = 5>=,1`, `AnimElem = 7,=>0`, `HitVel X` and `Y`, `command >= "x"`, `GetHitVar(recovertime)`; a `TargetBind`'s `value`, which it does not have, is not read; `SuperPause`'s `anim = F 30` is the common animation 30.

## [2.95.0] - 2026-12-23

### Added
- What a consumer needs to draw effects in their colours and order: on `Explod`, `OwnPal`, `PalFX`, `RemapPal`, `PalFXOwner`, `LayerNo` and `Under`; on `Projectile`, `SprPriority` and `LayerNo`; on `Helper`, `OwnPal`, `RemapPal` and `PalFXOwner`; on `Context`, `PalFX` (a fighter's own PalFX, `evaluator.PalFX`, with `Active()` and an `Age`) and `LayerNo`. In the web build, `layerNo`, `under`, `ownPal`, `remapPal`, `palFXOwner` and `palFX` on explods, `serial`, `ownPal`, `remapPal`, `palFXOwner` and `palFX` on helpers, `sprPriority` and `layerNo` on projectiles, and `palFX` for each player.
- `Context.QueueExplod`, `QueueExplodRemoval`, `QueueExplodModification` and `HasExplod`, which `Explod`, `RemoveExplod` and `ModifyExplod` write through.

### Changed
- `Explod`, `ModifyExplod` and `RemoveExplod` take effect in the order they run, across the states of a tick, and `NumExplod` counts what the fighter has at that point of the tick, as in Ikemen GO: Saiki's gauge, removed, made again and scaled in one tick, keeps its scale, and Amaterasu's `ModifyExplod` with `NumExplod(6915) > 0` reaches the explod made just before it.
- An explod made by a helper in the tick it destroys itself stays, unless `DestroySelf` has `removeexplods`, as in Ikemen GO.
- The SuperPause's effect has no id, so `NumExplod`, `RemoveExplod` and `ModifyExplod` leave it alone; it is on layer 1 with its own palette. `ModifyExplod` changes `anim` only for an Ikemen GO character and cannot unflip an upside-down explod of a MUGEN one; its relative `removetime` and `bindtime` count from 0 on an explod made in the same tick. A common fightfx explod has no remap.
- An explod with `ontop` has a `SprPriority` of 0 and a `PalFX` controller of a helper without `ownpal` is ignored, as in Ikemen GO.

## [2.94.0] - 2026-12-23

### Changed
- A command whose file gives it no time can be made over 15 ticks, as in Ikemen GO, instead of one: some special moves were almost impossible.

### Fixed
- A character that speeds its animations up (`ChangeAnim` with `elem`) no longer misses what it does on a given element of them: hits, sounds, effects, projectiles. 247 of 470 characters of the real collection do this; Ranko threw none of her projectiles.
- A move asked for during the freeze of a hit comes out when the freeze ends.
- The random numbers go on where they were after a SuperPause, and a fighter that gets up can still shorten it.
- Speeds are rounded as Ikemen GO rounds them (32 bits).
- A part of a command that writes several keys without a `+` is read as its first key.
- A comma with nothing after it in an old `AnimElem = 3,` is accepted: it stopped the match of Zangief (CVS2).

## [2.93.0] - 2026-12-22

### Added
- What a consumer needs to draw a projectile, a helper and a hit spark at their size: `DrawScale` on `Projectile` and `Context`, `sparkscale` on the spark's event, `drawScale` in the web build. 101 characters of the real collection scale their projectiles, 333 their helpers.

### Fixed
- A helper made with a size of its own (`size.xscale`, `size.ground.front` and the others) hits, is hit and is pushed at that size.
- `random` in Explod, ModifyExplod and GameMakeAnim moves the effect, by the numbers Ikemen GO draws. The event of GameMakeAnim carries the offset (`randomoffset`).

## [2.92.0] - 2026-12-22

### Changed
- Every number an expression computes is rounded as Ikemen GO rounds it (32 bits): a speed or a distance a hair off used to change a match after a while.

### Fixed
- A move written twice in a character's commands, for the press and for the release of a button, comes out once.
- A fighter held in the corner no longer gives way when it is pushed: the other one takes the whole push.
- The fighter that acts second reads the first one already stopped by the edge of the screen.
- `GameTime` is 0 on the first tick: effects timed on it start on the right tick.
- For characters written before Mugen 1.0, a distance that is a whole number is no longer cut to the one below.

## [2.91.0] - 2026-12-22

### Added
- A button pressed during the intros skips them, as in Ikemen GO: the fighters go back to their start place and the round is called. A character can forbid it (`roundnotskip`).
- The request of the web build carries a character's `mugenversion` and `ikemenversion`.

### Changed
- Characters written before Mugen 1.0 follow the rules Ikemen GO keeps for them: distances to the opponent are whole numbers, an attacker freezes one tick less on a hit, and a command made during that freeze or of held directions only is kept as long as there.
- A program built without a `mugenversion` follows Mugen 1.0's rules.

### Fixed
- A fighter that moves during its intro starts the fight at its place.
- A fighter thrown or flying toward the edge of the screen stops where Ikemen GO stops it, and the camera and its bound helpers follow it from there.
- A fighter hit from behind plays the right reaction: high and low are swapped.
- After a counter by an old character both fighters freeze as long as in Ikemen GO.

## [2.90.0] - 2026-12-22

### Added
- A character made for another screen size (`localcoord`) fights at its real size: distances, pushing, hits, guard, throws, helpers, projectiles and effects follow Ikemen GO between two fighters of different sizes. 19 characters of the real collection are concerned, most of them from King of Fighters XIII. How to draw them: docs/localcoord.md.
- The air jump: a character that has one jumps again in the air.
- A fighter lying down gets up sooner when its player presses a key.
- `TickConfig.FollowCamera`: the screen's edges are asked for once the fighters have moved, as Ikemen GO does; `Screen` alone still works.

### Changed
- The fighters act in Ikemen GO's order, the attacking ones first, instead of player 1 always first: a throw by player 2 holds its victim.
- When two hits land on the same tick, the one with the higher priority wins, as in Ikemen GO.

### Fixed
- The scale of a character (`size.xscale`, `size.yscale`) counts for the boxes that hit and are hit, its projectiles' included: Felicia's, Rock Lee's and others' were too large.
- A projectile whose damage is a calculation hurts: it took no life.
- The damage of a hit is forgotten once taken: a character that reads it took it off again at every tick.
- A move asked for on the tick a fighter gets out of a hit comes out on that tick.
- A thrown fighter starts its flight from where it is held.
- A counter (`ReversalDef`) changes both fighters' states on the next tick and counts as a contact.
- A fighter turns toward an opponent that passes behind it on the tick after, as in Ikemen GO.
- A helper that holds the round's intro (`AssertSpecial intro`) is waited for.
- The boxes of an animation changed during a tick count on that tick.
- `$` directions in commands count from the last change of any direction: Kung Fu Man's blocking works as in Ikemen GO.

## [2.89.0] - 2026-12-22

### Changed
- A character is refused when it loads for the faults Ikemen GO refuses it for, with the same message: a missing or misspelt parameter in 22 kinds of controllers (state changes, variables, speed, position, life, power, control, width and others), `! =` written with a space, and a faulty trigger whose lower-numbered ones are there. In the real collection this refuses four more characters, which Ikemen GO refuses too: Etna, Tifa (Tifa-original), Eri Hasumi and Yui Kutuna.
- Controllers and their triggers are read once, when the character loads, instead of on first use during the match.

### Fixed
- A blank optional parameter is ignored, as in Ikemen GO, instead of failing the tick.
- A trigger read after a faulty one keeps its place, as in Ikemen GO.
- Tokinomiya Kamui and Zenia Valov set the variables whose number is a calculation (character v0.33.0).

## [2.88.0] - 2026-12-22

### Added
- The caller can give the match its camera (`TickConfig.Camera`: position, zoom, ground level): `CameraPos`, `CameraZoom`, `ScreenPos`, `GameWidth` and `GameHeight` follow it. Without one, everything reads as before.
- `FrontEdge`, `BackEdge`, `TopEdge` and `BottomEdge` are known triggers.
- `Context.InterPos` is where Ikemen GO's camera sees a fighter: a tick behind when it has just been pushed.
- `Explod.Space` says whether an explod is fixed to the screen or stands on the stage (the `space` parameter is read), and `Explod.PlacedAt` where to draw it with a camera.

### Changed
- `Explod.Facing` is the final direction for every explod: one placed from an edge of the screen no longer turns with its owner.

### Fixed
- Explods follow Ikemen GO: one attached to a fighter stays on its side when the fighter turns, and follows it as it is pushed; `ModifyExplod` sets the direction instead of flipping it each time, and moves the explod when it gives a `postype`; one placed `back` of a fighter facing left is on the right side; its speed no longer reverses with its drawing.
- `FrontEdgeDist`, `BackEdgeDist` and their body variants are whole numbers, as in Ikemen GO.
- `Version` names the released version again: it had stayed at 2.85.2.

## [2.87.0] - 2026-12-22

### Added
- A player has at most 256 projectiles, its helpers' included, as in Ikemen GO; further ones are skipped, with one warning a tick.

### Changed
- A match step is faster: three real characters measured take 15 to 40 % less time.
- `statemachine.ControllerHandler` takes a pointer to the fighter's context and updates it in place (decision 041): a caller that registers its own controllers must follow.

### Fixed
- A projectile counts in `NumProj` and `NumProjID` as soon as it is thrown, read by the player, its helpers or another fighter, and no longer counts once it has hit or been removed. Felicia, who throws one only when she has none, threw thousands a second and was too slow to play.

## [2.86.0] - 2026-12-22

### Added
- A character Ikemen GO refuses because an expression does not compile is refused when it loads, with the state and the expression, instead of stopping the match with an error. `LoadFighterProgramUnrefused` still loads it, for tools.

### Changed
- State headers follow Ikemen GO's rule (character v0.31.0): the lines under a `[State ...]` line that does not end with `]` are skipped, so 98 real characters no longer run controllers Ikemen GO ignores.

### Fixed
- Trunks SSJ1, ROBO-KY MK-II, Saiki, Emma Frost and Etna no longer stop the match with an error: `AnimElem` written without its `=`, an empty `Width` value and a list ending with a comma are read as Ikemen GO reads them.
- `Width`'s `value` parameter also moves the fighter's edges, so `FrontEdgeBodyDist` and `BackEdgeBodyDist` give Ikemen GO's distance.
- Full-width and no-break spaces inside an expression, and map names written outside ASCII, are read.

## [2.85.2] - 2026-12-22

### Fixed
- A character no longer flies away for ever after a back hop: the old-style triggers written without their comma, such as `AnimElem = 2 > 0`, are read as Ikemen GO reads them (`AnimElem = 2, > 0`); the same goes for `TimeMod`, `ProjHit`, `ProjGuarded` and `ProjContact`.
- A helper's `Target` controllers (`TargetState`, `TargetLifeAdd`...) act on the enemy it hit, so a victim thrown by a helper no longer stays frozen, and a helper whose first state says `ctrl = 0` starts without control.
- A round always ends: a fighter that never comes to rest holds the winner's pose for 900 ticks at most, as in Ikemen GO.
- The winner keeps its win pose: every player loses its control as the round's last phase begins, as in Ikemen GO.

## [2.85.1] - 2026-12-22

### Fixed
- The release carries the WebAssembly module again: v2.85.0 was published without it, its own check still expecting a KO on the tick of the hit. The engine itself is unchanged.

## [2.85.0] - 2026-12-22

### Added
- A hit gives its attacker and its defender the power Ikemen GO gives them (`getpower`, `givepower`, and their defaults from the damage), half of it on guard.
- HitOverride reads `forceguard`; an overridden attack that would have been guarded is a hit without it, as in Ikemen GO.

### Changed
- A one-on-one match follows Ikemen GO past the round intro: the recorded Kung Fu Man mirror is identical on all of its 1015 frames, up from 234. What changes in a fight:
  - holding back while an attack is in reach starts the guard at once instead of walking back, for attacks of helpers and projectiles too, and the end of a guard still blocks;
  - a hit fighter loses its life and enters its get-hit state on its next action, its own shake no longer freezes its state, and a KO is decided a tick later;
  - a hit landing during a super pause or a pause acts on its victim at once; two guarded hits that together kill knock the fighter down;
  - in a trade, neither fighter keeps a hit pause; a MUGEN character's hits stun one tick more, and it turns toward an opponent behind it when it changes state with control;
  - a command stays active for its buffer time exactly, one tick less than before, which stops moves nobody asked for (a crouching punch on down and punch pressed together);
  - in a team match, a throw runs the thrower's own states even when its partner stands closer, and a thrown fighter hit by someone else returns to its own states.
- `InGuardDist` is a flag set by the hit detection of the tick before, as in Ikemen GO. For Go users: `evaluator.Context.InGuardDist` replaces the function `evaluator.InGuardDist` and `Opponent.GuardDist`, and `Context.AnimFrozen` is gone.

## [2.84.2] - 2026-12-13

### Fixed
- MapSet and MapAdd now run when the map is named in the parameter itself, as Ikemen GO allows: `map(score) = 3` in a .cns, and `map = map(score) := 3` in a .cns or `mapSet{map: map(score) := 3}` in a .zss. They used to stop the match with "needs a map name". Two map(...) parameters in one controller, or an empty name, are refused as Ikemen GO refuses them; an indexed map (`map(score, 2)`, or an `index` parameter) is still not supported and now reports so instead of setting the plain map.

## [2.84.1] - 2026-12-11

### Fixed
- A .cns SuperPause whose `movetime`, `pausebg` or `endcmdbuftime` is a value Ikemen GO's compiler rejects (a syntax error, a name Ikemen GO does not know, or a bare `StateType`-like trigger without its comparison) runs with that parameter's default and the warning "<name> = <value>, ignored", as Ikemen GO's paramValueLoose does; an empty value is ignored silently; a .zss SuperPause still fails on it, as Ikemen GO. A value Ikemen GO accepts but the engine cannot run yet stays an error and is still reported by `UnknownTriggers`. `pausebg` and `endcmdbuftime`, not applied yet, are never evaluated, so they cannot stop a match.

## [2.84.0] - 2026-12-10

### Changed
- Command modifiers `~` (release, with charge time such as `~30$B, F, a`) and `>` (strict step) now match as in Ikemen GO, and a repeated direction (`F, F`) needs a release between the taps. Completed steps of a command are tracked independently, so a first step that matches again no longer loses the progress of the move.

## [2.83.0] - 2026-12-06

### Changed
- The round flow ticks as in Ikemen GO: the round clock steps before the fighters, the intro holds for `callfight.time` ticks at `ctrl.time` while the round call plays, and `round.DefaultTimings` follow the nightly's `data/fight.def` (ctrl.time 50, over.time 300, new `CallTime` 60). The kfm mirror now matches Ikemen GO's trace for its first 234 ticks, up from 95.

## [2.82.0] - 2026-12-03

### Added
- Team matches as in Ikemen GO: Simul and Tag teams of up to four fighters a side, and Turns teams where the next fighter enters after a KO with the outgoing fighter's power. A side loses when all its fighters are down; a timeout compares the teams' average life. Teammates share their power, do not push or hit each other unless the move says so, and Tag partners switch in and out with Ikemen GO's own tag script. Every team trigger, redirection and controller Ikemen GO has works, and the comparison with Ikemen GO now also plays a Simul and a Tag match.

### Changed
- A character written in the MUGEN format now also runs the shared negative states of Ikemen GO's common script files, as Ikemen GO does.

## [2.81.0] - 2026-12-01

### Added
- A program running its own match (the game) can write its fighters' state in Ikemen GO's trace format, to compare it with the same Ikemen GO recordings.

## [2.80.0] - 2026-12-01

### Added
- The round runner keeps each tick's result (sounds, events) for the caller, and reports which side failed to start.

## [2.79.0] - 2026-12-01

### Added
- Two Kung Fu Man matches recorded in Ikemen GO (the `.cns` and the `.zss` version, both players scripted, fixed seed) are replayed through the engine and compared frame by frame. Each run reports how many frames match Ikemen GO before the first difference and over the whole match, and that first difference with both values. CI fails when either figure changes without being recorded. A tool records new reference matches from an Ikemen GO nightly build.
- Library users can drive a round the way a match does (intro, fight start, poses, round end) through one round runner, with the engine's default combo window.

## [2.78.0] - 2026-11-30

### Added
- The unmodified MUGEN 1.1 `common1.cns` and Ikemen GO `common1.cns.zss` are checked state by state: every controller and trigger they use is supported, and Kung Fu Man stands, walks, jumps, guards, gets hit, falls, lies down and gets up with each of them.
- Library users can ask whether the engine acts on a controller type and which unknown triggers or unparsable expressions a controller's triggers and parameters hold.

### Fixed
- The conformance report checks every parameter Ikemen GO reads as an expression, HitDef included, not only a few of them, and counts a parameter that does not parse; a controller with such a parameter is switched off instead of stopping the run. Misspelt keys, which Ikemen GO ignores, and keyword values (`attr`, `statetype`, `F60`...) are not reported.
- `CameraPos`, `ScreenPos`, `ParentDist` and `RootDist` are no longer reported as unknown triggers.

## [2.77.15] - 2026-11-25

### Fixed
- A ModifyExplod evaluates its `id` once: an `id` reading `Random` draws one number, as Ikemen GO, not two.
- An explod or projectile animation whose forever frame (-1) is not the last one ends after the frames that follow it, as Ikemen GO's total time; it used to never end.
- A state, command or constants file that exists but cannot be read (a permission error, a folder that cannot be listed) fails the load with that error instead of being reported missing.
- `ignorehitpause` and `persistent` read their number as Ikemen GO's Atoi, saturating past the int32 range.
- The conformance tool starts both fighters in side order, so the error it reports is always the same one.

## [2.77.14] - 2026-11-25

### Fixed
- A list parameter that does not evaluate (`pos`, `velocity`, `accel`, `offset`, `scale`, `alpha`, `edge`, `movecamera`, `keyctrl`, `range`, AttackDist's `x`) or a SuperPause `anim` that does not evaluate fails with an error naming the controller and the parameter, like every other parameter, instead of a bare "unexpected end of expression".

## [2.77.13] - 2026-11-25

### Fixed
- Doc comments say what the engine does: the guard, helpers, custom states, MoveGuarded / MoveReversed, projectile hit pause, paused explods and the round's wait for settled fighters are no longer described as missing; the kept HitDef is the last one that ran; misplaced doc comments sit on their own declarations again.

## [2.77.12] - 2026-11-25

### Fixed
- Nothing suggests any more that a gravity setting has an effect: a fighter falls by its own `movement.yaccel`, as Ikemen GO. The WASM `newMatch` ignores a `gravity` key (no longer stored in the session), the conformance tool no longer sets one, and `TickConfig.Gravity` is documented as a compatibility field Tick ignores.

## [2.77.11] - 2026-11-24

### Fixed
- The conformance tool reads the `value` of `HitBy` / `NotHitBy` as an attribute list, as the engine does: common1.cns's `NotHitBy value = SCA` is no longer reported as an unknown trigger `sca`, nor neutralized in the run.

## [2.77.10] - 2026-11-24

### Fixed
- A fighter's defence grows by its `fall.defence_up` each time it lands in a combo (bounce or trip), and a SuperPause raises the defence of an opponent already being hit by `p2defmul` (1.5 by default, `super.targetdefencemul`), until it is out of the hit, as Ikemen GO: hits and LifeAdd after a knockdown or during a super were too strong.

## [2.77.9] - 2026-11-24

### Fixed
- A HitDef's `p1stateno` takes the attacker's control and changes its state number at the hit, but enters the state (its anim, velset, hitcountpersist…) once the hit pause is over, as Ikemen GO: the attacker keeps its animation during the pause and its hit count reads 1 until then.
- A projectile freezes for `guard.pausetime` when guarded, and a WinMUGEN character's projectile one tick less, as Ikemen GO.

## [2.77.8] - 2026-11-23

### Fixed
- The WASM module records a round's result once: a host that ticks on to show the KO before `resetRound` no longer gives the winner one round win per tick, which ended a best-of-3 after a single KO.

## [2.77.7] - 2026-11-23

### Fixed
- A HitDef's `guard.pausetime` with a single value no longer cancels the defender's guard shake: the missing second value keeps `pausetime`'s, as in Ikemen GO.
- LifeAdd is divided by the fighter's defence (`[Data] defence` and DefenceMulSet) unless `absolute = 1`, a loss of less than 1 counting 1, and a MUGEN character's healing is always absolute, as Ikemen GO does.

### Added
- `evaluator.Context.FinalDefence()`, the fighter's defence as hits and LifeAdd divide by it.

## [2.77.6] - 2026-11-23

### Fixed
- P2's helpers and explods see P1 where P2's Target controllers put it this tick: a `postype = p2` explod or helper made by P2 during a TargetBind throw is placed from P1's bound position, not from where P1 stood before the bind.

## [2.77.5] - 2026-11-23

### Fixed
- After a ChangeAnim2, `AnimTime`, `AnimElem`, `AnimElemTime`, `AnimElemNo` and `AnimExist` read the opponent's animation in the same state run, not only from the next tick, and `SelfAnimExist` keeps reading the character's own animations, as Ikemen GO does.

### Added
- `evaluator.Context.OpponentAnims` and `ShownAnims()`: the opponent's animation table and the one the current animation comes from.

## [2.77.4] - 2026-11-23

### Fixed
- A helper's hit acts on the helper, as in Ikemen GO: its HitDef's `p1stateno` and `p1facing` and its hit count are the helper's, no longer the player's.
- A projectile's hit no longer turns its owner (`p1facing`) nor adds to the owner's hit count, and knocks the defender along the projectile's facing rather than the owner's.

## [2.77.3] - 2026-11-23

### Fixed
- PowerAdd and a Statedef's `poweradd` cap power at the character's own `[Data] power`, as PowerSet, SuperPause and the `PowerMax` trigger already did: a 1000-power character no longer overfills, a 5000-power one no longer stops at 3000.

### Added
- `evaluator.Context.PowerMax()`, the fighter's power cap.

## [2.77.2] - 2026-11-22

### Fixed
- What a landed hit does to the fighters now lasts past the tick it lands in: the turn of `p1facing` / `p2facing`, and the facing and velocity set by the state the hit sends a fighter into (`facep2`, `velset`), were lost on the next tick.
- Two guarded strikes in one tick (a hit, then a projectile or a helper's hit) judge the guard on the defender's life after the first one, as Ikemen GO does: a chip that would kill is no longer guarded, and life no longer goes below 0.

## [2.77.1] - 2026-11-21

### Fixed
- The WASM smoke harness matches the engine again (its HitDef gets an attr, its controllers run on the state's second tick, animTime as Ikemen GO steps it), and the release workflow runs it after building the WASM module.

## [2.77.0] - 2026-11-21

### Fixed
- The engine's own state changes (walk, crouch, jump, brake, guard, landing, get-hit) into a state the character lacks enter it empty with a warning, as Ikemen GO does, instead of leaving the fighter where it was.

## [2.76.0] - 2026-11-21

### Fixed
- A ChangeState to a negative state warns and goes to state 0, as Ikemen GO.

## [2.75.0] - 2026-11-21

### Fixed
- A "$" command step holds its directions whatever else is held, as Ikemen GO: `/$F` (holdfwd) now holds on up-forward and down-forward, so a diagonal jump goes forward instead of straight up. E2E: the reference kfm jumps over its opponent and both end facing each other.

## [2.74.0] - 2026-11-21

### Added
- Offset (the fighter's drawing offset for the tick, `Context.DrawOffset`) and ExplodBindTime (a ModifyExplod of the bindtime alone), as Ikemen GO.

## [2.73.0] - 2026-11-21

### Added
- StopSnd, EnvColor, BGPalFX, AllPalFX and VictoryQuote are reported as controller events with their parameters, for the game to stop sounds, fill the screen and tint the stage or everything.

## [2.72.0] - 2026-11-21

### Added
- Triggers `TicksPerSecond` (60) and `GetHitVar(fall.time)`.

### Fixed
- An attr is read as Ikemen GO reads a CNS attr: a word counts by its first two letters and a longer one ends the attr, an unknown word or a non-letter ends it with what was read, instead of failing the character (Ronald's "SCA,NASAHANPSPHPNTSTHT" is SCA, NA).

## [2.71.0] - 2026-11-21

### Added
- AngleSet, AngleAdd, AngleMul and AngleDraw: the fighter's drawing angle, and for the tick it runs AngleDraw draws it rotated and scaled (`Context.Angle`, `AngleDraw`, `AngleDrawScale`), as Ikemen GO. E2E: the corpus Ryu (SVC)'s Raikou effect is drawn at half size.

## [2.70.0] - 2026-11-21

### Added
- BindToParent and BindToRoot: a helper stands at its parent (or root) plus pos, x toward its facing, facing its way or away when asked, for time ticks (1; -1 for ever), as Ikemen GO's bindToPlayer. E2E: the corpus Ryu (SVC)'s Raikou effect helper follows him.

## [2.69.0] - 2026-11-21

### Added
- ParentVarSet and ParentVarAdd: a helper's writes, in VarSet's forms, land in its parent's variables (the player, or the helper that spawned it) after its tick; a player running one does nothing, as Ikemen GO. E2E: the corpus Ryu (SVC)'s configuration helper sets his settings. These two are the most used controllers the corpus had unsupported.

## [2.68.0] - 2026-11-21

### Added
- Controllers VarRandom (RandI on the match's shared seed, overflow vars included), PowerSet, AttackMulSet (multiplies the damage dealt), MoveHitReset, HitAdd (adds to the hit count and the target's combo: the corpus Blanka's bites now count) and AttackDist (the HitDef's guard.dist x), as Ikemen GO runs them.

## [2.67.0] - 2026-11-21

### Added
- The Trans controller: the fighter is drawn with its trans type and alpha for the tick (`Context.Trans`, `Context.TransAlpha`), as Ikemen GO resets it each unfrozen tick. E2E: the corpus Ranma's state 6011.

## [2.66.0] - 2026-11-21

### Added
- An explod's `trans` and `alpha` (Explod and ModifyExplod), read as Ikemen GO's paramTrans does: the type, lower-cased, with its default alpha unless `alpha` gives one; a blank or unknown type is ignored (`Explod.Trans`, `Explod.Alpha`).

## [2.65.0] - 2026-11-21

### Added
- `GetHit.Attr`, the attr of the HitDef that hit the fighter (Ikemen GO ghv.attr), and `evaluator.IsHyper` / `IsSpecial` / `IsThrow`, Ikemen GO's masks that pick a round's win type.

## [2.64.0] - 2026-11-21

### Added
- Multi-hit projectiles, as Ikemen GO plays them: a projectile lands its projhits hits, freezing for its HitDef pausetime after each and unable to hit for its projmisstime, before becoming a hit projectile; with projremove 0 it stays active out of hits.

## [2.63.0] - 2026-11-21

### Added
- Projectiles trade hits with the other player's, as Ikemen GO does: when their hurt boxes touch, each loses a projpriority point while it has more than the other, else one of its projhits; out of hits it is cancelled, plays its projcancelanim (projremanim by default) and its owner's `ProjCancelTime` counts from it. E2E: two corpus Seiyas' projectiles cancel each other.

## [2.62.0] - 2026-11-21

### Added
- Trigger `ReversalDefAttr = attr` (Ikemen GO), also redirected: the armed ReversalDef's attr (Akiha TL).

## [2.61.1] - 2026-11-21

### Fixed
- character v0.23.1 (sff v0.10.0): `Copy Action` in `.air` files, and sprites with truncated PCX data load as in Ikemen GO.

## [2.61.0] - 2026-11-21

### Added
- Triggers `ProjCancelTime(id)` (-1: projectiles do not cancel each other yet) and `InCustomState` (also redirected).

### Fixed
- Characters keep playing where Ikemen GO only warns, as the corpus showed:
  - a division or modulo by 0 is undefined (read 0) instead of an error (Aino);
  - `ignorehitpause` is read as a leading integer, as Ikemen GO does, not evaluated: an empty one is 0 (Balrog CVS2);
  - an old projectile trigger with a non-numeric suffix is projectile 0, and the tokens before its `=` are skipped (Sagat CVS2 `projguardede=1`, Robert XIII `projhitid[3001] = 1`);
  - a name trigger skips the tokens before its `=` (Shion `P2Name! = "millia"`);
  - a VarSet with a value but no variable does nothing (Hulk).

## [2.60.0] - 2026-11-21

### Added
- ScreenBound, as Ikemen GO runs it: `value` (false when not given) lets a fighter past the screen edges for the tick, `movecamera` (x, y; false when not given) tells whether the camera follows it; both are back on at the next unfrozen tick (`Context.ScreenBound`, `Context.MoveCamera`). E2E: kfm's Fast Kung Fu Palm stops the camera following the thrown kfm near a screen edge.

## [2.59.0] - 2026-11-21

### Added
- AfterImage and AfterImageTime are reported as controller events with their parameters, for the game to draw the trail.

## [2.58.0] - 2026-11-21

### Fixed
- A `!` after a value negates it in a CNS trigger, as Ikemen GO reads it (expPostNot): `HitShakeOver!`, `Time = 0 && fvar(8)!` (Cody CVS and 13 other corpus characters) no longer fail the character.

## [2.57.0] - 2026-11-21

### Fixed
- A state or move type trigger takes its `= letter` before any other operator, as Ikemen GO compiles it: `p2movetype=a+2*p2movetype=h` (Aya) adds two comparisons instead of failing the character.
- A VarSet or VarAdd naming more than one variable sets one, as Ikemen GO does in a CNS file (it warns): the v / fv / sysv / sysfv form with a value wins, the last of those keys first, over a `var(N)` key (Ryo XIII).

## [2.56.0] - 2026-11-21

### Added
- BindToTarget, as Ikemen GO runs it: the fighter moves onto its target plus pos (x toward the target's facing, from its Head or Mid when the third value asks) and binds the target for time. E2E: the corpus Blanka (SFA) holds himself on a real kfm's head through his throw.

### Fixed
- `!MoveType = H` (and the other type triggers) negates the whole comparison, as Ikemen GO reads it, instead of failing the character.
- In a CNS trigger, AnimElem, TimeMod and the old projectile triggers take `>=`, `<=` or `!=` before their number as `=`, as Ikemen GO does (checkEquality with ignoreMostErrors), instead of failing the character.
- Characters whose `.air` Clsn lines Ikemen GO reads leniently load (character v0.22.0).

## [2.55.0] - 2026-11-21

### Added
- An explod's scale (Explod and ModifyExplod `scale`, 1,1 by default) rides on `Explod.Scale` for the game to draw.

## [2.54.0] - 2026-11-21

### Added
- ModifyExplod, as Ikemen GO runs it: the fighter's explods of that id (all without one) take its postype, pos, vel, accel, facing, vfacing, bindtime, removetime, sprpriority, ontop, removeongethit, anim and pause movement; a MUGEN character changes pos, vel, accel and facing only along with a postype, an Ikemen GO character's bindtime and removetime count from the explod's age.

## [2.53.0] - 2026-11-21

### Added
- `round.Clock.Intro`, Ikemen GO's `sys.intro`, for a lifebar's round, fight and KO calls.

## [2.52.0] - 2026-11-21

### Added
- Pause and SuperPause, as Ikemen GO plays them: the pause starts on the next tick for its time and freezes every fighter, helper, projectile and explod without move time (the pauser's movetime, a helper's or an explod's pausemovetime / supermovetime); the round timer stops. A SuperPause also darkens the screen (`MatchState.SuperTime`, `SuperDarken`), adds its poweradd, shows its effect (common fightfx 100 by default) and makes the pauser unhittable for its time.

### Changed
- A fighter's runtime after its tick is the one it came in with, updated, so a field added to it can no longer be dropped by a tick.

## [2.51.0] - 2026-11-21

### Added
- HitOverride, as Ikemen GO plays it: a hit matching one of its eight slots sends the fighter to the slot's own state instead of its get-hit state (or keeps it where it is with keepstate), the damage still taken, p2stateno ignored; the slots last their time.
- ReversalDef: a fighter's armed reversal beats the opponent's HitDef it reverses when their attack boxes meet: the attack is spent and counts as reversed (`MoveReversed`), the reverser gets its pause time, spark and hit sound, enters p1stateno and sends the attacker to p2stateno in its own states. The real kfm's counter (state 1300) reverses a punch end to end.

## [2.50.0] - 2026-11-21

### Added
- Throws, as Ikemen GO plays them: a HitDef's `p1stateno` sends the attacker into its state and `p2stateno` the defender into the attacker's state (a custom state, running the thrower's states with its own -2 only), `p1facing` / `p2facing` turn them; `TargetBind`, `TargetFacing`, `TargetState`, `TargetLifeAdd`, `TargetPowerAdd`, `TargetVelSet`, `TargetVelAdd` and `TargetDrop` act on the target; `ChangeAnim2` shows the thrower's animation; `SelfState` brings the fighter back to its own states and animations; `GetHitVar(isbound)`. The real kfm throws kfm end to end. The WASM `animations` entries gain `fromOpponent`.

## [2.49.0] - 2026-11-21

### Added
- HitDef `hitflag` as Ikemen GO reads it (MAF by default): a HitDef hits a standing, crouching, airborne or lying fighter only with H, L, A or D, a falling one only with F, and `-` / `+` keep it to fighters not hit / being hit. An attack used to hit any stance.
- A HitDef's `sparkno` / `guard.sparkno` written as an expression after its S or F prefix (`S8210+(random%8)`) is evaluated when the HitDef runs.

## [2.48.0] - 2026-11-21

### Added
- `ScreenWidth`, `ScreenHeight`; a type comparison behind a redirection (`root,p2movetype = H`), the root, parent or helpers facing the same opponent.

### Fixed
- Parameters holding several expressions are split as Ikemen GO reads them, so a comma inside a call, a redirection or an interval no longer breaks Helper and Projectile positions, Width edges, visual events, sparkxy, hit sounds and guard.dist (`pos = Ceil(enemy,Const(size.ground.front)+var(38)), ...`).
- A malformed `HitDefAttr = ,AT` reads false and `ProjHit(1201)` reads 0, as Ikemen GO tolerates them in CNS, instead of stopping the match.

## [2.47.0] - 2026-11-21

### Added
- `playerid(id),` and `player(n),` redirections (the fighter itself or its opponent).
- Variables past the fixed slots (`var(60)`, `fvar(40)`...), as Ikemen GO keeps them in maps: 0 until set; a negative index reads 0 and stores nothing.

### Fixed
- Two `[Command]` blocks sharing a name are alternatives with their own progress: either activates the name, and a shorter one no longer crashes the engine (backlog item 038; Necro, Fiona Belli, Arale). Input recognition now allocates once per fighter and tick instead of twice.
- A PlaySnd value with only a group plays its sample 0, and a comma inside an interval no longer splits it (`ifElse((var(3) = [2, 3]), 10, 11), 0`).

## [2.46.0] - 2026-11-21

### Added
- `round.Clock.InputWait`: the players' inputs are ignored from over.waittime after the decision until the poses, as in Ikemen GO, so a fighter still attacking after the KO settles and the round goes on.

## [2.45.0] - 2026-11-21

### Added
- Round states as Ikemen GO plays them: `round.Clock` (fight.def [Round] timings, Ikemen GO's defaults) gives RoundState 0 to 4, holds the intros while a fighter asserts `intro`, and tells when to start the fight, send the fighters to their poses and end the round. `TickConfig.Round` passes it to the fighters: `RoundState`, `Win`, `WinKO`, `WinTime`, `WinPerfect`, `Lose`, `LoseKO`, `LoseTime`, `DrawGame` and `MatchOver` read it, and the round timer counts and the outcome is decided only in RoundState 2. `NewRoundRuntime` starts a fighter in state 5900 without control, `StartFight` gives control (and state 0 unless `nointroreset`), `EnterPoses` sends the fighters to 180, 170 or 175; `Settled` and `IntroAsserted` feed the clock. A nil `TickConfig.Round` keeps the previous behaviour (the fight).

## [2.44.0] - 2026-11-21

### Added
- `Pi`, `E`, `PlayerIDExist(id)` and `StageVar(...)` (the stage's info reads "" and its numbers 0 for now).

### Changed
- A redirection reads any trigger on the fighter it names (`root,win`, `enemynear,numhelper`...), instead of stopping the match on one outside a fixed list; what its snapshot does not carry reads as a fighter without it.
- character v0.21.0: files Ikemen GO loads no longer fail to load (Statedef and Action header text after the number, `[State]` blocks outside a Statedef, `.air` lines that are not frames, `Loopstart:`, Clsn declarations).

### Fixed
- A Statedef `velset` with a z (`velset = 0,0,0`) no longer stops the match.

## [2.43.0] - 2026-11-21

### Added
- Triggers the corpus characters stopped on, as Ikemen GO evaluates them: `RoundsExisted`, `IsHomeTeam`, `TeamMode = single`, the `Win` / `Lose` family and `MatchOver` (false while the round is fought), `MatchNo`, `LifeMax`, `PowerMax`, `GameWidth`, `GameHeight`, `CameraZoom`, `HitCount`, `UniqHitCount`, `GetHitVar(hitcount)` and `GetHitVar(damage)`, `NumProjID(id)`, `ProjHitTime(id)`, `ProjGuardedTime(id)`, `ProjContactTime(id)`, the old `ProjHit<id> = 1[, op v]` and `TimeMod = d, v` forms, `ParentDist`, `RootDist` and `ScreenPos` components, and the `partner` redirection (none in a one-on-one match).
- A state without `hitcountpersist` clears the hit count.

## [2.42.0] - 2026-11-21

### Added
- Explods as Ikemen GO keeps them: the Explod controller makes one at its postype (p1, p2, front, back, left, right or none, the MUGEN 1.1 default), bound to its fighter for bindtime, then moving by its velocity and acceleration, gone at its removetime or, by default, at the end of its animation (at most 512); RemoveExplod, NumExplod(id). `TickResult.Explods` and the WASM tick response's `explods` report them; the one-tick `Explod` event is gone.
- `CameraPos X`.

### Fixed
- A `.cns` controller's `persistent` is honoured as in Ikemen GO: 0 runs it once per state entry, N every N ticks (negative states ignore it). Controllers such as kfm's intro wood pieces ran every tick.

## [2.41.0] - 2026-11-21

### Added
- `TeamSide` (also redirected).

### Fixed
- A state whose header writes no optional field (only `type` and `physics`, as Ryu SVC's crouch) no longer takes control away: a loaded character's omitted `ctrl` keeps the fighter's, as in Ikemen GO. Ryu could not attack once he had crouched.

## [2.40.0] - 2026-11-21

### Added
- `StateTime`; `GetHitVar` of `xvel`, `fall.xvel`, `fall.damage`, `fall.kill`, `fall.envshake.*`, `down.recovertime`, `hitid`, `chainid` and `guarded`; redirections now also read `HitPauseTime`, `AnimTime`, `AnimElemTime(n)`, `AnimExist(n)`, `PalNo`, `RoundNo`, `RoundState` and `GameTime`.

### Fixed
- `Command = "name"` binds its own comparison as in Ikemen GO, so kfm's `Time = command = "holdfwd"` (state 1300) no longer stops the match.
- A random match of a real corpus character (Ryu, SVC) against kfm now runs without an engine error (`TestE2E_RyuSurvivesARandomMatch`).

## [2.39.0] - 2026-11-21

### Added
- Helper `keyctrl`: a helper with keyctrl 1 reads its player's commands and runs state -1 (2: -2, 3: -3), as in Ikemen GO, which characters such as Ryu (SVC) use for their command buffer.

### Fixed
- A helper made earlier in a tick now counts for `NumHelper` and `helper(id)` at once, so a `!numhelper(id)` guard makes only one.

## [2.38.0] - 2026-11-21

### Added
- Helpers: the Helper controller makes a helper that runs the character's own states each tick, until DestroySelf or the round's end, as in Ikemen GO (at most 56); its HitDefs hit and its projectiles fly. `parent,`, `root,` and `helper(id),` redirections, `IsHelper(id)` and `NumHelper(id)` read them; `TickResult.Helpers` and the WASM tick response's `helpers` report them for drawing. A real character's helper-thrown fireball (Ryu, SVC) now hits.
- Triggers `Name`, `P1Name`, `P2Name`, `P3Name`, `P4Name`, `AuthorName` (also redirected, case-insensitive), `GameTime`, `NumPartner`, and `GetHitVar(fallcount)`.

### Fixed
- HitDef parameters written as expressions (`damage = floor(90*fvar(0)), 10`) are evaluated when the HitDef runs instead of falling back to their defaults, and the last HitDef run in a tick wins, as in Ikemen GO.
- A HitBy or NotHitBy written with an empty `value` no longer stops the character: like Ikemen GO it takes it as given.

## [2.37.0] - 2026-11-21

### Added
- Projectiles: the Projectile controller throws a projectile from the fighter (offset, velocity, accel, velmul, remvelocity, projremovetime, projanim / projhitanim / projremanim, its own HitDef); it moves each tick, hits the opponent like a HitDef, and goes away on hit, at the end of its remove time or past the screen or stage edges, as in Ikemen GO. `NumProj` counts them, `TickResult.Projectiles` and the WASM tick response's `projectiles` report them for drawing.

## [2.36.0] - 2026-11-21

### Added
- A landed or guarded hit reports its hit spark, a `HitSpark` event on the attacker (`sparkno` or `guard.sparkno`, else the character's `data.sparkno` / `data.guard.sparkno`, placed at the target's edge with `sparkxy` as Ikemen GO's hitspark), and plays its `hitsound` or `guardsound` (from the common sound file unless prefixed `S`).

## [2.35.0] - 2026-11-21

### Added
- Guarding, as Ikemen GO: a fighter holding back can guard (standing, crouching or in the air, unless its states turn that stance's guard off), the engine moves it into the guard start state 120 when an attack is in guard distance, and an attack whose `guardflag` covers its stance is guarded — guard damage (chip) instead of the hit damage, `guard.pausetime`, `guard.hittime`, `guard.slidetime`, `guard.ctrltime`, `guard.velocity` / `airguard.velocity`, the guard hit state 150, 152 or 154, and `MoveGuarded` for the attacker. A guard that would not survive the chip fails, unless `guard.kill = 0` keeps the defender at 1 life.

## [2.34.0] - 2026-11-21

### Added
- A redirection reads the opponent's edge distances (`p2,BackEdgeBodyDist` and the three others), on the same screen.

## [2.33.0] - 2026-11-21

### Fixed
- A HitDef stays active until it hits, as in MUGEN and Ikemen GO: before, it could only land on the tick its controller ran, so a move whose HitDef fires on its first tick (kfm's sweep) never hit. It hits each opponent once, only while the fighter attacks, and a state change without hitdefpersist ends it. A HitDef without an attack class in its attr does not hit (Ikemen GO sets its attr to 0).

### Added
- The engine gets a fighter lying in state 5110 up into 5120 once its down recover time (the HitDef's `down.recovertime`, else `data.liedown.time`) has run out, unless `nogetupfromliedown`.
- `MugenVersion(major)` / `MugenVersion(minor)`, from the `.def`'s `mugenversion` kept as Ikemen GO keeps it (`FighterProgram.MugenVersion`, `Context.MugenVersion`).

## [2.32.0] - 2026-11-21

### Added
- Visual and feedback controllers are reported for the game to draw: `PalFX`, `RemapPal`, `MakeDust`, `GameMakeAnim`, `ForceFeedback`, `Explod` and `EnvShake` become `TickResult.Events` (and the WASM tick's `events`) with their parameters evaluated; `FallEnvShake` reports the hit's `fall.envshake` once.
- `SprPriority` sets `Context.SprPriority`; `Width`'s `edge` widens the fighter against the screen edges for the tick (the edge body distances read it).

## [2.31.0] - 2026-11-21

### Added
- A fighter with control standing, crouching or walking (state 0, 11, 20, or 52) turns toward an opponent behind it before reading its commands, with the turn animation 5 (6 crouching), as Ikemen GO's autoTurn; `AssertSpecial noautoturn` prevents it.

## [2.30.0] - 2026-11-21

### Added
- Get-hit and fall controllers: `HitVelSet`, `HitFallSet`, `HitFallVel`, `HitFallDamage`, `PosFreeze` and `SelfState`; a landed HitDef now records the knock-back x velocity, `fall.xvelocity`, `fall.damage` and `fall.kill`.
- `HitBy` and `NotHitBy` (8 slots, attribute filtering, counted down each tick): a contact the defender's slots reject does not hit.
- `DefenceMulSet`, with MUGEN's and Ikemen GO's different defaults chosen by the character's `ikemenversion`; damage is scaled by the attacker's `[Data] attack` over the defender's `defence` and multiplier, as Ikemen GO's computeDamage.
- `AssertSpecial`: every Ikemen GO flag is recorded (an unknown one is an error); `nohardcodedkeys`, `nowalk`, `nojump`, `nocrouch`, `nostand` and `nobrake` stop the engine's built-in walk, jump, crouch and brake, `noailevel` hides the AI level.
- `FighterProgram.IkemenVersion` and `Context.IkemenChar`, from the `.def`'s `ikemenversion` (character v0.20.0); a MUGEN character's `BackEdgeBodyDist` / `FrontEdgeBodyDist` are 0.5 less in the air and 1 less lying down, as Ikemen GO keeps.

## [2.29.0] - 2026-11-21

### Added
- `VarAdd` (every `VarSet` form) and `VarRangeSet` (`first`, `last`, `value` or `fvalue`, Ikemen GO's defaults 0 and 59).
- Each fighter's own movement constants: gravity is its `movement.yaccel`, and on the ground physics S applies its `stand.friction` (the x velocity zeroed under 1) and physics C its `crouch.friction`, as Ikemen GO's posUpdate does. `LifeAdd` and `LifeSet` clamp to the character's `[Data] life`; `statemachine.MaxHealth` reads it.

### Changed
- `TickConfig.Gravity` is no longer read: each character's `yaccel` applies.

## [2.28.0] - 2026-11-21

### Added
- With `TickConfig.Screen` set, each fighter stays between the screen edges after moving and being pushed, as Ikemen GO's `xScreenBound` keeps it on screen. Without it, only the stage bounds hold, as before.

## [2.27.0] - 2026-11-21

### Added
- A character's own AI written in `.zss` runs: Ikemen GO's `kfm_zss` AI plays on its own when the game gives it an AI level. For this, the `.zss` reader now accepts a `let` value holding a redirection (`let nojug = p2,anim = 5120 || …`) and an empty controller parameter (`reversalDef{reversal.attr: }`), and a negative state defined in several `.zss` files runs every part in file order, each with its own local variables, as Ikemen GO appends them.
- Named variables: `MapSet` and `MapAdd` (the `map: name; value: expr` form) write them and `map(name)` reads them, 0 when unset.
- Triggers `BackEdgeDist`, `BackEdgeBodyDist`, `FrontEdgeDist`, `FrontEdgeBodyDist` (from `TickConfig.Screen`, the screen edges the game gives each tick, or the stage bounds without them), `InGuardDist` (the opponent's active HitDef `guard.dist`, else its `size.attack.dist.width`), `HitPauseTime`, `ID` (56 for player 1, 57 for player 2), `JugglePoints()` (the maximum, juggle points are not spent yet), `NumProj` (0, no projectiles yet) and `StandBy` (false outside Tag mode).

## [2.26.0] - 2026-11-20

### Added
- `Context.AILevel` is the level of the CPU driving a fighter (Ikemen GO's 1 to 8, 0 for a human). The `AILevel` trigger reads it truncated and `AILevelF` as is, so a character's own AI (its `.cmd` states gated on `AILevel`) runs when the game sets a level.

## [2.25.0] - 2026-11-20

### Fixed
- A state change to a state the character does not have (a `ChangeState` in `.cns` or `.zss`) no longer stops the match with an error: as in Ikemen GO, the fighter enters an empty state numbered as requested, with its state type, move type and physics unchanged, and `TickResult.Warnings` (and the `warnings` field of the WebAssembly tick response) reports "changed to invalid state N (from state M)". A fighter found in a state the character lacks runs it as an empty state instead of erroring.

## [2.24.0] - 2026-11-20

### Changed
- Depends on `character` v0.18.0.

### Added
- `LoadFighterProgramFS(fsys, ch, defName, searchDirs...)` builds a fighter program from an `fs.FS` (names are slash-separated paths inside it), with the same search as `LoadFighterProgram`: the .def folder, then the search folders in order, the `.zss` fallback and the case-insensitive lookup. `LoadFighterProgram` shares the same search, so the programs it builds and its error messages do not change.

## [2.23.0] - 2026-11-19

### Changed
- The Go module path is now `github.com/openkakutou/engine/v2`, matching the v2 tags: consumers can `go get github.com/openkakutou/engine/v2@v2.23.0` instead of pinning a raw commit.
- Depends on `stage` v0.17.0 and `sff` v0.8.1, the versions `game` already uses.

## [2.22.2] - 2026-11-19

### Fixed
- Entering a `.cns` state no longer removes control or changes the animation when its header does not write `ctrl` or `anim`, and a header's `velset` now applies, as in Ikemen GO: Kung Fu Man keeps control while walking and can attack afterwards. A landed hit still removes the defender's control, as Ikemen GO's get-hit entry does.

## [2.22.1] - 2026-11-19

### Fixed
- A state change made by a state now runs the new state in the same tick, as in Ikemen GO, instead of one tick later: every transition is no longer a tick late, chained changes run one after the other (bounded at 2500 like Ikemen GO), and the landing is done by the character's own landing state.

## [2.22.0] - 2026-11-19

### Fixed
- A `.cns` controller now fires when all its `triggerall` lines hold and any one of its numbered `trigger1`, `trigger2`, ... groups holds, as in MUGEN and Ikemen GO, instead of requiring every trigger line at once. Evaluation stops as Ikemen GO does (later groups are not evaluated once one holds), and a controller without `trigger1` never fires. Kung Fu Man (`.cns`) now plays its walk animation, and its light punch (`x`) starts state 200 with its sound; this also applies to controllers sent to the WebAssembly build.

## [2.21.0] - 2026-11-19

### Fixed
- Fighters no longer walk through each other: when their size boxes (the character's `[Size]` ground or air width and height) and their hurt boxes overlap, they are pushed apart as in Ikemen GO, sharing the overlap by weight, the higher `PlayerPush` priority staying put, and a cornered fighter making the other take the whole push. Kung Fu Man walking into Kung Fu Man stops 32 apart and pushes the other back.
- The `PlayerPush` controller is supported (`value`, `priority`, `affectteam`); like in Ikemen GO it lasts only the tick it runs in.

## [2.20.0] - 2026-11-19

### Fixed
- A `HitDef` written in a `.zss` state now lands like the same `.cns` one: the opponent loses life, enters its get-hit state and both fighters pause. Its parameters may read the state's local variables (`damage: $d`). The `.zss` Kung Fu Man's attacks now hit.

## [2.19.0] - 2026-11-19

### Fixed
- A jumping fighter now lands: on touching the ground in an air state it enters the landing state (52), as in Ikemen GO, so a jump returns to standing.
- Fighters move in Ikemen GO's order within a tick: a velocity set by a state moves the fighter before hits are checked, and the second fighter sees where the first has just moved. Gravity is added after the move, so jump arcs match Ikemen GO (Kung Fu Man's neutral jump peaks at 84.4 and lands 40 ticks after leaving the ground).

## [2.18.0] - 2026-11-19

### Added
- `PlaySnd` accepts the `F`, `S` and `M` sound prefixes, glued (`S5, 0`) or spaced (`S $bank, $sound` in `.zss`), as in Ikemen GO. A sound event now says whether it plays from the common sound file (`F`) or the character's own sounds (`S` or no prefix), and carries its `channel` (-1 when absent) and `lowpriority`. The other `PlaySnd` parameters are accepted and ignored.

## [2.17.0] - 2026-11-19

### Fixed
- Fighters have control when the round starts, as in Ikemen GO, so a character whose standing state does not give control can still move.
- Entering a state whose header does not set control or an animation keeps the current control and lets the current animation run on; a `.cns` header that writes `ctrl = 0` still takes control away.
- State headers written as expressions are evaluated on entry, and their power gain, `facep2` turn and (in `.zss` states) starting velocity now apply.
- A `ChangeState` that sets `ctrl` or `anim` now applies them.
- A fighter with control walks while forward or back is held, jumps when up is held, crouches when down is held and stands up again, as in Ikemen GO, even when its own states never change into those states.
- Holding a direction or a button counts as one press: holding forward no longer triggers a double-tap dash, and holding an attack button no longer repeats the attack. A pause between two steps of a motion no longer cancels it while it is still within its time, and a button pressed together with the last direction of a motion completes it.

## [2.16.0] - 2026-11-19

### Added
- Interval comparisons in triggers and expressions: `Anim = [5051, 5059]`, `StateNo != [3000, 3050)`, with open or closed bounds, int or float, and after `AnimElem = n,`, as in Ikemen GO.
- The operators `**` (power), `&`, `|`, `^`, `~` (bitwise) and `^^` (logical exclusive or), with Ikemen GO's precedence.
- `Cond(condition, a, b)`, which evaluates only the branch it picks.
- The conformance command takes `-common <folder>` to find a character's common state file.

### Fixed
- `=` and `!=` now bind more loosely than `<`, `>`, `<=` and `>=`, as in Ikemen GO.
- Dividing two integers gives a truncated integer, and `%` works on integers, as in Ikemen GO.
- Kung Fu Man (`.cns` and `.zss`) now stands idle through the end-to-end scenarios instead of stopping on an interval or `Cond`.

## [2.15.0] - 2026-11-19

### Added
- Characters can read their own constants with `Const(name)` (`data.*`, `size.*`, `velocity.*`, `movement.*` and the `[Constants]` section, read from the `.def` "cns" file over Ikemen GO's defaults) and use `Const240p`/`Const480p`/`Const720p`/`Const1080p`.
- Float variables: `FVar(n)`, `SysFVar(n)`, and the `fvar`/`sysfvar`/`fv`/`sysfv` forms of `VarSet` and `:=`.
- The animation triggers `AnimElem` (`AnimElem = n` and `AnimElem = n, op t`), `AnimElemTime(n)`, `AnimElemNo(t)`, `AnimExist(n)` and `SelfAnimExist(n)`, timed as Ikemen GO does.
- The triggers `AILevel`, `AILevelF`, `PalNo`, `NumHelper` and `NumExplod`.
- Characters can read their opponent: `P2Dist`, `P2BodyDist` (from the size boxes), `P2StateNo`, `P2MoveType`, `P2StateType`, `P2Life`, `NumEnemy`, `NumTarget`, and the redirections `p2,`, `enemy,`, `enemyNear,` and `target,` (`root,`, `parent,` and the helper ones fail with "not supported yet").
- Hit contacts: `MoveContact`, `MoveHit`, `MoveGuarded`, `MoveReversed`, `HitDefAttr = SCA, NA`, `HitFall` and `CanRecover`, and the rest of `GetHitVar` (`yvel`, `yaccel`, `fall`, `fall.yvel`, `fall.recover`, `fall.recovertime`, `ctrltime`, `isbound`), recorded from the HitDef when a hit lands.

### Changed
- `AnimTime` now reads as in Ikemen GO: the animation's time so far minus its total time, so 0 on its last tick and negative before (a held last element reads one more than the ticks played). The context's elapsed-ticks counter is now `Context.AnimElapsed`; the WebAssembly `animTime` field is unchanged. Code that read `Context.AnimTime` as elapsed ticks (for example to pick the frame to draw) must read `Context.AnimElapsed`.

### Fixed
- A ChangeState into the state the fighter is already in now re-enters it as Ikemen GO does: its animation restarts and the contact counter clears, so a move that cancels into itself can hit again.
- Entering a state clears the last HitDef unless the state says `hitdefpersist`, so `HitDefAttr` no longer matches a HitDef from an earlier move.
- A state change made during a hit pause applies its entry (animation, control, contact reset) once the pause ends, as in Ikemen GO.

## [2.14.0] - 2026-11-18

### Added
- Games can load every state file of a character the way Ikemen GO does, `.cns` and `.zss`, including its common states (`stcommon`), which are searched in the character folder and then in folders the game provides; files found nowhere are reported.

## [2.13.0] - 2026-11-18

### Added
- Characters written in `.zss`, or mixing `.cns` and `.zss` states, now play in a match: a single state table as in Ikemen GO, `ignoreHitPause` blocks running during a hit pause, and calls that do nothing reported each tick (also in the WebAssembly response). The conformance harness now runs `.zss` characters too.

## [2.12.0] - 2026-11-18

### Added
- `.zss` state scripts now accept Ikemen GO's full grammar used by its common states: `else if`, statements over several lines, local variables, functions with arguments and return values, `persistent`, and the `:=` assignment, including inside conditions. Ikemen GO's `common1.cns.zss` now reads with no error.

## [2.11.1] - 2026-11-18

### Fixed
- Characters that set their variables with the `var(N) = value` form, or the `sysvar`/`sysv` forms, no longer stop with an error; float variable forms now report a clear "not supported yet" error.

## [2.11.0] - 2026-11-18

### Added

- While frozen by a landed hit, a fighter now still runs the state controllers its character marks to ignore the hit pause (hit sparks, sounds and similar effects), as in MUGEN and Ikemen GO; every other controller stays paused.

## [2.10.0] - 2026-11-18

### Added

- Characters can now move and change state with the controllers every real character relies on: VelSet, VelAdd, VelMul, PosSet, PosAdd, ChangeAnim (including its starting element), CtrlSet, StateTypeSet, Turn, LifeAdd, LifeSet, Gravity and Null, in both `.cns` states and `.zss` scripts, following Ikemen GO's own rules.
- Each tick now reports, per fighter, the controller types a character used that the engine does not support yet, instead of silently ignoring them.

### Changed

- Gravity now applies automatically only in states whose physics is "air", as in Ikemen GO; other states fall only through their own Gravity or velocity controllers. A fighter that is hit now reacts according to its current state type (standing, crouching or airborne), including a type changed during the state.

## [2.9.0] - 2026-11-18

### Added

- Characters' conditions can now read the fighter's own life, power, facing, position, velocity, state type, move type, previous state, round number and whether it is alive or a helper, draw `Random` numbers, and use the usual math functions; `Random` follows Ikemen GO's generator from a seed kept in the match, so the same seed and inputs replay the same match.

## [2.8.0] - 2026-11-18

### Added

- Characters' special states (-3, -2 and -1, where command-driven moves are written) now run every tick, in Ikemen GO's order, ahead of the current state: a command pressed in a character's own files can now move the fighter into a special move, which starts in that same tick.

## [2.7.0] - 2026-11-17

### Added

- A conformance tool runs real characters against themselves with simulated inputs and reports which state controllers and triggers the engine does not support yet, how often each is reached, and which characters fail to load or crash, so the next combat features can be chosen from real data.

## [2.6.1] - 2026-11-17

### Fixed

- A hit whose damage is written with two values (hit damage and guard damage, the usual form in real characters such as Kung Fu Man) now deals its hit damage instead of none; the guard damage is kept for blocking.

## [2.6.0] - 2026-11-17

### Added

- A landed hit now freezes both fighters for the hit's declared pause, and the fighter who was hit enters its standing, crouching or airborne "get hit" state, so a character's own hit-reaction states play out (shake, knock-back, recovery) using the hit's stun and slide times; missing values use MUGEN's documented defaults.

## [2.5.1] - 2026-10-06

### Fixed

- A round now ends when its time runs out: the round timer counts down every tick, and reaching zero ends the round in favor of the fighter with more health (a draw if equal), instead of the match only ever ending by KO. A round started with a timer of 0 stays untimed and never ends on time.

## [2.5.0] - 2026-09-26

### Added

- A character's `PlaySnd` state controller now actually triggers: each fighter's triggered `(group, sample)` sound events are reported on every WebAssembly `tick` call, alongside the existing state and animation data. `engine` only reports which sound was triggered — decoding and playing the actual audio stays each consuming app's own job.

## [2.4.1] - 2026-09-25

### Fixed

- Adding a new non-state-changing state-controller type to the simulation loop (e.g. a future `PlaySnd`) no longer requires editing the core controller-dispatch code — it is registered instead, with no change in behavior for existing `ChangeState`/`VarSet`/`PowerAdd` controllers.

## [2.4.0] - 2026-09-23

### Added

- Fighters now have a power/meter (super gauge) value: it starts at 0 at the beginning of a match and at every round reset, is raised or spent by a `PowerAdd` state controller (clamped between 0 and 3000), and is reported alongside health in every match state update, including through the WebAssembly `newMatch`/`tick`/`resetRound` calls.

## [2.3.0] - 2026-09-22

### Added

- Tagged releases now publish a ready-to-use WebAssembly build: pushing a version tag builds and tests the library, then attaches `engine.wasm` and its matching `wasm_exec.js` to that release, so consuming apps can download a real build instead of compiling it themselves.

## [2.2.0] - 2026-09-22

### Added

- Faster per-tick simulation: a fighter's current animation and a `.zss` script's state/function blocks are now looked up instantly instead of being rescanned every time, with no change in behavior.

## [2.1.1] - 2026-09-21

### Fixed

- Removed leftover dead code flagged by a code review pass: an unused test helper, unused intermediate variables in a command-matching test, and unused instructions in the `wasm-lang-spike` benchmark's bytecode interpreter. No behavior change.

## [2.1.0] - 2026-09-02

### Added

- The WebAssembly module now reports each fighter's current animation number and how long it's been playing on every match update (start, tick, and round reset), so a game consuming it can show the right sprite frame without recreating the fighting logic itself.

## [2.0.1] - 2026-09-01

### Fixed

- Cleaned up several internal variable and function names flagged as confusing by a code review pass; no behavior change.

## [2.0.0] - 2026-09-01

### Fixed

- **Breaking:** Reduced how much of a MUGEN hit definition's internal data the damage-resolution code depends on, so it only reads the declared damage amount instead of the whole hit definition. No change to the WebAssembly-facing API, but any code calling the Go `combat.ApplyHits` function directly needs to pass a `DamageParams` value instead of the full controller.

## [1.0.0] - 2026-09-01

### Added

- A match session can now be explicitly released once a game is done with it (a new `closeMatch` function), instead of staying resident in memory for the life of the WebAssembly module.

### Fixed

- **Breaking:** Reduced complexity in the trigger-expression parser/lexer and simplified the per-tick simulation function's parameter list by grouping the stage boundaries, gravity, and combo-window constants into a single configuration value. No change to the WebAssembly-facing API, but any code calling the Go `Tick` function directly needs to pass the new `TickConfig` value instead of four separate parameters.

### Security

- Updated the underlying Go runtime to pick up 28 upstream standard-library security fixes, and added a safety limit that stops a maliciously crafted state script from crashing the simulation through unbounded recursion.

## [0.8.0] - 2026-08-30

### Added

- The engine can now run a full match, tick by tick, tying every piece together: input, combat-logic execution, physics, and hit/damage resolution for both fighters, followed by deciding whether the round just ended (a knockout, a double knockout, or the round timer running out with the healthier fighter winning) and tracking who has won how many rounds across a best-of-N match. A finished round can be reset into a fresh one with both fighters restored to their starting position and health. This is also the engine's first WebAssembly release: a downloadable module a game can load in the browser to start a match, advance it one tick at a time, and reset between rounds, without needing a Go toolchain of its own.

## [0.7.1] - 2026-08-30

### Fixed

- Fixed inconsistent code formatting in the `wasm-lang-spike` benchmark spike; no behavior change.

## [0.7.0] - 2026-08-28

### Added

- The engine can now turn a detected hit into an actual match effect: damage is subtracted from the defender's health (never below zero, even on an overkill hit), and a combo counter tracks consecutive hits, resetting once too much time passes between them. A hit whose declared damage amount is missing or unreadable still lands using a safe default instead of crashing the match.

## [0.6.0] - 2026-08-28

### Added

- The engine can now detect when two fighters' collision boxes actually overlap: an attacker's hit boxes against a defender's vulnerable boxes, using each fighter's real current animation frame, correctly positioned and mirrored for the fighter's facing direction. A frame with no collision boxes at all (like most idle frames) simply produces no hits, without any special handling needed.

## [0.5.0] - 2026-08-20

### Added

- The engine can now run a character's Ikemen GO `.zss` state scripts (the alternative to classic combat-logic files), not just classic ones: conditions are checked, variables can be updated, the fighter's state can change, and a helper script can be called from another one — producing the same real transition/variable results a classic combat-logic file would for the same behavior. A script using something not supported yet reports a clear error instead of silently doing nothing or crashing.

## [0.4.0] - 2026-08-18

### Added

- The engine can now simulate a fighter's physics tick by tick: gravity pulls it down while airborne, it lands cleanly back on the ground, and it can never be pushed outside the current stage's boundaries no matter how fast it was moving.
- The engine can now read a player's raw per-tick input (directions and button presses) and recognize a character's special-move motions (e.g. quarter-circle-forward + punch) as they're entered, within the same timing window the original command file declares — including correctly rejecting a close-but-incomplete motion, and correctly forgetting a motion started too long ago to still count. A recognized motion becomes available to the same combat-logic conditions that already check for it.

## [0.3.0] - 2026-08-09

### Added

- The engine can now drive a fighter through its character's state definitions — checking each state's conditions in order, applying variable updates and state changes for whichever conditions are met, and reporting a clear error if a state change targets a state that doesn't exist.

### Fixed

- Removed a leftover local dependency override that would have prevented anyone outside this workspace from building against this module; it now resolves the `character` dependency the standard way, from its published releases.

## [0.2.0] - 2026-08-09

### Added

- The engine can now parse and evaluate MUGEN CNS trigger/expression syntax — comparisons, boolean and arithmetic operators, and built-in triggers such as `Time`, `Ctrl`, `Anim`, `Command`, `var()`, `sysvar()`, and `IfElse()` — against a fighter's live state, returning a clear error instead of a wrong or default result for malformed or unsupported expressions.

## [0.1.0] - 2026-08-09

### Added

- The engine now models the live state of a match while two characters fight — each fighter's position, facing, movement, and current state, plus the round number and round timer — as the foundation later combat-simulation features build on.

[Unreleased]: https://github.com/openkakutou/engine/compare/v2.157.0...HEAD
[2.157.0]: https://github.com/openkakutou/engine/compare/v2.156.0...v2.157.0
[2.156.0]: https://github.com/openkakutou/engine/compare/v2.155.0...v2.156.0
[2.155.0]: https://github.com/openkakutou/engine/compare/v2.154.0...v2.155.0
[2.154.0]: https://github.com/openkakutou/engine/compare/v2.153.1...v2.154.0
[2.153.1]: https://github.com/openkakutou/engine/compare/v2.153.0...v2.153.1
[2.153.0]: https://github.com/openkakutou/engine/compare/v2.152.0...v2.153.0
[2.152.0]: https://github.com/openkakutou/engine/compare/v2.151.0...v2.152.0
[2.151.0]: https://github.com/openkakutou/engine/compare/v2.150.0...v2.151.0
[2.150.0]: https://github.com/openkakutou/engine/compare/v2.149.0...v2.150.0
[2.149.0]: https://github.com/openkakutou/engine/compare/v2.148.0...v2.149.0
[2.148.0]: https://github.com/openkakutou/engine/compare/v2.147.0...v2.148.0
[2.147.0]: https://github.com/openkakutou/engine/compare/v2.146.0...v2.147.0
[2.146.0]: https://github.com/openkakutou/engine/compare/v2.145.0...v2.146.0
[2.145.0]: https://github.com/openkakutou/engine/compare/v2.144.0...v2.145.0
[2.144.0]: https://github.com/openkakutou/engine/compare/v2.143.0...v2.144.0
[2.143.0]: https://github.com/openkakutou/engine/compare/v2.142.0...v2.143.0
[2.142.0]: https://github.com/openkakutou/engine/compare/v2.141.0...v2.142.0
[2.141.0]: https://github.com/openkakutou/engine/compare/v2.140.0...v2.141.0
[2.140.0]: https://github.com/openkakutou/engine/compare/v2.139.0...v2.140.0
[2.139.0]: https://github.com/openkakutou/engine/compare/v2.138.0...v2.139.0
[2.138.0]: https://github.com/openkakutou/engine/compare/v2.137.0...v2.138.0
[2.137.0]: https://github.com/openkakutou/engine/compare/v2.136.0...v2.137.0
[2.136.0]: https://github.com/openkakutou/engine/compare/v2.135.0...v2.136.0
[2.135.0]: https://github.com/openkakutou/engine/compare/v2.134.0...v2.135.0
[2.134.0]: https://github.com/openkakutou/engine/compare/v2.133.0...v2.134.0
[2.133.0]: https://github.com/openkakutou/engine/compare/v2.132.0...v2.133.0
[2.132.0]: https://github.com/openkakutou/engine/compare/v2.131.3...v2.132.0
[2.131.3]: https://github.com/openkakutou/engine/compare/v2.131.2...v2.131.3
[2.131.2]: https://github.com/openkakutou/engine/compare/v2.131.1...v2.131.2
[2.131.1]: https://github.com/openkakutou/engine/compare/v2.131.0...v2.131.1
[2.131.0]: https://github.com/openkakutou/engine/compare/v2.130.0...v2.131.0
[2.130.0]: https://github.com/openkakutou/engine/compare/v2.129.0...v2.130.0
[2.129.0]: https://github.com/openkakutou/engine/compare/v2.128.0...v2.129.0
[2.128.0]: https://github.com/openkakutou/engine/compare/v2.127.1...v2.128.0
[2.127.1]: https://github.com/openkakutou/engine/compare/v2.127.0...v2.127.1
[2.127.0]: https://github.com/openkakutou/engine/compare/v2.126.0...v2.127.0
[2.126.0]: https://github.com/openkakutou/engine/compare/v2.125.0...v2.126.0
[2.125.0]: https://github.com/openkakutou/engine/compare/v2.124.1...v2.125.0
[2.124.1]: https://github.com/openkakutou/engine/compare/v2.124.0...v2.124.1
[2.124.0]: https://github.com/openkakutou/engine/compare/v2.123.0...v2.124.0
[2.123.0]: https://github.com/openkakutou/engine/compare/v2.122.0...v2.123.0
[2.122.0]: https://github.com/openkakutou/engine/compare/v2.121.0...v2.122.0
[2.121.0]: https://github.com/openkakutou/engine/compare/v2.120.1...v2.121.0
[2.120.1]: https://github.com/openkakutou/engine/compare/v2.120.0...v2.120.1
[2.120.0]: https://github.com/openkakutou/engine/compare/v2.119.0...v2.120.0
[2.119.0]: https://github.com/openkakutou/engine/compare/v2.118.0...v2.119.0
[2.118.0]: https://github.com/openkakutou/engine/compare/v2.117.0...v2.118.0
[2.117.0]: https://github.com/openkakutou/engine/compare/v2.116.1...v2.117.0
[2.116.1]: https://github.com/openkakutou/engine/compare/v2.116.0...v2.116.1
[2.116.0]: https://github.com/openkakutou/engine/compare/v2.115.0...v2.116.0
[2.115.0]: https://github.com/openkakutou/engine/compare/v2.114.0...v2.115.0
[2.114.0]: https://github.com/openkakutou/engine/compare/v2.113.0...v2.114.0
[2.113.0]: https://github.com/openkakutou/engine/compare/v2.112.0...v2.113.0
[2.112.0]: https://github.com/openkakutou/engine/compare/v2.111.0...v2.112.0
[2.111.0]: https://github.com/openkakutou/engine/compare/v2.110.0...v2.111.0
[2.110.0]: https://github.com/openkakutou/engine/compare/v2.109.0...v2.110.0
[2.109.0]: https://github.com/openkakutou/engine/compare/v2.108.0...v2.109.0
[2.108.0]: https://github.com/openkakutou/engine/compare/v2.107.0...v2.108.0
[2.107.0]: https://github.com/openkakutou/engine/compare/v2.106.0...v2.107.0
[2.106.0]: https://github.com/openkakutou/engine/compare/v2.105.0...v2.106.0
[2.105.0]: https://github.com/openkakutou/engine/compare/v2.104.0...v2.105.0
[2.104.0]: https://github.com/openkakutou/engine/compare/v2.103.0...v2.104.0
[2.103.0]: https://github.com/openkakutou/engine/compare/v2.102.1...v2.103.0
[2.102.1]: https://github.com/openkakutou/engine/compare/v2.102.0...v2.102.1
[2.102.0]: https://github.com/openkakutou/engine/compare/v2.101.0...v2.102.0
[2.101.0]: https://github.com/openkakutou/engine/compare/v2.100.0...v2.101.0
[2.100.0]: https://github.com/openkakutou/engine/compare/v2.99.1...v2.100.0
[2.99.1]: https://github.com/openkakutou/engine/compare/v2.99.0...v2.99.1
[2.99.0]: https://github.com/openkakutou/engine/compare/v2.98.0...v2.99.0
[2.98.0]: https://github.com/openkakutou/engine/compare/v2.97.0...v2.98.0
[2.97.0]: https://github.com/openkakutou/engine/compare/v2.96.0...v2.97.0
[2.96.0]: https://github.com/openkakutou/engine/compare/v2.95.0...v2.96.0
[2.95.0]: https://github.com/openkakutou/engine/compare/v2.94.0...v2.95.0
[2.94.0]: https://github.com/openkakutou/engine/compare/v2.93.0...v2.94.0
[2.93.0]: https://github.com/openkakutou/engine/compare/v2.92.0...v2.93.0
[2.92.0]: https://github.com/openkakutou/engine/compare/v2.91.0...v2.92.0
[2.91.0]: https://github.com/openkakutou/engine/compare/v2.90.0...v2.91.0
[2.90.0]: https://github.com/openkakutou/engine/compare/v2.89.0...v2.90.0
[2.89.0]: https://github.com/openkakutou/engine/compare/v2.88.0...v2.89.0
[2.88.0]: https://github.com/openkakutou/engine/compare/v2.87.0...v2.88.0
[2.87.0]: https://github.com/openkakutou/engine/compare/v2.86.0...v2.87.0
[2.86.0]: https://github.com/openkakutou/engine/compare/v2.85.2...v2.86.0
[2.85.2]: https://github.com/openkakutou/engine/compare/v2.85.1...v2.85.2
[2.85.1]: https://github.com/openkakutou/engine/compare/v2.85.0...v2.85.1
[2.85.0]: https://github.com/openkakutou/engine/compare/v2.84.2...v2.85.0
[2.84.2]: https://github.com/openkakutou/engine/compare/v2.84.1...v2.84.2
[2.84.1]: https://github.com/openkakutou/engine/compare/v2.84.0...v2.84.1
[2.84.0]: https://github.com/openkakutou/engine/compare/v2.83.0...v2.84.0
[2.83.0]: https://github.com/openkakutou/engine/compare/v2.82.0...v2.83.0
[2.82.0]: https://github.com/openkakutou/engine/compare/v2.81.0...v2.82.0
[2.81.0]: https://github.com/openkakutou/engine/compare/v2.80.0...v2.81.0
[2.80.0]: https://github.com/openkakutou/engine/compare/v2.79.0...v2.80.0
[2.79.0]: https://github.com/openkakutou/engine/compare/v2.78.0...v2.79.0
[2.78.0]: https://github.com/openkakutou/engine/compare/v2.77.15...v2.78.0
[2.25.0]: https://github.com/openkakutou/engine/compare/v2.24.0...v2.25.0
[2.24.0]: https://github.com/openkakutou/engine/compare/v2.23.0...v2.24.0
[2.23.0]: https://github.com/openkakutou/engine/compare/v2.22.2...v2.23.0
[2.22.2]: https://github.com/openkakutou/engine/compare/v2.22.1...v2.22.2
[2.22.1]: https://github.com/openkakutou/engine/compare/v2.22.0...v2.22.1
[2.22.0]: https://github.com/openkakutou/engine/compare/v2.21.0...v2.22.0
[2.21.0]: https://github.com/openkakutou/engine/compare/v2.20.0...v2.21.0
[2.20.0]: https://github.com/openkakutou/engine/compare/v2.19.0...v2.20.0
[2.19.0]: https://github.com/openkakutou/engine/compare/v2.18.0...v2.19.0
[2.18.0]: https://github.com/openkakutou/engine/compare/v2.17.0...v2.18.0
[2.17.0]: https://github.com/openkakutou/engine/compare/v2.16.0...v2.17.0
[2.16.0]: https://github.com/openkakutou/engine/compare/v2.15.0...v2.16.0
[2.15.0]: https://github.com/openkakutou/engine/compare/v2.14.0...v2.15.0
[2.14.0]: https://github.com/openkakutou/engine/compare/v2.13.0...v2.14.0
[2.13.0]: https://github.com/openkakutou/engine/compare/v2.12.0...v2.13.0
[2.12.0]: https://github.com/openkakutou/engine/compare/v2.11.1...v2.12.0
[2.11.1]: https://github.com/openkakutou/engine/compare/v2.11.0...v2.11.1
[2.11.0]: https://github.com/openkakutou/engine/compare/v2.10.0...v2.11.0
[2.10.0]: https://github.com/openkakutou/engine/compare/v2.9.0...v2.10.0
[2.9.0]: https://github.com/openkakutou/engine/compare/v2.8.0...v2.9.0
[2.8.0]: https://github.com/openkakutou/engine/compare/v2.7.0...v2.8.0
[2.7.0]: https://github.com/openkakutou/engine/compare/v2.6.1...v2.7.0
[2.6.1]: https://github.com/openkakutou/engine/compare/v2.6.0...v2.6.1
[2.6.0]: https://github.com/openkakutou/engine/compare/v2.5.1...v2.6.0
[2.5.1]: https://github.com/openkakutou/engine/compare/v2.5.0...v2.5.1
[2.5.0]: https://github.com/openkakutou/engine/compare/v2.4.1...v2.5.0
[2.4.1]: https://github.com/openkakutou/engine/compare/v2.4.0...v2.4.1
[2.4.0]: https://github.com/openkakutou/engine/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/openkakutou/engine/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/openkakutou/engine/compare/v2.1.1...v2.2.0
[2.1.1]: https://github.com/openkakutou/engine/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/openkakutou/engine/compare/v2.0.1...v2.1.0
[2.0.1]: https://github.com/openkakutou/engine/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/openkakutou/engine/compare/v1.0.0...v2.0.0
[1.0.0]: https://github.com/openkakutou/engine/compare/v0.8.0...v1.0.0
[0.8.0]: https://github.com/openkakutou/engine/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/openkakutou/engine/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/openkakutou/engine/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/openkakutou/engine/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/openkakutou/engine/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/openkakutou/engine/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/openkakutou/engine/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/openkakutou/engine/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/openkakutou/engine/releases/tag/v0.1.0
