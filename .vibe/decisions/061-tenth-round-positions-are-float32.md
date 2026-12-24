---
date: 2026-12-24
status: accepted
---
# Tenth round: positions are float32, helpers made at their controller and run in the run order
**Context:** item 117, after decision 060 (released as v2.102.0). Two cases showed the camera 0.25 off for one tick: Baiken at frame 640, and the film of Kira against Kung Fu Man (cam.x at ticks 378, 388, 398: -20, -7 and 5.75 in Ikemen GO, -19.75, -7.25 and 5.5 in the game). `-update-samematch` was not run.

## Cause
Ikemen GO keeps positions and velocities in float32, and each addition rounds (`posUpdate`, char.go:10086-10112): Kung Fu Man walking back at 2.55 from x 70 is at 92.95002746582031 after nine steps (the recorded `x` of tick 378), where the engine summed float64 and held 92.95. The camera follows those positions and rounds its x to a quarter pixel, `ceil(x*4 - 0.5) / 4` (system.go:2957-2960), so a position that is exactly on a rounding tie gives -20 with the float32 sum and -19.75 with the float64 one. The edges easing itself (camera.go:560-600, `keepUp` with `rightestvel` = `vel * localscl * facing` in float32, char.go:12839-12851) is the same in both.

How it was found: the game's camera was run unchanged on an engine whose `physics.StepPushed` rounds each step to float32 (a scratch copy of both, the game's tree untouched): the film of Kira then matches on all 999 frames of the real program's dump. Rounding only the camera's inputs and arithmetic to float32 in the game fixed tick 378 and not 388: the accumulation in the engine is what matters.

## Fix
`physics.StepPushed` adds the velocity (as a float32) and the corner push to x, and the velocity to y, rounding each sum to float32 (`match.Float32`). Test: `TestStep_PositionsAccumulateInFloat32` (nine steps of 2.55 from 70 give 92.95002746582031, the recorded value).

## Recordings (53, identical frames before the first difference)
Only Baiken changes: 639 of 1310 before, 1310 of 1310 after. The other 52 give the same line (identical, or the same first difference as before). No frame lost. The film of Kira, `game-trace compare` with the game as it is, on the engine of this round: 999 of 1313 before the end of the real program's dump (377 before).

## The review round
- `p2facing` reads the attacker's facing as its own `p1facing -1` flips it (byf, char.go:11644-11656, only for a hit that is not a projectile's); a hit a HitOverride caught turns nobody and gives no `p1stateno` (char.go:12187-12190), and every hit that sets the get-hit variables, a guard included, first clears the pending turn (char.go:12168). A ReversalDef's hit result is -1, so its own `p1facing` flips nothing and its `p2facing` is read from the reverser's facing, asked for the next action like a hit's (`TestReverse_FacingsAreAskedForTheNextActionAndP1FacingTurnsNobody`). `PendingFacing` is hashed by the digest.
- A helper's power: under PowerShare it joined the team twice (`givePowerToRoot` and `settlePower`); it now only sets the player's power and the pool takes the change when it is settled. A helper made by a helper starts from its maker's power now, not from the player's at the start of the turn.
- One run order for every char, as Ikemen GO has: `runOrderOf` sorts the players and the helpers of every player by priority (runfirst 100, attacking 5, idle players 4, other players 3, idle helpers 2, other helpers 1, runlast -100), then by creation (players by id, helpers by `Helper.Born`); a helper made in the tick acts after all of them. It replaces the passes of `tickHelpers`. Cost: the player's turn became a closure of `tickSlots` and the helper's turn a function of its own; the helpers' own run order within a player no longer holds (the order is global), and `Helper.Born` is a field of the state.
- Found with the probes after that: Sagat's `projhit = 1` is `ProjHitTime(0) = 0`, and an id of 0 or less is any projectile (projTimeTrigger, char.go:6293-6304); the engine matched id 0 only. A projectile's hit also makes the getter a target of its owner (`c.addTarget`, char.go:12159), so `numtarget` is 1 after a Tiger Shot.
- Result: the Sagat probe match is identical for its first 1238 ticks (tick 2, then 439, 452 before this round), the Sagat recording without a probe for 1304 frames of 1520 (900 at the start of the round), the 53 recordings otherwise as before.

## Second review of the run order
- Under PowerShare the pool is settled after each helper's turn and the helper reads the pool first (`pullPower`), so a helper that acts before its own player no longer loses its power change.
- The helpers are ordered by one creation counter of the match, `MatchState.HelpersMade` and `TeamState.HelpersMade` (hashed, carried by the state), starting after the four player ids; the slot and serial arithmetic of `Helper.Born` is gone. Ikemen GO's own char id has the players first, which the counter keeps.
- After a helper's turn its snapshot in the player's `Helpers` and the player's entry in `Players` are refreshed, so the chars that act after it read it as it stands (`helper(id),var`, `NumHelper`, the root's variables a `ParentVarSet` set).
- `ProjHitTime(id)` and its siblings keep one last contact for the player, as `pcid`, `pctype` and `pctime` do: an id above 0 must be the last projectile's and the kind the last contact's (char.go:6293-6304).
- With these the Sagat probe match is identical to tick 1238 and the Ranko seed 34 probe to tick 453, as before: they were not what is left of those.

## Samematch digests that change (the reference file is not updated)
All nineteen, from the first walking step: `kfm-mirror`, `kfm_zss-mirror`, `kfm_zss-tag`, `felicia`, `morrigan`, `baiken`, `athena`, `amaterasu`, `naruto`, `sasuke`, `blanka` (tick 160), `kfm-simul`, `simul-corpus` (140), `demitri`, `ant-man` (155), `jojo` (157), `hiryu` (146), `naruto-sennin` (147), `rock-lee` (2). Cause for each: the positions are float32 sums. The state, life and power sequences are not what they check; the digest hashes the positions.

## The other stores of a position
Every store of a position rounds to float32 (`match.Float32`, `Position.Float32`): the push of the fighters and its clamps (push.go), the screen clamp and the corner push (tick.go), `PosAdd` and `PosSet` (statemachine/movement.go), `TargetBind`, `BindToTarget`-like holds and `BindToRoot` (target.go, helper.go), a projectile's step (projectile.go). Test: `TestApplyController_PosAdd_RoundsThePositionToFloat32` (70 plus 0.1 is 70.0999984741211). The 53 recordings and the Kira film are as after the first store.

## Recording the draws
The real program was recorded with a probe: a state -4 added to the characters in a scratch copy of the reference folder (`VarSet sysfvar(4) = random`, run before the other controllers every tick by every character, helpers included), and the debug dump read `sysFvar(4)` of both players and of the first player's helpers (`helperIndex(i)`). The engine plays the same match with the same probe, so the first tick at which a probe value differs, and the position of the values in Ikemen GO's generator (the sequence from the seed), say how many draws the real program made between two probes. The Lua module reads the seed through nothing else (`getRandom` would draw); building Ikemen GO with a print is impossible offline (it needs Go 1.27 and modules the machine does not have). The probe changes what the characters do through the draws it takes, in the real program and the engine alike.

## Causes found with it
| Case | Cause | Ikemen GO | The engine did |
|---|---|---|---|
| Sagat, every tick (one draw a tick more) | a helper that its maker's later Helper controller of the same tick counts: Sagat's gauge `triggerall = !NumHelper(8200)` with `ifelse(NumHelper(8100), roundstate > 1, ...)` | the new helper is in `sys.chars` at once (newHelper, char.go:7156-7172, 6162-6177) | made the helpers after the whole turn, so NumHelper(8100) was 0 and the gauge helper 8200 was made at tick 1 |
| the helper's header (item 5) | draws Random at its Helper controller (changeStateEx at the end of helperInit, char.go:7237) | before the controllers that follow | after its maker's turn: `Context.SpawnHelper` now makes it at the controller |
| Sagat 439 | a helper in an attack move type runs among the attacking players, before the idle ones (updateRunOrder, char.go:14012-14063): idle players 4, idle helpers 2, other helpers 1 | helper 6000 drew before the idle P2 | every helper after all the players: `tickAttackingHelpers` |
| Ranko against herself, tick 875 (seed 10) | the facing a hit asks for (`p2facing`, `p1facing`) is `getter.p1facing`, taken by `setFacing(p1facing)` after the fighter's next movement (char.go:12198-12205, 12591-12592); the real program shows facing 1 at the tick of the hit and -1 the tick after | at the end of the next action | at the hit: `Context.PendingFacing` |
| Ranko against herself, tick 510 (seed 11) | a helper's power is its player's (`powerOwner`, char.go:5814-5827): state 1112's header `poweradd = 50` gave the player 50 more | to the root | to the helper, lost: `givePowerToRoot`, and the header of a helper made in a turn |
| Ranko against herself, tick 217 (seeds 10 and 34) | `StateTypeSet` with `value` and no `statetype` (compiler_functions.go:3651-3662) | sets the state type | ignored it: Ranko's state 1020 stayed standing at AnimElem 4 |

Sagat: 900 identical frames became 909 (the probe match is identical to tick 451, was 2). Ranko against herself: the seeds 10 and 11 of a scan (Ranko against herself, random inputs, 60 seeds, 7 of them reach state 2505 in the engine) were recorded; seed 11 is identical on its 1313 frames (it differed at tick 510), seed 10 now differs at 1009 (a get-up timing, was 875), seed 34 at 602 (the same), seed 16 at 725 (a position). What is left is in item 117.

## The review round
- `p2facing` reads the attacker's facing as its own `p1facing -1` flips it (byf, char.go:11644-11656, only for a hit that is not a projectile's); a hit a HitOverride caught turns nobody and gives no `p1stateno` (char.go:12187-12190), and every hit that sets the get-hit variables, a guard included, first clears the pending turn (char.go:12168). A ReversalDef's hit result is -1, so its own `p1facing` flips nothing and its `p2facing` is read from the reverser's facing, asked for the next action like a hit's (`TestReverse_FacingsAreAskedForTheNextActionAndP1FacingTurnsNobody`). `PendingFacing` is hashed by the digest.
- A helper's power: under PowerShare it joined the team twice (`givePowerToRoot` and `settlePower`); it now only sets the player's power and the pool takes the change when it is settled. A helper made by a helper starts from its maker's power now, not from the player's at the start of the turn.
- One run order for every char, as Ikemen GO has: `runOrderOf` sorts the players and the helpers of every player by priority (runfirst 100, attacking 5, idle players 4, other players 3, idle helpers 2, other helpers 1, runlast -100), then by creation (players by id, helpers by `Helper.Born`); a helper made in the tick acts after all of them. It replaces the passes of `tickHelpers`. Cost: the player's turn became a closure of `tickSlots` and the helper's turn a function of its own; the helpers' own run order within a player no longer holds (the order is global), and `Helper.Born` is a field of the state.
- Found with the probes after that: Sagat's `projhit = 1` is `ProjHitTime(0) = 0`, and an id of 0 or less is any projectile (projTimeTrigger, char.go:6293-6304); the engine matched id 0 only. A projectile's hit also makes the getter a target of its owner (`c.addTarget`, char.go:12159), so `numtarget` is 1 after a Tiger Shot.
- Result: the Sagat probe match is identical for its first 1238 ticks (tick 2, then 439, 452 before this round), the Sagat recording without a probe for 1304 frames of 1520 (900 at the start of the round), the 53 recordings otherwise as before.

## Samematch digests that change (the reference file is not updated)
All nineteen (listed with the first tick in the report), by cause: float32 positions, from the first walking step (ticks 140 to 160); the helper made at its controller, from the first tick a helper is made (`felicia`, `demitri`, `jojo`, `simul-corpus` at tick 1, `rock-lee` and `blanka` at 2); an attacking helper running before the idle players (`morrigan`, `baiken`, `hiryu`, `amaterasu`: tick 17 where they were 160, 141, 145, 160 without it). Isolated by running the suite with each of those three changes off in turn; the later changes (`PendingFacing`, the helper's power, `StateTypeSet value`) were not bisected one by one and `naruto` (160 to 2), `sasuke` (160 to 141) and `ant-man` (155 to 153) moved with the lot.

## Not done
See item 117. Ranko seed 34 with the probe (`scan/r34t`): tick 454, the real program's first player keeps the value its probe wrote at tick 453 while the draws of the tick are the engine's; not explained.
