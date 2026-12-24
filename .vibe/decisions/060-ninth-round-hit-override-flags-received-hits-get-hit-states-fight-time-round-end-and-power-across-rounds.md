---
date: 2026-12-23
status: accepted
---
# Ninth round: HitOverride flags, hits received, the get-hit states, fight time, the round's end and power across rounds
**Context:** items 101, 096, 102, 099, 104 and 095, after decision 059. Each item was checked against v2.101.0 first, the Ikemen GO lines (commit `54d4148a`) were read again, then a small test was seen failing, then the fix. `-update-samematch` was not run: the digests that change are listed below, the reference file is not updated.

## Item by item

| Item | Still true at v2.101.0 | Ikemen GO | The engine did | Now |
|---|---|---|---|---|
| 101 | The state types of a slot against the attacker's, and the state entered at the next action: done by 059 (`TestHit_HitOverrideStateTypeIsTheAttackersNotTheDefenders`, `TestHit_HitOverrideStateIsEnteredAtTheFightersNextAction`), closed | | | |
| 101 | `forceguard` makes a guard of any hit it catches | `if hitResult > 0 { if ho.forceguard { hitResult = 2 } else { hitResult = 1 } }` (char.go:11582-11589) | only kept a guard that was already one | a caught hit is a guard exactly when `forceguard` is set |
| 101 | `guardflag`, `guardflag.not` | the slot is skipped when `ho.guardflag & hd.guardflag == 0` or the attacker is unguardable, or `ho.guardflag_not & hd.guardflag != 0` and it is not (char.go:11551-11558) | not read | read (`HitOverride.GuardFlag`, `GuardFlagNot`) |
| 101 | `missonoverride` | a caught hit returns 0, a miss (char.go:11555-11558) | not read | `HitDefParams.MissOnOverride`, the hit misses |
| 101 | `forceair` | a hit (not a guard) puts the fighter in the air before the get-hit state is chosen (char.go:11574-11581) | not read | the defender enters 5020 |
| 096 | `receivedDmg` of a hit: done by 059; of `LifeAdd`, a fall's damage and `TargetLifeAdd` | `lifeAdd` adds `min(life, loss)` (char.go:8954), `hitFallDamage` and `targetLifeAdd` call it (9574, 8662) | only a hit's | all of them |
| 096 | `receivedHits` | `+= numhits` at a hit no HitOverride caught and whose type is not none for the stance, the combo count of the side the same (char.go:12082-12085); both reset when the fighter guards in a hit state or leaves it (12646-12649, 12676-12680) | none, the combo count added 1 | `Context.ReceivedHits`, the `ReceivedHits` trigger, `HitDefParams.NumHits` (default 1) for both counts |
| 102 | KO fall of a plain hit, the WinMUGEN attacker's pause one tick shorter, commands buffering in the hit pause, `forcestand` | char.go:12012-12019, 14262-14266, 13977-13986 | done (`TestTick_AHitTakingTheWholeLifeMakesTheDefenderFallWithTheKOVelocities`, `TestTick_LandedHit_FreezesAWinMugenAttackerOneTickLess`, `TestCommandExtraTime_IsOneInTheHitPauseAndOneMoreForAWinMugenCharacter`, decision 059), closed | |
| 102 | a trip, a hit on a fighter lying on the ground | 5070, 5080, any other stance (a lying fighter off the ground, an unchanged type) 5020 (char.go:13174-13200) | 5000/5010/5020 for a trip, no state for a lying fighter | `getHitState` as Ikemen GO |
| 102 | the power a ReversalDef gives | the reverser gets `hitgetpower` of the ReversalDef (char.go:14275) | none | `getpower`, by default the damage's share |
| 099 | the tick of a KO counts as fight time | the step after the KO adds to the round time while `intro` is 0, then `intro` goes below 0 (system.go:3377-3391) | the round timer stopped with the clock | `RoundProgress.CountsTime`; a round ended by time adds nothing |
| 099 | a way to know the coming tick is in the fight | | the game ran the clock's step itself | `RoundRunner.InFightAfterStep`, `TeamRunner.InFightAfterStep`, `TickResult.FightTime`, `TeamTickResult.FightTime` |
| 104 | `over.hittime` | `roundNoDamage` (system.go:1887): done by 103 (`round.Timings.OverHitTime`, `Clock.NoDamage`, tests in `poweroverround_test.go` and `target_test.go`), closed | | |
| 104 | `over.forcewintime` | char.go ... system.go:2526, 3444, 3541; fightscreen.go:3309, 3445 | always 900 | `round.Timings.OverForceWinTime` (0: 900) |
| 104 | found by the recording of item 095: the round's end | `roundOver` is `intro < -(over.waittime + over.time)` (system.go:1977-1979) | `-(over.waittime + over.wintime + over.time)`: the next round came `over.wintime` ticks late | as Ikemen GO |
| 095 | power in round 2 | reset in round 1 only (system.go:4425-4435) | zeroed by `match.NewMatchState` at every round | `round.ResetRound` keeps the supplied power after round 1, `RoundRunner.NextRound`, the WASM `resetRound` carries the session's |

Decision 015 is superseded for later rounds: `NewMatchState` still forces 0 (a match and its round 1), `ResetRound` gives a later round the power it is supplied.

Tests (each seen failing first, except where a line says otherwise): `TestHit_ForceGuardGuardsAHitTheDefenderCouldNotGuard`, `TestHit_HitOverrideGuardFlagsChooseTheHitsItCatches`, `TestHit_MissOnOverrideMakesTheHitMissWhatTheOverrideCatches`, `TestHit_ForceAirSendsTheDefenderToTheAirGetHitState`, `TestHitOverride_ReadsForceAirAndTheGuardFlags`, `TestHit_NumHitsAreTheHitsReceivedAndTheCombo`, `TestHit_HitCaughtByAnOverrideIsNoReceivedHitNorComboHit`, `TestHit_ReceivedDamageCountsLifeAddAndFallDamage`, `TestUpdateActionFlags_ReceivedDamageAndHitsEndWithTheHitOrAGuard`, `TestHit_TripGoesToTheTripStateAndAHitOnALyingFighterToTheLyingHitState`, `TestReverse_GivesTheReverserItsGetPower`, `TestRoundRunner_TheStepAfterAKOCountsOnTheRoundTimer`, `TestTeamRunner_TheStepAfterAKOCountsOnTheRoundTimerAndInFightAfterStepFollowsTheClock`, `TestClock_AFighterNeverSettled_IsForcedToThePosesAfterTheWrittenForceWinTime`, `TestClock_KOThenPosesThenRoundOver`, `TestResetRound_ZeroesPowerInRound1AndKeepsTheSuppliedPowerLater`, `TestRoundRunner_NextRoundKeepsEachFightersPower`, `TestRunEngine_ASecondRoundKeepsThePowerAndStartsTheIntroAgain`. Seen passing at once (the code they cover was written before them, to give them something to compile against): `TestRoundRunner_TheStepAfterATimeoutCountsNothing` (a guard that nothing was added to a round ended by time), `TestRoundRunner_InFightAfterStepIsWhatTheStepReaches`, the `CheckSetup` cases of `over.hittime` and `over.forcewintime`, `TestRunEngine_LifeOverridesApplyToRound1Only`. The smoke test of the WASM build now asserts the power carried by `resetRound` (it asserted a reset to 0).

## Recordings (identical frames before the first difference)

The 53 recordings of the earlier rounds (`p116/real`, `p117`, `p117-r7`) give the same line before the round and after each item (a script compares them all with the binary built from the code at that point): the same first divergence for the nine that already had one (`m-ashr`, `m-sagat`, `s21a`, `s22a`, `s23a`, `aino2`, `dphoenix`, `sagat`, `simulskip`, `baiken`), identical for the others. None of them has a trip, a hit on a lying fighter or a second round, so they do not show the items; the two new ones do.

| Recording | Before | After |
|---|---|---|
| `m104`: Dark Phoenix against Kung Fu Man, `over.forcewintime 20`, `over.hittime 25` (no input after frame 860) | 843 of 1000 (the life lost between 10 and 25 ticks after the KO) | 914 of 1000, the 914 of the real program; the engine plays one frame more at the round's end, as for `dphoenix` |
| the same with `over.hittime` only | | 870 of 1000: RoundState 3 against 4 at tick 871, the wait for the fighters at rest |
| `m095`: Kung Fu Man against himself, two rounds, `p2life 40` | not recordable (no second round) | the real program starts round 2 with the power of round 1 (52 and 26, `pow` of the dump), the engine too; its round 2 starts on the same ticks (646, 675, 786) after the fix of `roundOver` (691, 720, 831 before it) |

## Samematch digests that change (the reference file is not updated)

| Digests | First tick | Cause |
|---|---|---|
| `jojo`, `hiryu`, `naruto`, `sasuke` | 302, 241, 233, 227 | a hit of ground type trip on a standing fighter enters 5070, where it entered 5000 (without the 5070 branch all four pass) |
| `felicia` | 334 | a hit on a fighter lying in her state 990 (type L, on the ground) enters 5080, where she stayed in 990 |

The hit-override flags, the received hits, the fight time, `over.forcewintime`, the end of the round and the power of later rounds change none: those matches stop before a round's end. New fields of the runtime and the digest's `skips` carry each a reason (the digest would change at tick 1 for every match without them: `HitOverride`'s five fields, `ReceivedHits`, `Clock.leftFight`, `Timings.OverForceWinTime`, `RoundRunner.roundTimer` and `timings`, `TickResult.FightTime`, `TeamTickResult.FightTime`).

## What a host does
- A one-on-one match of several rounds calls `RoundRunner.NextRound()` (it keeps the power, the seed and the palette remaps); a host that builds a `MatchState` itself passes the power of the round before to `round.ResetRound`; the WASM `resetRound` needs nothing.
- The time a round was fought is the number of ticks with `TickResult.FightTime` (or `RoundRunner.Last.FightTime`), which includes the tick after a KO; `InFightAfterStep` replaces the host's copy of the clock's step.
- The lifebar's `over.hittime` and `over.forcewintime` go in `round.Timings` (`OverHitTime`, `OverForceWinTime`; a written value under 1 is 1, the zero value is the default).

## Not done
- **Dizzy.** The engine has no `DizzySet`, no dizzy points and no `Dizzy` state (the trigger reads false), so the rule that a dizzy fighter keeps its received damage has nothing to read; it comes with that feature.
- **Hit type none and `forceair`'s sign change.** The engine does not model a hit of type none (a negative `hitResult`), so the half of `forceair` that turns a hit into a no-effect hit (char.go:11575-11577) is not read, nor the `missonoverride` of a ReversalDef's grab (11553-11556) or a ReversalDef meeting a HitOverride.
- **A fall's damage and the defence.** `hitFallDamage` is `lifeAdd(-fall.damage, kill, absolute false)`, which divides by the final defence (char.go:9574, 8921); the engine's `HitFallDamage` does not.
- **The hit pause of a reversal against a helper, the KO's slow motion.**
- **`m095`, the replay in the real program after a KO.** The first difference (tick 285) is not the engine's: the winner's third punch, scripted for ticks 291 to 293, starts at tick 285 in the real program, so it reads the replay about 6 frames ahead of its logic ticks after the KO (round 2 starts its inputs about 65 ahead). The KO slowdown (`turbo`, system.go:2985-3005) is the likely cause; where the replay is read (`InputUpdate`, input.go:2794-2795) was not traced further. With the script shortened by 6 frames before that punch the first difference moves from tick 285 to 306. The recording is therefore not comparable after the first KO.

## Review round (same tree)
- **A KO in the tick the timer reaches 0** is decided in that step, so the next step is not fight time (`RoundProgress.CountsTime` is off when a timed round's timer is 0 at the start of the step, whatever the outcome); untimed rounds still count it (`TestRoundRunner_AKOInTheTickTheTimerReachesZeroAddsNoStep`).
- **`hitCount`** adds the HitDef's `numhits` (char.go:13125-13128), `Context.UniqHitCount` 1 per landed hit (14353) and `GuardCount` the `numhits` of a guarded hit (13129-13130); the `UniqHitCount` and `GuardCount` triggers read them, `HitAdd` adds to the first two (7821), `hitcountpersist` clears all three (`TestHit_HitCountsAddNumHitsAndGuardCountsGuards`).
- **`TargetLifeAdd` without `kill`** counts the life taken (limited to life - 1), not the value asked (`TestTargetLifeAdd_WithoutKill_CountsTheLifeTakenInReceivedDamage`).
- **The winner's input on the tick of the poses**: `inputWait` holds while `winposetime >= 0` (char.go:9536), and `winposetime` is 0 on the tick the poses are entered; the clock now frees the inputs one tick after `EventPoses` (`TestClock_InputWaitFromOverWaitTimeToThePoses`).
- Backlog items 125 (dizzy) and 126 (hit type none) written, `todo`.
