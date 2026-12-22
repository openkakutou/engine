# 047: Causes found by random inputs on real characters: the intro skip and the old MUGEN rules

Context: decision 046 left Kung Fu Man's mirror under random inputs and listed other characters as not played that way. Five characters of `ikemen-quick-versus/chars` were played against `chars/kfm` for 1100 ticks of random keys (seed 11 to 17, the character's own `.cmd` motions mixed in), recorded with the nightly of the other matches and compared frame by frame, Ikemen GO's source being commit `54d4148a`. Each first difference was traced to the source, fixed with a test written first. The characters were chosen for their way of being written: Aino (plain MUGEN 2002 `mugenversion 04,14,2002`), Akane (591 helper controllers), Aino 2 (projectiles), Kira (throws and 63 `TargetState`), C18 (`localcoord` 380, a custom intro state). The ZSS character (Akiha) cannot be recorded: the nightly itself stops on its `Rand` (`Invalid data: rand`, Akiha-AI.zss:392, Akiha-eff.zss:1584). The Marvel one (Dark Phoenix, `localcoord` 640x480) was recorded short (1071 of 1315 frames) and is not compared.

## Causes fixed

| # | Cause in Ikemen GO | What the engine did | What a player sees now |
|---|---|---|---|
| 1 | A button pressed during the intros starts a shutter (`shutter.time` 15, twice as long as the whole animation); `shutter.time` ticks later every fighter loses its helpers, projectiles, explods and target, goes back to its start place and to state 0 without control, and the clock goes to `ctrl.time`. It needs a fighter asserting `intro` and the intro above `ctrl.time`. The round call waits while the shutter runs (`runIntroSkip`, system.go:2753-2790; fightscreen.go:3579-3588, 3615) | The intros always played to the end | A character with a long intro (Aino, C18) shows it cut by the first key, as in Ikemen GO |
| 2 | When the countdown of the intro reaches `ctrl.time` after the round call, every fighter that fights and does not assert `nointroreset` is put back at its start place (`stepRoundState`, system.go:3345-3355; `posReset`, char.go:7743-7758) | Nobody was placed again | A character that walks during its intro (C18's state 51100) starts the fight where the round places it |
| 3 | Before Mugen 1.0 (not an Ikemen GO character, `mugenversion` not 1.x) `P2Dist`, `ParentDist`, `RootDist` and `P2BodyDist X` are cut to a whole number toward zero (`rdDistX`, `rdDistY`, char.go:9318-9343; `p2BodyDistX`, char.go:9354-9366). The turn of the fighter reads the same distance | Decimals were kept | A homing move of an old character (Aino's state 351) flies at a speed 0.3% off, which after a few ticks is a different place |
| 4 | The hit pause of a player is `pausetime + 1` only for an Ikemen GO character or one of Mugen 1.x (`hpFix`, char.go:14266, 14348, 14360); the others keep `pausetime` ("attacker hitpauses were off by 1 frame in WinMugen") | One tick more for every character | An old character's move recovers one tick earlier after a hit |
| 5 | In its hit pause a WinMUGEN character buffers a command that completes one tick longer (`winbuf`, char.go:13977-13986; `extratime`, input.go:2707) | No extra tick | An old character's held direction still counts one tick after the hit pause (Aino's air dash picks forward instead of back) |
| 6 | A character without `ikemenversion` buffers a command made only of held keys (`/$B`) for one tick whatever the file's `buffer.time` (`ApplyBackwardCompatibility`, input.go:2469-2525, called at compiler.go:8764) | The file's buffer time (C18: 3) | C18 stops walking the tick after the key is released, not three ticks later |

## Results (identical frames before the first difference)

| Character | Seed | Before | After | Causes fixed | Left |
|---|---|---|---|---|---|
| Aino | 12 | 225 | 485 | 1, 3, 4, 5 | tick 486, P1 x 242 against 244.07 (not looked into) |
| C18 | 16 | 238 | 308 | 2, 6 | tick 309, P1 enters state 10 in Ikemen GO and 1000 (RamX, `~F, D, DF, ~x`) in the engine on the first tick of the fight: Ikemen GO does not hold the release of x made during the intro (not found) |
| Akane | 13 | 470 | 470 | none | tick 471, P1 x 170.75 against 170.5 |
| Aino 2 | 14 | 268 | 268 | none | tick 269, P1 anim 5001 against 5011: `GetHitVar(airtype)` is 1 in Ikemen GO, the engine gives Low (kfm 410's first HitDef) |
| Kira | 15 | 402 | 402 | none | tick 403, P2 x 155.75 against 156.7 |

## Left, named

- Seeds 21, 31, 33 of Kung Fu Man, Sagat at tick 632 and the attacking helpers' run order of decision 046 were not looked into in this round.
- A `/` spread to the whole step (`/x+y` read `/x+/y`) for characters without `ikemenversion` (input.go:2469-2525) is not applied (`input.Rules.Legacy`).
- The shutter's `shutter.time` is 15 (the nightly's `fight.def`): its own value is not read. The recorded match of Aino starts its fight one tick before a hold of the whole timer gives; the round call is held while the timer is above 1 (`Clock.Step`), a cause not found in the source.
- `TeamRunner` has no intro skip (only `RoundRunner`).
- `P2Dist` of a state run in the opponent's (`InOpponentStates`) reads the fighter's version, not the state owner's (`stWgi`).
- Every command buffers in the hit pause (`buffer.hitpause`, default true): the per-command value is not read.

## Completed by decision 048

The intro skip and the replacement of the fighters now also hold for `TeamRunner`, respect `roundnotskip`, end the pauses and place the interpolated position (see the corrections of decision 048). `TeamRunner` no longer appears in "Left, named".
