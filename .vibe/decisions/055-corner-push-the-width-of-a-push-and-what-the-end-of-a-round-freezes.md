---
date: 2026-12-23
status: accepted
---
# Sixth round of random inputs: the corner push, the push width, and what the end of a round freezes
**Context:** item 117, after decisions 046 to 054. The same recorded inputs are played in the real Ikemen GO (commit `54d4148a`, `~/.cache/ikemen-go-ref/src`) and in the engine and compared frame by frame; each first difference is found in the source or in an instrumented run, fixed with a test seen failing first, and every recording run again. Decision 054 left the corner push (C18 903, Aino 2 1078), Akane 1028 and Dark Phoenix 844.

## Causes fixed

| Cause | Ikemen GO | The engine did | What a player sees now |
|---|---|---|---|
| The attacker is pushed back by a fighter at the screen's edge | the hit sets `mhv.cornerpush_veloff` to the HitDef's `ground`, `air` or `down` value (`guard`, `airguard` for a guarded hit) of the stance of the fighter hit, times the attacker's facing, and `cornerpush_velmul` (char.go:12247-12273); each tick the attacker acts, `checkCornerPush` finds the fighters it hit last, and when one stands at the edge (its next position beyond `sys.xmin` or `sys.xmax`, screen-bound, shake over for an Ikemen GO attacker) the distance, less what that fighter still moves to reach the edge, is added to the attacker's position (9982-10070, 10076-10147); the distance is then multiplied by `velmul`, a negative one being the friction of the fighter hit, and ends under 1 | the parameters were read as known and nothing used them | C18 and Aino 2 are not 8.8 or 11.7 off the tick after the hit; every character that hits a fighter at the edge is pushed back |
| The defaults of the corner push depend on the character | a MUGEN character (no `ikemenversion`, `legacy.cornerpushdefaults` not above 0) takes 1.3 times `guard.velocity` for a ground attack, 0 for an attack in the air, and a multiplier of 0.7; an Ikemen GO one the ground velocity and -1; the other four groups take the ground's (char.go:977-1021) | | `combat.HitDefParams.CornerPush(legacy, airAttr)` |
| The `Width` controller's `player` and `value`, and `Height`, change the push box | `widthPlayer` and `heightPlayer` add to the size box (`sizeToBox`, char.go:10503-10522) and are reset when the next action begins (12401-12406) | only `edge` was read | two fighters 30 apart are pushed 5 each while Kung Fu Man's 1200 gives `value = 10,0` (Akane, tick 1028) |
| Power does not change once the round is decided | `setPower` returns while `sys.intro < 0` (char.go:9019-9024) | a KO'd fighter hit again by a multi-hit move gained its power at each hit | Aino 2 at tick 1290: 1107, not 1125 |
| Fighters alive lose no life in a window after the decision | `lifeSet` returns for an alive fighter while `-over.waittime <= sys.intro <= -over.hittime` (`roundNoDamage`, system.go:1887-1889; char.go:8960-8962); `over.hittime` is 10 by default (fightscreen.go:3307) | the life went down | Dark Phoenix's helper hit Kung Fu Man at tick 843: his life stays 830, he shakes (844) |
| RoundState 4 waits for a fighter without life to be over_ko | the clock holds while an actively fighting player is not `SCF_over_alive` or `SCF_over_ko` and not in control, idle and standing; `over_ko` is set once state 5150 is reached (system.go:3446-3460; char.go:12807-12809) | a fighter at 0 life was at rest | RoundState 4 comes at tick 909, not 902 (Dark Phoenix) |

New: `physics.StepPushed` (`StepIn` is `StepPushed` with no push), `Context.CornerVelOff`, `CornerVelMul`, `CornerDist`, `CornerMul`, `WidthPlayer`, `HeightPlayer`, `RoundNoDamage`, `OverKO`, `GetHit.StrikerSlot`, `StrikerSerial`, `ByProjectile`, `round.Timings.OverHitTime`, `Clock.NoDamage`, `RoundProgress.NoDamage`, `HitDefParams.CornerPushVelOff`, `CornerPushVelMul`, `HasCornerPushVelOff`, `HasCornerPushVelMul`; the `Height` controller is read. Every one is added, nothing is renamed or removed.

## Review round (the same day)

| Point | Ikemen GO | Change |
|---|---|---|
| The push takes the facing at the hit | `p1facing` is set at the hit and applied later (char.go:12194-12197, 12253, 12591) | `setCornerPush` is given the facing before the turn |
| Any HitOverride that catches a hit or guard gives no push | `getter.hoverIdx >= 0` returns before the corner push (12187-12190) | not set when `caught`, not only for keepstate |
| `NoCornerPush` of this tick | read in `posUpdate` after the states ran (10039, 12430-12434) | `tickFighter` zeroes the distance after the states; the multiplier stays |
| `Width`, `Height` and the edge width last through a hit pause | reset only by an action outside it (12349, 12401-12406) | reset only when `HitPause` is 0 |
| Target operations in the no-damage window | `TargetLifeAdd` ends in `lifeSet` (8660-8662, 8961-8964) | the hold is inside `applyTargetOps` (players' and helpers') |
| The cheated command is drawn among the names of `data/common.cmd` too | the config's `Common.Cmd` is appended to every character's command text (compiler.go:8621-8634): kfm has 40 names, not 34 | `FighterProgram.CommonCommandNames`, read by one-on-one loaders without appending the commands; the Tag loader had them already |

## The computer's button jamming
Ikemen GO draws the keys of a computer (`AiInput.Update`, input.go:1954-1997) from `sys.randseed` with `Rand`, in `InputUpdate` (2787-2790), which `commandUpdate` calls for each player right after its cheated-command draw (char.go:13935-13944): player 1's cheat, player 1's jam, player 2's cheat, player 2's jam, each tick while `sys.intro` is 0 and nothing else. `input.AIJam` is that code, `FighterRuntime.JamAI` asks `Tick` to run it in that place for a fighter with an `AILevel` and use its keys in place of the input; `differential.Match.AI` sets both for a recorded computer (record.sh passes `-p<n>.ai`). Checked on the real program: Kung Fu Man against himself at level 8 (1,500 ticks), the directions the jam holds predicted from seed 1234 by an independent script equal the commands the real program reports as held in 236 of 236 ticks (208 to 330), only for the order above and a start at tick 208. The recorder's `getRandom` probe draws one number a tick: a recording made with it (`RND`) is a different match; the comparisons use recordings without it.

Kung Fu Man against himself: 619 frames identical, then P1 enters state 1110 at tick 620 in the engine and not in the real program: P1 rises from 5120 into state 0 with control on that tick, `upper_y` is the cheated command (the real program reports it true at 620), and the reversal frame of system.zss (`State +1`, `runState{-1}`) which the engine runs does not change the state there in the real program; not found. Konoha against Kung Fu Man: 293 identical, then P2 holds down-forward at 294 in the engine and not in the real program: her states draw `Random` numbers the engine does not draw at the same places (not looked into).

## Results (identical frames before the first difference, recordings in `p117`)

| Character | Before (decision 054) | After | Cause |
|---|---|---|---|
| Aino | 1311 of 1311 | 1311 of 1311 | none |
| Aino 2 | 1077 (tick 1078) | the 1293 frames the real program dumped | corner push (1078), power after the round (1290) |
| Kira | 1313 of 1313 | 1313 of 1313 | none |
| C18 | 902 (tick 903) | 1312 of 1312 | corner push |
| Akane | 1027 (tick 1028) | 1313 of 1313 | `Width` push box |
| Dark Phoenix | 843 (tick 844) | the 985 frames the real program dumped | power after the round and life window (844), over_ko wait (902) |
| Kung Fu Man against himself, two computers at level 8 | not recorded | 619 (tick 620) | button jamming and common.cmd names (208 to 619); reversal frame (620) |
| Konoha against Kung Fu Man, two computers | not recorded | 293 (tick 294) | her draws |

The recordings of seeds 21, 31, 33 to 36 and `m-kfmr` (item 117) are also identical end to end now (1,310 to 1,320 frames each); the recordings of Aino 2 and Dark Phoenix stop at 1293 and 985 frames in the real program, the engine's trace goes on. Sagat against Kung Fu Man stays at tick 632 (see "Left").

## `samematch` moves
`-update-samematch` was not run. With every cause on, three matches of the 24 differ from their committed digests: jojo (first tick 239) by the `Width`/`Height` push widths (with those off all 24 are green, checked before the review round), athena (471) and blanka (180) by the widths kept through a hit pause (with the hit pause resetting them as before, only jojo remains). The corner push, the power and life of the end of a round, the over_ko wait, the jam and the common command names move none: the program is not in the digest and no match sets an `AILevel`. The new fields read by the digest only through what they move are on its skip list with their reasons (`samematch/hash.go`).

## Left, named
- Sagat 632: Kung Fu Man guards the projectile of Sagat's helper in Ikemen GO at tick 632 (state 150), not in the engine (130). At the tick the engine's projectile is at x 113.61, y 88, with the box of animation 6011 (`Clsn1 = 22,-6,40,6`) scaled by Sagat's `size.xscale` 0.8333: its left edge is 131.94; the highest boxes of Kung Fu Man's animation 130 reach 130.3 (his x 119.33, facing left): 1.64 short. The hit needs the left edge at 130.3 or below: a scale of 0.7586 or less, or the projectile 1.64 or more farther back (111.97 or less). The real program's projectile position is not in the Lua module and no screenshot was measured; not found.
- `pausebuf` (commands buffered during a Pause or SuperPause, char.go:13976-13990) needs `endcmdbuftime` of the two controllers (read and ignored) kept on the match, and the pause-held fighter's command update: not done.
- The two computers' first differences above (Kung Fu Man 620, Konoha 294). The jam of a helper with its own command list (keyctrl) is not drawn.
- The corner push of a striker found by slot order, not run order, when one char hit several players of a team match; a push by a helper is the helper's own; `redirectid` of `Width` and `Height`.

## Before the release (2026-12-23)
The 628 matches of the collection run without a new error; 440 play differently from v2.96.0, two computers each: the corner push touches every character that hits at the edge. The digests of jojo, athena and blanka were replaced.
