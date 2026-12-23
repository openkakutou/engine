---
date: 2026-12-23
status: accepted
---
# Seventh round of random inputs: reversal frame, widths, pauses, helpers' keys, and nine new recordings
**Context:** item 117, after decision 055. The same inputs are played in the real Ikemen GO (commit `54d4148a`) and in the engine and compared frame by frame; each first difference was named with its line in the source (a Lua probe of the dump gave the real program's maps, helpers, camera and draws), then fixed with a test seen failing first. `-update-samematch` was not run.

## Causes fixed

| Cause | Ikemen GO | The engine did | What a player sees now |
|---|---|---|---|
| A fighter getting up from state 5120 has no reversal frame | system.zss assigns `map(_iksys_reversal_gothit) := moveType = H \|\| stateNo = const(...)`; the value of `:=` ends at the equality level (`expEqne`, compiler.go:5267-5270), so only `moveType = H` is assigned | `stateNo = 5120` counted too | Kung Fu Man against himself (two computers) no longer starts state 1110 on the tick he rises (619 then 1500 identical) |
| `P2BodyDist X` reads the widths a `Width` controller gave | `sizeToBox` adds `widthPlayer` to front and back (char.go:10503-10522), read by `bodyDistX` (9244-9276) | the stand or air box only | KFM's HitDef near/far choice (damage 90 or 85) |
| Widths are reset for every fighter before any acts | `actionPrepare` (char.go:12279, 12401-12406) from `charList.action` (14072-14078) | each fighter reset its own at its turn, so the first fighter read the other's of the tick before | same |
| A keyctrl helper with its own command list draws the computer's jam again | `commandUpdate` calls `InputUpdate` for it (char.go:13960-13969) on the player's `AiInput` (input.go:2786-2790): 10 more draws a tick | not drawn | Konoha against Kung Fu Man: 1500 identical (was 293) |
| A Projectile starts where its thrower stood as the controller ran | `commitProjectile` (char.go:7868-7875), the thrower moves after | after its move | Sagat's projectile 4 units too far ahead (632 to 900) |
| A written `time = 0` is a window of one tick | `is.ReadI32("time", &cm.maxtime)` (compiler.go:8737); input.go:2698 | character/cmd cannot tell it from no time and the engine read 15; the loader now marks it with a negative `Time` | the `CPU1..CPU50` commands of Baiken, Blanka (`F, B, F` with `time = 0`) no longer read true by hand |
| `TargetState` enters the target at once | `stateChange1` (char.go:6811-6815): the next controllers of the tick read the new number, previous number and time 0 | at the end of the fighter's turn | Felicia's throw (1601 to 1610) |
| A bind is placed once the binder has acted; the last one wins | `setBindToId`, `bindPos`, `updateBinding` (char.go:8604-8616, 10198-10260, 12736-12743); `bindToTarget` re-binds the target where it stands (8651-8656) | each bind moved the target at once | Felicia 1610: 1318 identical |
| Commands of a fighter a Pause holds are updated; the last `endcmdbuftime` ticks buffer them | `commandUpdate` runs for every character, `pausebuf` (char.go:13988-13999), `Command.Step` (input.go:2543-2559); `endcmdbuftime` read in setPauseTime/setSuperPauseTime (9384-9440) | frozen | a button held through a pause is no new press; `PauseRequest.EndCmdBufTime`, `TeamState`/`MatchState` `PauseEndCmdBufTime`, `SuperEndCmdBufTime` |
| The walk, jump, crouch and guard of a fighter are made before any acts | `actionPrepare` (char.go:12300-12345): `stateChange1` is done at once, the state is entered at the fighter's turn | at its own turn | the fighter acting first reads the other in its new state, time 0 (Blanka's `var(9) = enemynear,Time`) |
| `Pos X` is less the camera's, `PosSet x` is added to it | bytecode.go:2675-2676, 6377 | the stage place | Blanka's `fvar(15)`; Dark Phoenix's teleport (`Context.CameraPosX`) |

## Recordings (identical frames before the first difference)

| Recording | Before | After |
|---|---|---|
| KFM mirror, 10 seeds of the earlier rounds | identical | identical |
| KFM mirror, new seeds 41 to 44 | not recorded | 1317, 1315, 1315, 1314 of the same: identical |
| KFM mirror, new seed 45 | not recorded | 1258 (tick 1259, `Width` of the opponent in `P2BodyDist`) then identical (1311) |
| Two computers, KFM against KFM | 619 | 1500 of 1500 |
| Two computers, Konoha against KFM | 293 | 1500 of 1500 |
| Sagat (CVS2) against KFM | 631 | 900 of 1520 |
| Aino, Kira, C18, Akane | identical | identical |
| Aino 2, Dark Phoenix | up to the real program's dump (1293, 985) | same |
| Rock Lee against KFM | not recorded | 1310 of 1310 |
| Morrigan against KFM | not recorded | 1320 of 1320 |
| Felicia against KFM | not recorded | 1318 of 1318 |
| Baiken against KFM | not recorded | 639; 1308 of 1310 overall |
| Blanka (CVS2) against KFM | not recorded | 790 of 1316 |
| Demitri against KFM | not recorded | 999 of 1315 |
| Sasuke (Taka) against KFM | not recorded | 817; 1308 of 1314 overall |

32 recordings are compared (10 earlier and 5 new KFM mirror seeds, 2 two-computer matches, Sagat, Aino, Akane, C18, Kira, Hiryu, Aino 2, Dark Phoenix and 7 new characters); 25 are identical end to end, Aino 2 and Dark Phoenix up to where the real program's dump ends, and 5 differ (Sagat, Baiken, Blanka, Demitri, Sasuke).

## Review round (the same day)

| Point | Ikemen GO | Change |
|---|---|---|
| The `TargetState` note must not cut the match's shared `Players` | `refreshSnapshot` writes the fighter's entry after its turn into the table the others read | the note lives on `Context.TargetState` (`TargetStateNote`) and is applied by `target()`; `P2` takes it when the target is the enemy `Context.P2Slot` names; tested with a shared table of four |
| A written `time = 0` is a window of 0, not 1 | `curtime 0 < maxtime 0` is false, so the steps done are dropped on their tick (input.go:2698) | a negative `Time` is a window of 0 (a single-step command still completes, steps have no time limit); tested with `D, a` on two ticks |
| A computer's commands ignore the time of the whole command | `if ai { return }` (input.go:2694-2696), `ai` being `c.controller < 0` | `input.Rules.AI`, set from `AILevel > 0` (the player's and its helpers'); the rule of input.go:2593-2606 (a computer's helper reads only the commands with a "/") is not done |
| A bound target is placed after the binder is clamped to the screen | `xScreenBound` (char.go:12728), then `updateBinding` (12736-12743) | `applyTargetOps` returns the hold and the tick places the target after the binder's clamp |
| A `TargetDrop` after a `TargetBind`, and a bind of time 0, bind nothing | `targetDrop` (8808-8838, `gethitBindClear`), `setBindTime` (10192-10196) | the hold, the bind time and the velocity copy are cleared |
| `BindToTarget` gives the binder's velocity to the target | `bindToTarget` re-binds it (8644-8647), `updateBinding` (10246-10257) | the velocity copy is done for it too |
| The prepared change also shows the velocity the crouch stops | char.go:12322-12324 | `preparedChange.velocityX`; the air jump count (12317) is not shown, no trigger reads another fighter's |

## `samematch` moves
Ten matches differ from their digests; `-update-samematch` was not run. Found by turning one change off at a time:
- the written `time = 0` of the commands (baiken, jojo, naruto, blanka, first tick 1; with it off they come back to 487 for jojo and 293 for naruto (the reversal), 140 for blanka);
- the reversal after state 5120: hiryu 314, jojo 487, naruto 293;
- commands stepped for fighters a pause holds: demitri 236, amaterasu 327, naruto-sennin 219;
- the projectile's origin: felicia and simul-corpus (tick 1; with it and the written time off, felicia moves to 217, the `Width` read of `P2BodyDist X`);
- the prepared change of the basic actions: blanka 140 (with the written time off, blanka comes back to 235, not isolated further).
The new fields are on the skip list with their reasons (`samematch/hash.go`): `prepared`, `Helper.keys` and `jammed`, the two `EndCmdBufTime` of both match states, `PauseRequest.EndCmdBufTime`, `ProjectileSpawn.From` and `FromFacing`, `Context.P2Slot` and `Context.TargetState`.

## Left, named
- Sagat 901: Kung Fu Man's fast recovery from lying down draws differently from 821 (the real program draws one fewer at ticks 821 and 824, cumulative counts compared with the recorder's probe); Sagat's state 200 draws in the same tick (`random%4=0`, then `random%8>=4`) and its HitDef (`sparkno`). Order or short-circuit of the draws within a tick, not found.
- Baiken 640: the camera's x differs by 0.25 for one tick: the engine's positions are not float32 (P2 at 258.0000305 in the real program, 257.9999995 here), so the midpoint of the camera's edges falls on the other side of the quarter. A float32 port of the harness camera was written and dropped: it did not change the tick.
- Blanka 791: Blanka's HitOverride (`stateno = 4000`, `attr = SA, AA, AP`) catches the hit in the real program and not here; its variables are identical until 576 (`var(52)`, not looked into).
- Demitri 1000 (4120 against 154) and Sasuke 818 (5000 against 5010): not looked into.
- `ExplodVar(pos x)`, `ProjVar(pos x)` and the explod `postype` do not subtract the camera; `Context.Players` snapshots do not show the prepared state change; the `ID` of Target* controllers is not read.
- `WidthPlayer` is not rescaled between localcoords.

## Before the release (2026-12-23)
The 628 matches of the collection run without a new error; 390 play differently from v2.98.0. The digests of ten matches were replaced: felicia, baiken, jojo, naruto, blanka, simul-corpus, demitri, naruto-sennin, hiryu, amaterasu.
