---
status: done
depends_on: [147]
---
# Every controller acts on the one its redirectid names

## Description
In Ikemen GO v1.0.0 nearly every controller takes a `redirectid` and then acts on the character it names (`getRedirectedChar`, src/bytecode.go:4858-4874, called by some 110 controllers). Here only a few do (`redirectable` and `redirectableResolved`, `statemachine/redirected.go`, and the controllers that read it by themselves): `VarSet` and `VarAdd`, for instance, write nothing in the one named. Found on 2026-12-31 while the variables of others were made to be written at once (item 146); no recorded match showed it.

Once a controller acts on another fighter at once (item 147), running it on the one named should be one mechanism for all, not a list to keep.

## Acceptance Criteria
- [x] A match of v1.0.0 recorded with `redirectid` on controllers of each family (variables, position and velocity, life and power, state, drawing, sound) is the same here, tick by tick
- [x] An id that names nobody does nothing, as in v1.0.0
- [x] No list of the controllers that take a `redirectid` has to be kept by hand, or a test fails when one is missing

## Done
Released in v2.143.0 (decision 081). Two matches recorded on Ikemen GO v1.0.0 (81c6da71) prove it, both in `game`, each fighter naming the other in turn:

- `probe-named`, 82 scenarios, 1,208 ticks out of 1,208 the same (75 of the 82 scenarios differed with v2.142.0): variables and maps, position and velocity, life and power, state and control, hits and get-hit variables, helpers, projectiles and explods, pauses, targets, tags. Scenarios 60, 61 and 81 name nobody (99999, a helper gone earlier in the tick, -1): nothing changes and no random number is drawn.
- `probe-named-seen`, 1,130 ticks out of 1,130 the same, for what the trace does not hold: `PlaySnd`, `SndPan`, `ModifySnd` and `StopSnd` compared by ear level (`ikemen-sound.txt`); `AfterImage`, `AngleDraw`, `Offset`, `PalFX`, `MakeDust`, `Text` and `ModifyShadow` compared by picture. The picture of `Trans` differs by the way `game` mixes a sprite with its alphas, redirectid or not (its item 141), not by the fighter changed.

Known from the source and unit tests alone, no recording: `chainid`, `freq`, `phase` and `yaccel` of `GetHitVarSet`; `Dialogue` without `force`; `ModifyReflection`; the effect of a `SuperPause` for another (`TestTick_SuperPauseForAnother_GivesPowerAtOnceAndTheEffectIsTheRunners`); a helper pushing in the tick it is made (`TestTick_HelperMadeInTheTick_PushesTheEnemySide`); of the nine types without `redirectid`, `AllPalFX`, `BGPalFX`, `EnvColor`, `ModifyStageBG`, `ModifyBGCtrl` and `Null` (`TestControllers_TheOnesWithoutRedirectIDRunWhateverItNames`).

The registry is the only list (`statemachine/redirect.go`): `TestControllers_ActOnTheOneNamed` fails when a type of it has no case, `TestControllers_RedirectIDIsResolvedForEveryType` when one does not read the id.

628 control fights: no winner changed, no new error; two fights differ, both closer to v1.0.0 (Mary (98), the hits of a reversal count in the combo; Robert (XIII), the power of a SuperPause is given at once). The cost of a tick is the same as v2.142.0's within the noise of three runs on a busy machine (`cmd/matchcost`, four characters). Left for later: items 151 and 152.
