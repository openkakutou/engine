# 049: Causes found by random inputs, third round: float32 floats, GameTime, same-name commands, the clamp in each fighter's turn

Context: decision 048 left six first differences (item 117). The same method was run again: the same random inputs in the real Ikemen GO (commit `54d4148a`, the nightly of the other recordings) and in the engine, compared frame by frame, each first difference found in the source and fixed with a test seen failing first. Order: a cause that touches many characters first.

## Causes fixed

| # | Cause in Ikemen GO | What the engine did | What a player sees now |
|---|---|---|---|
| A | `GameTime` is `matchTime` plus the time before the match, and `matchTime` goes up at the end of the tick, after the fighters have acted (`gameTime`, system.go:1892-1903; `matchTime++`, system.go:3249): the first tick reads 0 | The first tick read 1 | A move that fires on `GameTime%2 = 0` fires on the other tick: Dark Phoenix's life drain (`-10` every other tick) starts on the tick the round starts |
| B | A completed command clears the progress of the other commands of its name (`CommandList.Step` then `ClearName`, input.go:2999-3016, 2980-2992; `buffer.shared` defaults to true) | Each command kept its own progress | A move written twice in a `.cmd` (`~F, D, DF, x` and `~F, D, DF, ~x`) comes out once: C18's RamX no longer fires when x is let go after the press already fired it (tick 309) |
| C | `xScreenBound` is the last thing of a fighter's own `actionRun` (char.go:12728), so the fighter that acts after reads it on the screen's edge | The first clamp ran once every fighter had acted | Kira's homing move reads P2 on the edge it stands on, not where its speed took it (6.54 against 6.55, tick 437) |
| D | The push of two fighters clamps both with `xScreenBound` (char.go:14778-14779), so one against the edge cannot move and the other takes the whole overlap | The push clamped to the stage's bounds only; the screen then put the fighter back and the other had given way by half | Aino pressed against a fighter in the corner stops 28 away, not 26 (tick 486) |
| E | `P2Dist` and `P2BodyDist X` of a character before Mugen 1.0 are cut to a whole number on a float32 distance (`rdDistX`, char.go:9318-9330) | Cut on the float64 distance: 27.9999999999997 gave 27 | The same fighter reads 28 (Aino tick 496) |
| F | Every float of an expression is a float32 and each operation rounds its result to one (`BytecodeFloat`, `SetF`, bytecode.go:1396-1430, `add` 1790) | float64 | Aino's homing speed `12*((p2dist y-30)/(abs(p2dist x)+abs(p2dist y-30)+0.0000001))` is exactly -5 as in Ikemen GO, not -4.99999998958, and the fighter reaches `Pos Y <= -25` one tick sooner (tick 499) |

Cause F is the one that touches the most: every float read through the evaluator is rounded, `GetHitVar(yaccel)` of 0.35 reads 0.3499999940395355. Positions and velocities the engine stores stay float64; only what an expression reads or computes is a float32.

## Results (identical frames before the first difference)

| Character | Before | After | Causes | Left |
|---|---|---|---|---|
| Dark Phoenix (seed 1234) | 232 | 334 | A | tick 335, P1 power 98 in Ikemen GO, 84 in the engine (not looked into) |
| C18 | 308 | 802 | B (to 591), F (to 802) | tick 803, P2 in state 5101 in Ikemen GO, 5110 in the engine (not looked into) |
| Kira | 436 | 601 | C | tick 602, P1 in state 11600 in Ikemen GO, 400 in the engine (not looked into) |
| Aino | 485 | 628 | D (to 495), E (to 498), F (to 628) | tick 629, P1 in state 422 in Ikemen GO, 280 in the engine (not looked into) |
| Aino 2 | 627 | 627 | none | tick 628, see below |
| Akane | 830 | 830 | none | tick 831, not looked into |

Aino 2, found but not fixed: Kung Fu Man lies in 5110 until tick 638 in Ikemen GO and gets up at 628 in the engine. The engine draws RandI(1,13) = 12 off the lie-down time at tick 614 (the key pressed); Ikemen GO's draw must have been 2 for the observed end (computed from the 60 ticks of `liedown.time`, the 60 to 39 draw of tick 580 taken as equal): the two random sequences have drifted before tick 614. In 570-614 the engine draws only for `Random` in states 10, 11 and 1000 of Aino 2 and for the two fast recoveries. Ikemen GO also draws for the `random` of an `Explod`, `ModifyExplod` and `GameMakeAnim` (bytecode.go:6843-6851, 7276-7297, 7829-7843), which the engine does not read (Aino 2 writes `random = 60,30` 156 times). A fix of `Explod` alone was written with a test and taken out: it moved no first difference and lowered C18's matching frames from 894 to 880.

## `samematch` moves

`samematch` was green at the start. The digests of the tree with all six causes were written in a scratch copy, then each cause was switched off in its own copy and `go test ./samematch -run TestSameMatch` run (matches that fail, with their first tick; none for D):

| Cause switched off | Matches that differ from the digests of all six |
|---|---|
| A | kfm_zss-mirror 1, kfm-simul 1, kfm_zss-tag 1, morrigan 2, baiken 276, athena 474, hiryu 2, simul-corpus 2 |
| B | kfm-mirror 13, kfm_zss-mirror 13, kfm-simul 13, kfm_zss-tag 13, felicia 38, morrigan 64, demitri 43, baiken 64, jojo 64, athena 64, ant-man 13, hiryu 64, amaterasu 64, naruto 43, naruto-sennin 64, rock-lee 64, sasuke 64, blanka 64, simul-corpus 71 |
| C | kfm-simul 586, kfm_zss-tag 383, simul-corpus 393 |
| D | none |
| E | felicia 164 |
| F | the same 19 matches (kfm-mirror 533, kfm_zss-mirror 161, kfm-simul 153, kfm_zss-tag 161, felicia 140, morrigan 199, demitri 143, baiken 2, jojo 152, athena 339, ant-man 198, hiryu 156, amaterasu 19, naruto 141, naruto-sennin 172, rock-lee 2, sasuke 239, blanka 143, simul-corpus 140) |

Against the committed digests the tree differs on 19 matches (kfm-mirror 13, kfm_zss-mirror 1, kfm-simul 1, kfm_zss-tag 1, felicia 38, morrigan 2, demitri 43, baiken 2, jojo 64, athena 64, ant-man 13, hiryu 2, amaterasu 19, naruto 43, naruto-sennin 64, rock-lee 2, sasuke 64, blanka 64, simul-corpus 2). `-update-samematch` was not run. The digest hashes the matcher's progress as well, so B moves matches (kfm-mirror at tick 13) before any visible difference; the committed differential traces (`go test ./differential`) are not worse.

## Shortcuts

- B: the per-command `buffer.shared` (input.go:2750, compiler.go:8750) is not read, `character/cmd` does not carry it; every command shares.
- A: the time before the match (`preMatchTime`) is not counted.
- C: the first clamp now settles the fighter's interpolated position in its own turn; a fighter bound by a later fighter's TargetBind after its turn is clamped only by the second clamp, as in Ikemen GO.

## Left, named

- The six first differences of the table above, and Aino 2's random draws (`random` of `Explod`, `ModifyExplod`, `GameMakeAnim`).
- Not done in this round: the round call of a team match that waits for a button after a skipped intro, attacking helpers in the run order, seeds 21, 31, 33 and Sagat tick 632 of item 117, two more characters written for Mugen 1.1 or Ikemen GO.
- Akane (tick 831): `/$a` read as held 8 ticks after the key was let go. The slash spread to the whole step (`ApplyBackwardCompatibility`, input.go:2469-2525) is still not applied (decision 047); not shown to be the cause.
