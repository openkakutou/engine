# 051: Fourth round of random inputs: the command buffer in the hit pause, malformed command keys, the default command time, float32 velocities, the seed of a frozen fighter, the lie-down time out of a hit state

Context: item 117, after decisions 046 to 050. The same random inputs are played in the real Ikemen GO (commit `54d4148a`, `~/.cache/ikemen-go-ref/src`) and in the engine and compared frame by frame; each first difference is found in the source, fixed with a test seen failing first, and the comparison run again. Order: Kira 602, Aino 629, C18 803, Akane 831, Dark Phoenix 335, Aino 2 628.

## Method added this round: a richer recording

The Lua module of the recording (`external/mods`, a copy of `differential/record/okdiff.lua` kept outside the repository) also dumped, for each player: `time()`, `hitPauseTime()`, `prevStateNo()`, `var(0..59)`, `fvar(0..59)`, the names of the commands of the character that `command(name)` reads true, `numHelper`, `numExplod`, `numProj`, `hitCount`, `numTarget` and sixteen `getHitVar` values (`down.recovertime`, `hittime`, `fall`...). The engine side evaluates the same expressions on its own context, so the two dumps are compared field by field and the first field that differs names the cause: the three commands of Aino and the lie-down time of C18 and Aino 2 were found that way in minutes, where the position and state columns alone showed the effect.

The random generator cannot be read, but it can be counted: with the dump asking `getRandom()` (script.go:4019) from a chosen tick, each value is a position in the chain of the generator seeded by the match, so Ikemen GO's draws between two ticks are known. The number of draws of the engine is read from the seed in the match state, not from the contexts of the fighters (their copies lag, the first count of this round was wrong for that reason).

## Causes fixed

| # | Ikemen GO | The engine did | What a player sees now |
|---|---|---|---|
| F1 | A fighter in its hit pause does not use up the buffer of a command (`Command.Step` takes a tick off `curbuftime` only when not `hpbuf`, input.go:2557-2559), and a command that completes there is buffered for `maxbuftime + extratime`, extratime 1 for the pause and 1 more for a character before Mugen 1.0 (char.go:13977-13986, input.go:2707) | The buffer ran down in the pause; one extra tick for a character before Mugen 1.0 only | Kira's crouching kick hits, the player presses the next move during the pause and it comes out on the first free tick (state 11600 on tick 602), as in Ikemen GO |
| F2 | A `+` part that writes several keys without a `+` (`/$BD`, `/$BU`) is an error, ignored for a character without an ikemenversion, and only the first key is parsed (`keyCount`, input.go:2154-2178; parsing stops after one key, 2266-2342; `ignoreMostErrors`, compiler.go:8752-8757, system.go:175) | The part was read as one unknown name and never matched | Aino's `holdbd` and `holdbu` are true while back is held, as `holdback` is; a special move written with them can be made |
| F3 | A command with no `time` in a file with no `[Defaults]` time has 15 (`DefaultTime`, input.go:2731; compiler.go:8728-8734) | Its recognition window was 1 tick | Aino's `~D, DB, B, c` (no time, no `[Defaults]`) can be made over several ticks: state 422 on tick 629 |
| F4 | Velocities are float32 and each operation rounds (`vel [3]float32`, char.go:3726; `velAdd.Run`, bytecode.go:6462-6473; the same for `VelSet`, `VelMul`, gravity, friction, `HitFallVel`) | Float64 sums | A bounce of Kung Fu Man (5101): `-1.6` plus `0.4` four times is `-5.96e-08` in float32, so `Vel Y > 0` is false and he stays one more tick in 5101 (C18, tick 803) |
| F5 | One generator for all fighters: a fighter frozen by a SuperPause draws nothing and the seed goes on | The frozen fighter, acting after the mover, put its own old seed back in the match state: C18's Super (state 3000, two `Random` per tick) lost its draws | The same random numbers as Ikemen GO after a SuperPause: the fast recovery of the lying fighter draws 1 where the engine drew 3 (C18, tick 802) |
| F6 | A fighter whose move type is not H gets its fall count cleared and its down recover time back to `data.liedown.time` (char.go:12664-12681); standing up (5120, still of state type L) it is 60 again, and a key pressed in it still draws the fast recovery (char.go:13231-13242) | The time stayed at 0 once he stood up: no draw | A fighter getting up that is hit again or pressed a key does not move the sequence away from Ikemen GO (Aino 2, tick 483: one draw more in Ikemen GO; its lie-down from tick 580) |

F3 and F2 together are what Aino needed: the command was malformed and, once well read, needed more than one tick.

## Results (identical frames before the first difference)

| Character | Before | After | Causes | First difference now |
|---|---|---|---|---|
| Kira | 601 (tick 602) | 947 | F1 | tick 948: P2 (Kung Fu Man) velocity x -2 in Ikemen GO, 0 here, in a state of Kira's (1441); not looked into |
| Aino | 628 (tick 629) | 1311 of 1311 | F2, F3 | none: identical end to end |
| C18 | 802 (tick 803) | 902 | F4 (to 829), F5 (to 902) | tick 903: P1 x -176.9 in Ikemen GO, -185.7 here; not looked into |
| Aino 2 | 627 (tick 628) | 1077 | F6 | tick 1078: P1 x -188.18 in Ikemen GO, -199.88 here; not looked into |
| Akane | 830 (tick 831) | 830 | none | tick 831. The recording of the helpers says the first difference is earlier: from tick 780 the engine has one helper more (3 against 2) and `var(59)` is 0 where it is -1 in Ikemen GO, in a state 220 then 0 then 40; `/$a` read held (`holdbd` style) is the consequence at 822, not the cause |
| Dark Phoenix | 334 (tick 335) | 334 | none | tick 335: the hit of state 240 lands on tick 334 in Ikemen GO (hit pause 10, one target) and on tick 335 here: hit detection one tick later, power 98 against 84 follows; not looked into further |

Two other characters of the collection written for Mugen 1.1 or Ikemen GO, new seeds: not done in this round.

## `samematch` moves

Green at the start. After this tree 19 matches differ from the committed digests, all from tick 1: F6 puts the down recover time of every fighter that is not in a hit state at 60 and the digest reads it. So the proof was made as in decision 049: the digests of the tree with the six causes written in a scratch copy of the tree (`-update-samematch` was not run in the repository), then each cause switched off in that copy and `go test ./samematch` run. The matches that differ from the digests of all six, with their first tick:

| Cause switched off | Matches |
|---|---|
| F1 | kfm-mirror 527, kfm_zss-mirror 527, kfm-simul 321, felicia 415, demitri 306, jojo 486, athena 327, ant-man 527, hiryu 304, amaterasu 527, naruto-sennin 272, rock-lee 203, sasuke 212, blanka 190, simul-corpus 198 |
| F2 | none |
| F3 | baiken 2, jojo 2, ant-man 2, amaterasu 2, sasuke 2, blanka 2, simul-corpus 2 |
| F4 | kfm-mirror 160, kfm_zss-mirror 160, kfm-simul 140, kfm_zss-tag 160, felicia 160, morrigan 160, demitri 154, baiken 160, jojo 152, athena 160, ant-man 153, hiryu 145, amaterasu 160, naruto 160, naruto-sennin 146, rock-lee 1, sasuke 160, blanka 160, simul-corpus 140 |
| F5 | none |
| F6 | the same 19 matches, all from tick 1 |

F2 and F5 move no match of the 24: no real character of them writes a malformed key part, and none of them draws in a SuperPause. The digest skips the field of the command progress that F1 changed (`samematch/hash.go`, `bufferLeft` instead of `extra`; what it changes, the commands the fighter reads, is hashed). The committed differential traces (`go test ./differential`) are not worse than their baselines.

## Shortcuts

- F1: every command buffers in the hit pause (`buffer.hitpause`, default true) and `input.pauseonhitpause` is read as its default 1; a Pause or SuperPause buffer (`pausebuf`) is not done.
- F2: a part that does not start with a key the engine reads (`start`) is kept whole; the keys `L`, `R`, `N` the engine does not read stay unread.
- F3: a `time = 0` written out reads 15 here, where Ikemen GO makes a window of 1 tick; `character/cmd` does not tell it from no time. The step time is the window, as before.
- F4: only the velocities are rounded; positions stay float64 (Ikemen GO's are float32 too) and the `-0` of `VelMul` stays handled as before.
- F6: the `SCF_dizzy` exception of the reset (char.go:12664) is not read.

## Left, named

- Akane from tick 780 (a helper kept here that Ikemen GO has removed, `var(59)`), Dark Phoenix 335 (a hit one tick late), and the three new first differences above (Kira 948, C18 903, Aino 2 1078).
- A difference of `NumExplod` found on the way (C18, tick 411: 1 in Ikemen GO, 2 here for one tick; ticks 528, 583 and the count of P1 7 against 5 at tick 780 of the same match): an explod that Ikemen GO removes before the dump; no effect on a draw was seen. Aino 2 shows the same (0 in Ikemen GO, 2 here from tick 570).
- Two more characters, new seeds; the rest of item 117 (seeds 21, 31, 33, Sagat 632, the helper order, the team match's round call).
