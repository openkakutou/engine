---
date: 2026-12-23
status: accepted
---
# Eighth round of random inputs: the HitOverride's count, its state entry, and forcestand
**Context:** item 117, after decision 057. The same inputs are played in the real Ikemen GO (commit `54d4148a`) and in the engine, frame by frame (recordings of the earlier rounds, `ikemen.jsonl` and `ikdbg.jsonl` of each match). Each first difference was read to its line in the source, then a small test was seen failing, then the fix. `-update-samematch` was not run.

## Causes fixed

| Recording | Cause | Ikemen GO | The engine did |
|---|---|---|---|
| Blanka 791 | A HitOverride slot counts down when the fighter next acts | `actionPrepare` counts the hitby and HitOverride timers before the state controllers (char.go:12365-12381); the hit detection of the tick that wrote a slot of `time = 1` still finds it | counted it down at the end of the fighter's own turn, before the hit detection: a slot of time 1 caught nothing. Blanka's State -2 (`time = 1`) |
| Blanka 791 (then) | The state of a HitOverride is entered when the fighter next acts | `stateChange1` at the hit (char.go:13208-13211), the animation changes at `stateChange2` | entered it at once: animation 4000 one tick early |
| Demitri 1000 | The get-hit change is made before the HitOverride's | char.go:13176-13197 (5000, 5010 or 5020, or 150, 152, 154) then 13205-13211: the state it sends to reads the get-hit state as `prevstateno` | the previous state was the one before the hit: Demitri's 4120 `LifeAdd` of `ifelse(prevstateno = 5020, ceil(var(46)*.067), ...)` gave 10 where Ikemen GO gave 2 |
| Sasuke 818 | `forcestand` | `ifierrset(&hd.forcestand, Btoi(hd.ground_velocity[1] != 0))` (char.go:972), a crouching getter becomes standing before the get-hit state (13180-13184) | read no `forcestand`: Kung Fu Man in 11 went to 5010, not 5000 |

| review | HitOverride matching | the S, C, A of a slot is compared with the attacker's state type, or the projectile HitDef's own (char.go:11540-11549) | the defender's |
| review | `forcestand` and `forcecrouch` | only on the way to 5000, 5010, 5020 (char.go:13134, 13180-13184): not with `keepstate`, not into a custom state, after the slot was chosen | before the slot was chosen |
| review | a crouching fighter the hit knocks out | enters 5000 unless `noko` (char.go:13186-13195) | 5010 |
| review | a HitOverride to a state the character lacks | enters it empty (stateChange1, char.go:6880-6887) | stayed where it was |
| review | a later hit of the tick no slot catches | the slot stays (`hoverIdx`, char.go:11566, 12985): the get-hit change, then the override over it (`Context.HoverSlot`) | undid the earlier catch |
| review | a hit into a custom state (`p2stateno`) | `prevstateno` is 5080, 5070, 5000, 5010 or 5020 by stance (char.go:13147-13162) | the state before the hit |
| review | `ReceivedDamage` | each life loss once (char.go:8954), kept state included | `PendingHitDamage`, every hit of the tick, counted again by the next |
| review | `ComboCount` | the side's count, added at the hit, read the tick after | the maximum over defenders, two ticks after |
| review | counter hit | the defender's move type as the tick began | at the hit |
| review | HitBy and NotHitBy timers | counted only outside the hit pause, as the HitOverride ones (char.go:12349-12372) | counted in it |

Tests: `TestHit_HitOverrideOfTimeOneWrittenThisTickCatchesTheHitOfThisTick`, `TestHit_HitOverrideLeftByAnEarlierTickCatchesOnlyIfItHasTimeLeft`, `TestHit_HitOverrideStateIsEnteredAtTheFightersNextAction`, `TestHit_HitOverrideStateReadsTheGetHitStateAsItsPreviousState`, `TestHit_ForceStandSendsACrouchingDefenderToTheStandingGetHitState`, `TestParseHitDef_ForceStandDefaultsToAGroundVelocityInY`, and for the review points `TestHit_ForceStandLeavesAFighterWhoseHitOverrideKeepsItsState`, `TestHit_HitOverrideStateTypeIsTheAttackersNotTheDefenders`, `TestHit_ReceivedDamageCountsAHitTheOverrideKeepsOnce`, `TestHit_CrouchingFighterKnockedOutEntersTheStandingGetHitState`, `TestHit_HitOverrideToAStateTheCharacterLacksStillChangesTheState`, `TestHit_P2StateNoHitReadsTheGetHitStateAsPreviousState`, `TestHit_ComboCountIsReadTheTickAfterTheHit`, `TestHit_CounterHitReadsTheDefendersMoveTypeAtTheStartOfTheTick`, `TestHit_HitByTimerHoldsThroughTheHitPause`, `TestHit_LaterUncaughtHitOfTheTickKeepsTheEarlierOverride` (each seen failing first).

## Recordings (identical frames before the first difference)

| Recording | Before | After |
|---|---|---|
| Blanka (CVS2) against KFM | 790 of 1316 | 1316 of 1316 |
| Demitri against KFM | 999 of 1315 | 1315 of 1315 |
| Sasuke against KFM | 817 of 1314 | 1314 of 1314 |
| Baiken against KFM | 639 of 1310 | 639 (unchanged, see below) |
| Sagat (CVS2) against KFM | 900 of 1520 | 900 (unchanged, see below) |
| Felicia, Morrigan, Rock Lee, KFM seeds 41 to 45, two computers (aikfm, aikonoha), Aino, Akane, C18, Kira, the 13 KFM recordings of item 116 | identical | identical (Aino 2 and Dark Phoenix still end at 1293 and 985, the real program's dump) |

## Samematch digests that change (the reference file is not updated)

| Digests | First tick | Cause |
|---|---|---|
| `kfm-mirror`, `kfm_zss-mirror`, `kfm-simul`, `felicia`, `demitri`, `jojo`, `athena`, `amaterasu`, `naruto`, `naruto-sennin`, `rock-lee`, `blanka` | 217 | Kung Fu Man's blocking state 1300 (`HitOverride`, `time = 8`) now lasts one tick longer: the slot is counted down when he next acts |
| `morrigan`, `hiryu` | 200 | a HitOverride written every tick by a State -2 (`time = 1`) is still in the slot the tick it was written, where it was counted to 0 at once |
| `simul-corpus` | 191 | a hit caught by a HitOverride: the state is entered when the fighter next acts and reads the get-hit state as its previous state |
| `kfm_zss-tag` | 203 | `lifebarAction` of `tag.zss` (partner change) is now an event, no longer an unsupported controller |

`forcestand` changes none of them (the same list with it switched off). The causes of the first review round were found by putting the old code back for each alone and seeing the match pass; the list and first ticks did not change with the ten review fixes, which were not bisected one by one.

## Not done
- **Ranko against herself (tick 970 on).** No recording of the match exists in the scratch folders of the earlier rounds and none was made. Read in Ikemen GO: a hit by another char resets the bind only when the hitter is the binder (`getter.bindToId == c.id`, char.go:11670, 11927: a helper is not its player), so the player's `TargetBind` still holds P2; the velocity is copied to a bound char each tick only while the binder still has it in `targets` (`updateBinding`, char.go:10246-10257), and `dropTargets` keeps a target in a hit move type (`2505` is `movetype = H`, ranko_S.cns:1967) unless `stchtmp`. Nothing read says what the real program does to the VelSet of 2505: a recording of the match, then a probe of `bindTime` and `bt.targets` at tick 970, is needed before a change.
- **Homer's first tick.** Not looked into: needs the draws of tick 2 of the real program (the recording of the film of 2026-12-23 is not in the scratch folders).
- **Sagat 901.** The engine draws two numbers more than the real program (the tick-821 PlaySnd of state 200, `value = 10,(random%8>=4)`, drawn by `applyPlaySnd` after a trigger `random%4=0` that held, and tick 824's HitDef `sparkno = s7100+(random%8)`); why the real program does not is not found: both are written as Ikemen GO's compiler reads them (`paramPrefixValue`, compiler.go:6485-6520 evaluates them at the run), and the engine's order of the draws of the tick (7 of the negative states, 1 of a helper) was not compared with a probe of the real draws of the tick. Left.
- **Baiken 640.** The camera is 0.25 off for one tick: the engine's positions are not float32 (item 117); a type change through the whole engine, not done.

## Before the release (2026-12-23)
The 628 matches of the collection run without a new error; 87 play differently from v2.99.1. FarmerZ2, whose State -2 writes `HitOverride stateno = 1100, time = 1` and dies there, now dies of the first hit as it was written to. The digests of the sixteen matches listed above were replaced.
