---
date: 2026-12-23
status: accepted
---
# Fifth round of random inputs: what helpers do and see, redirections, the animation step, the KO hit, the common fightfx
**Context:** item 117, after decisions 046 to 053. The same recorded inputs are played in the real Ikemen GO (commit `54d4148a`, `~/.cache/ikemen-go-ref/src`) and in the engine and compared frame by frame, then field by field with the richer dump of decision 051; each first difference is found in the source or in an instrumented run, fixed with a test seen failing first, and every recording run again. The order of the round was Dark Phoenix 335, Akane, Kira 948, C18 903, Aino 2 1078; Akane and Kira were found to be the same defect, and C18 and Aino 2 the same cause, which is not fixed (see "Left").

## Method added this round
- The Lua module of the recording can read a player's helpers one by one with `helperIndex(k)` and dump their id, state, time, position, animation and `moveContact`; the engine side prints the same for `Runtime.Helpers`. Dark Phoenix's three feathers were found that way: the same ids in the same states at the same times, but not at the same height, and not touching at the same tick.
- A dump of the engine for a fighter that is not the one acting reads its `Context`, which lags by one tick on `HitPauseTime` and `numTarget`; those two differences of the dump (`hp`, `pt`) are not differences of the match.
- The draws of the random generator per tick (decision 051) told Dark Phoenix's missing draws: the engine drew 0 where Ikemen GO drew 2 at tick 439, the `random` of an Explod it had refused to make (see the common fightfx).

## Causes fixed

| Cause | Ikemen GO | The engine did | What a player sees now |
|---|---|---|---|
| All the helpers that touch hit | hit detection runs for each char, helpers included, and a hit adds its damage and power to the getter's (`hitDetectionPlayer`, char.go:14122-14376; `ghv.damage +=`, 11977) | `hitWithHelpers` stopped at the first helper that hit, the next one hit a tick later | Dark Phoenix's three feathers hit together: 6 life, not 2, 2 and 2 over three ticks (tick 335) |
| A helper stands where its player stood when its `Helper` ran | `helperInit` places it from `c.pos` at the controller (char.go:7214-7215, `helperPos` 7249-7259); the player moves after its states (`posUpdate`, actionRun, 12583) | from the player's position when its tick ended | a helper made by a jumping or dashing player is not one step off; Dark Phoenix's feathers made in a jump kick (tick 689) |
| A helper's boxes are scaled by its player's `size.xscale` and `size.yscale` | `clsnScaleLocal` takes the animation owner's, the helper's own only with `ownclsnscale` (char.go:8070-8082; bytecode.go:6275-6276); the helper's `size.*` draws it | the helper's own | a feather made with `size.xscale = .3` has the box of the player's 1, and hits 4 ticks before (tick 689 to 788) |
| An `F` animation the common fightfx lacks makes no explod | `commitExplod` makes an explod with no animation invalid (char.go:7385-7394, `setAnim` 2047-2085), after the `random` of its parameters has drawn (bytecode.go:6843-6851) | made it, counted it in `NumExplod`, and a gate such as `numexplod(701) <= 5` closed on explods Ikemen GO never had: Dark Phoenix's `F700` and `F701` (tick 439 and 788) | the same explods, the same draws |
| A hit that takes the whole life is a KO | the getter falls with `fall.animtype` unless `nokofall`, and gets the KO velocities of its constants unless `nokovelocity`; a helper never (char.go:12012-12055, 3872-3877) | the hit was an ordinary one: no fall, the knock-back unchanged | the fighter that loses its last life is thrown as in Ikemen GO (animation 5030, x -5.5 for -3) |
| The animation steps when the tick ends | `Char.tick` runs after every action and hit (char.go:13050-13061) | stepped it inside the fighter's own tick, so an enemy or a helper acting after it read its next element | Kira's intro helper `root,Animelem = 18` reads it one tick later (tick 140 to 141) |
| `command = "name"` through a redirection reads that fighter's commands | `c.command(pn, i)` on the redirected char (char.go:5671-5682) | the snapshot of a fighter carried no commands: `root,command` and `p2,command` were false | Kira's and Akane's keyctrl helpers see their player's keys, set its `var(58)` and destroy themselves |
| A helper's `ParentVarSet` is at once | writes the parent's variable as it runs | queued until the helper's tick ended | the `DestroySelf` of that helper, whose trigger reads `root,var(58)`, comes in the same tick (Kira, tick 320) |
| `RoundState` and the round clock are the match's | `sys.roundState()` (system.go:1908) | read 0 through a redirection: `root,RoundState = 2` of Kira's helper never held | the same helper |
| A target bound by `TargetBind` takes its binder's velocity | `updateBinding` (char.go:10246-10257), before the target's own turn enters a state sent in the same tick, whose header `velset` then wins | stayed where its own velocity left it | Kira's throw: the bound fighter has -2, -11.12 as the throw rises (tick 948) |
| A state a target or a HitOverride sends a fighter into is entered at its next action | `targetState` and a HitOverride's `stateno` only `stateChange1` (char.go:8739-8749, 13205-13212) | entered at once, then stepped to animation time 1 by the end of the tick | the new animation starts at time 0 |
| A guard that takes the whole life is a KO | the KO block (12012-12055) runs for guards as for hits | only the fall | the KO velocities on the guard's knock-back |
| A second hit of a tick sees a fighter as it was when the tick began | `hittmp` is -1 after the first hit when it was 0 (14339-14341, 11108-11115); a thrown getter takes no other hit (11458-11461) | judged on the fighter in a hit state: a `hitflag` of `-` or `F` refused the second helper's hit | two helpers whose HitDefs hit an idle fighter both hit it |
| `GetHitVar(damage)` adds up the tick's hits | `ghv.damage +=` (11977) | the last hit's | the sum |
| The parent of a helper whose parent helper is gone is nothing | char.go:5188-5199, 8288-8298 | its `ParentVarSet` wrote the player's variable | nothing is written |
| Helpers read the round clock | system.go:3259-3273 | read -1 for `TimeRemaining` | the player's value |
| A helper of postype p2 is placed from where the P2 stood when the controller ran | `helperPos` (7260-7269) | from the P2 as the tick ended | the same place |
| A target bound by `TargetBind` takes the velocity after the binder's whole action | char.go:12736-12743 | copied when the controller ran, so a later `TargetVelSet` won | the binder's wins |
| `kill = 0` leaves one life | `computeDamage` (8907-8915) | the hit killed | one life, no KO fall |
| An explod of the character's own missing animation is not made | `commitExplod` (7385-7394) | made | not made, draws taken |
| Every command is updated before anyone acts | char.go:13924-14003, 14066-14072 | each fighter's at its own turn: `p2,command` read the tick before when the enemy acts later | the same tick (`stepCommands`) |
| A player reads its helpers as the tick's step left them | the live char | the snapshot of `helper(id)` was taken before the step: Minori's intro waits for `helper(190),AnimTime = 0`, one tick long, and never saw it (found by the collection's 628 matches) | she leaves state 190 at tick 467 as with v2.95.0 |
| The computer is given a command | `commandUpdate` draws `RandF32(0, aiLevel/2 + 32)` each tick of the fight, above 32 then `Rand(0, count - 1)`, the count being the distinct names of its command list (common.cmd included), before anyone acts, player by player (char.go:13935-13944); `Char.command` reads it true for a command of several steps or whose first step holds several keys, for any command of a keyctrl helper, not under `noaicheat` (5671-5715) | nothing: with `root,command` now read, Konoha's helper took a CPU for a human and she never used a special move | she reaches 1000, 1200, 1201, 3100 again with the CPU's AILevel; the real program was not run for this |

The harness gives the engine the common fightfx numbers of the build it records on (the 19 actions of its `fightfx.air`, read on 2026-12-23), `FighterProgram.CommonAnims`, because the file a game draws with is the game's; nil, the default, keeps every `F` animation. The harness also keeps the first dump of a tick the KO slow motion dumps again (`round.slow_time`, system.go:2985-2994): the later dumps already show the next action, and compared by position they shifted every frame after the KO.

## Results (identical frames before the first difference)

| Character | Before | After | Causes | First difference now |
|---|---|---|---|---|
| Dark Phoenix | 334 (tick 335) | 843 (tick 844) | all the helpers hit (to 689), helper boxes (to 788), common fightfx (to 825), KO (to 826), the repeated dumps (harness) | tick 844, after the KO, in the slow motion: P1's power 435 against 450, and P2's hit by a helper two ticks earlier here; not looked into |
| Akane | 830 (tick 831) | 1027 (tick 1028) | `command` and `ParentVarSet` of the keyctrl helper (the helper kept here from tick 211, not 780 as the item said) | tick 1028: P1 x -12.35 against -17.35; from tick 310 `fvar(38)` of its AI (an angle from `p2dist x`) is 0.379 against 0.382, so P1 sees P2's distance 151 where Ikemen GO has 150 while P2 is held at the screen's edge; not looked into further |
| Kira | 947 (tick 948) | 1313 of 1313 | animation step, `command`, `ParentVarSet`, `RoundState`, `TargetBind` | none: identical end to end |
| Aino | 1311 of 1311 | 1311 of 1311 | none | none |
| C18 | 902 (tick 903) | 902 | none | tick 903: the corner push of the attacker (see "Left") |
| Aino 2 | 1077 (tick 1078) | 1077 | none | tick 1078: the same corner push |

Two shorter recordings (`hiryu16`, 130 frames) stay identical; `simulskip` (team match) is unchanged at its tick 180, the round call.

## `samematch` moves

Green at the start. After this tree 14 of the 24 matches differ from the committed digests. `-update-samematch` was not run. The proof is decision 049's: each cause switched off in the tree and `go test ./samematch` run; the helper clock is the cause that moves a digest at tick 1 for every match with a helper, which hides the others, so the others are switched off together with it.

| All on | felicia 1, morrigan 1, demitri 1, baiken 1, jojo 1, ant-man 153, hiryu 1, amaterasu 1, naruto 2, naruto-sennin 570, rock-lee 1, sasuke 17, blanka 1, simul-corpus 1 |
|---|---|
| Helpers read the round clock off | naruto-sennin and sasuke green; the others as the next lines show: felicia 1, morrigan 199, demitri 1, baiken 1, jojo 141, ant-man 153, hiryu 1, amaterasu 599, naruto 153, rock-lee 1, blanka 13, simul-corpus 1 |
| and, with it off, the first ticks of the earlier causes | helper place: morrigan 199, ant-man 153, hiryu 1, amaterasu 599, rock-lee 1, blanka 13, simul-corpus 147 (the previous round's list); helper boxes: baiken 161; animation step: jojo 141 and later ones; `command` through a redirection: felicia, baiken, jojo, blanka, simul-corpus; `ParentVarSet`: demitri 1 |
| and an own animation the character lacks | naruto green: it was naruto 153 |
| each one of the guard KO, the second hit of a tick, the damage sum, the missing parent, `kill = 0`, the commands before the turn, the entered state of a target, with the clock off | none: the list stays |
| the helper place of p2 | not measured: switching it off cannot give the old code since its parameter is gone |

Every other cause of this decision moves none of the 24 matches. The common fightfx (the harness gives it, `samematch` does not) and the repeated dumps are not in the digests.

## Shortcuts
- The cheated command: `noaicheat` is read from the tick before, and a root held by `inputWait` or `noinput` draws where Ikemen GO keeps its old command. A human or an AILevel of 0 draws nothing, so no match of the 24 changes (none sets an AILevel).
- The common fightfx is one set of numbers for the whole program. An own animation is looked up when the context has an animation table at all.
- The KO is decided by the hit that sets the get-hit variables, not by an earlier hit of the tick.
- `TargetBind`'s velocity copy is made when the controller runs (each tick it does), not in the ticks a longer `time` keeps the target bound without it running.
- `ParentVarSet` is applied at once to the helper's snapshots of its parent and root, not to the other helpers'.
- `RoundEnd` (Win, Lose) is still not carried by a redirection: it is a fighter's in Ikemen GO.

## Left, named
- Corner push of the attacker: C18 903 and Aino 2 1078 are the same. The attacker is pushed back by the HitDef's `ground.cornerpush.veloff` (`guard.`, `air.`, `down.`, `airguard.`) when the fighter it hit stands at the screen's edge: set at the hit (char.go:12247-12273), checked and moved each tick (`checkCornerPush` 9982-10070, `posUpdate` 10076-10147), with defaults that depend on the character's version (977-1012). Both recordings show P1 moving 8.8 or 11.7 away in the tick after the hit with no velocity, the next steps times 0.7, P2 held at x -270. The parameters are read as known, nothing uses them. It touches every character that hits a fighter against the edge: not done, a round of its own.
- Akane 1028, Dark Phoenix 844 (see the table).
- Seed 31 frame 753 and Sagat 632 were not looked at this round, nor the helper order, the team round call or seeds 21 and 33.
- The commands are updated before anyone acts with the facing the fighter has after its turn at the tick start, a fighter held by a pause keeping its own; Ikemen GO also buffers during a pause (`pausebuf`), not done.

## Before the release (2026-12-23)
The 628 matches of the collection, two computers each, run without a new error. The cheated command changed them most: 35 hits a match instead of 21, and the character tested wins 569 of them instead of 163. The new moves met conditions the parser refused (ten matches stopped): every condition of the collection was then parsed, 19 forms in 22 folders were refused, none is now (`evaluator/malformed_cns_test.go`). The 14 `samematch` digests were replaced.
