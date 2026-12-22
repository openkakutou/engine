# 048: Causes found by random inputs, second round: the clamp to the screen and the hits from behind

Context: decision 047 left five first differences. The same method was run again (same random inputs in the real Ikemen GO and in the engine, compared frame by frame, Ikemen GO's source being commit `54d4148a`), in the order Aino 2, Kira, Akane, Aino, C18, Dark Phoenix. Each cause was found in the source and fixed with a test written first.

## Causes fixed

| # | Cause in Ikemen GO | What the engine did | What a player sees now |
|---|---|---|---|
| 1 | A fighter is clamped to the screen twice a tick: once its own update has moved it, with the edges of the tick before (`xScreenBound`, char.go:12728), then the camera follows the positions that clamp left (`track`, char.go:14116) and the fighters are clamped again with the new edges (system.go:2974). `setPosX(x, true)` also puts the position the camera follows on the clamped x (char.go:7773-7775) | Only the second clamp, on positions the camera had seen unclamped | A fighter thrown or flying toward the edge of the screen stops where the previous edge was, and the camera moves less: Kira's throw at the right edge ends at 155.75, not 156.7, and the next ticks of every fight near an edge follow |
| 2 | When the attacker and the fighter hit face the same way (the attacker is behind), the get-hit variables `groundtype` and `airtype` swap high (1) and low (2); trip stays (char.go:12178-12184, before `p2facing` turns the fighter) | `GetHitVar(airtype)` and `(groundtype)` kept the HitDef's value | A hit from behind shows the other hit animation of a character that chooses it with these variables (common1 state 5020: 5001 against 5011 for Aino 2 hit by Kung Fu Man's crouching kick) |

## Results (identical frames before the first difference)

| Character | Seed | Before | After | Causes fixed | Left |
|---|---|---|---|---|---|
| Aino 2 | 14 | 268 | 627 | 2 (to 428), 1 (to 627) | tick 628, P2 in state 5110 in Ikemen GO and 5120 (getting up) in the engine, one tick earlier: the lie-down timer or the fast recovery by a key (`fastRecoverFromLyingDown`, tick.go) is one tick off; not looked into |
| Kira | 15 | 402 | 436 | 1 | tick 437, P1 in state 49 gets x speed 6.54 in Ikemen GO, 6.55 in the engine (state 6010 of homing.cns, a velocity computed from the distance to P2); not looked into |
| Akane | 13 | 470 | 830 | 1 | tick 831, P1 changes 900 to 910 and stays there in Ikemen GO; the engine goes on to 915 the same tick because `command != "おしっぱなしa"` (`/$a`, `time = 1`, buffer 1) is true: Ikemen GO still reads the command as held 8 ticks after the key was released; not found |
| Aino | 12 | 485 | 485 | none | tick 486, P1 x 242 against 243.84 (was 244.07), not looked into |
| C18 | 16 | 308 | 308 | none | tick 309, unchanged (release made during the intro) |
| Dark Phoenix | 1234 | not compared | 232 | none | tick 233, P1 life 590 in Ikemen GO against 600 in the engine on the tick it enters state 1200; the engine has it 10 lower one tick later; no LifeAdd of state 1200 found in the files read. Ikemen GO's match produced 1071 of the 1315 frames: its replay reader stops with "replay sync marker not found" (cause not verified), the first 1071 were compared |

Matches of `samematch` moved by these two causes alone, against the tree as the previous round left it (digests of that tree written in a scratch copy first): `kfm-simul` (first tick 355) and `simul-corpus` (first tick 516); the other matches keep their digests. The 17 matches that already waited for the decision of 047 are not touched here.

## Left, named

- The causes of the table above (Aino 2 at 628, Kira at 437, Akane at 831, Aino at 486, C18 at 309, Dark Phoenix at 233).
- Not done in this round: two more characters written for Mugen 1.1 or Ikemen GO; seeds 21, 31, 33, Sagat at tick 632, the attacking helpers' run order and the intro skip of `TeamRunner` (item 117). Seed 21 (P2 at 45 against 46 at the screen's edge) may be cause 1: not run again.

## Corrections after the review of 047 and 048

| # | Source | Change |
|---|---|---|
| 1 | system.go:2755 | The skip of the intros does nothing while a fighter or helper asserts `roundnotskip` (`IntroSkipForbidden`) |
| 2 | system.go:2329-2338, 2776; char.go:7773-7775 | The skip ends the pause, the super pause and its darkening; a fighter placed at its start also has its interpolated and held positions there |
| 3 | system.go:3345-3355 | `TeamRunner` puts its fighters back as the intros end and skips the intros (shared `skipFighterIntro`) |
| 4 | system.go:3346-3371 | With `ctrl.time` 1 the clock gives `EventIntroEndAndFightStart`: the fighters go back, then take control |
| 5 | char.go:12728, 12892; system.go:2974 | The first clamp comes right after the players' own actions, before helpers and explods read the position |
| 6 | char.go:14343, 14348 | In a reversal both hit pauses follow the reverser's version |
| 7 | | A program built by hand with no version follows Mugen 1.0 (`MugenVersion` reads 1.0); the loader still writes 0.5 for a `.def` without `mugenversion`; the JSON request carries `mugenVersion` and `ikemenVersion` |
| 8 | char.go:5559-5564 | A fighter with no life is placed again as the intros end |

## The matches of `samematch` against the references in the repo (19 differ)

First differing tick of each, with the corrections switched off one at a time in a scratch copy (the new fields of the runners, `starts` of `TeamRunner` and the clock's, are left out of the digest).

| Matches | First tick | Cause |
|---|---|---|
| 10 of them (kfm-mirror, kfm_zss-mirror, kfm_zss-tag, ant-man, baiken, demitri, jojo, naruto, rock-lee, sasuke) | 16 | The intro skip of decision 047: the script presses a button at tick 1, kfm asserts `intro`, and 15 ticks later (`shutter.time`) the fighters go to state 0. With the skip switched off they equal their references |
| amaterasu, felicia | 321, 332 | Hit pause of an old character (047 cause 4) and whole-number distances (047 cause 3) |
| athena, blanka, hiryu, morrigan | 470, 549, 512, 318 | Same two, and the buffer of commands in the hit pause (047 cause 5) |
| naruto-sennin | 187 | The fighters put back when the intro countdown reaches `ctrl.time` (047 cause 2) |
| kfm-simul | 355 | The camera's position of a fighter clamped at the screen edge (`InterPos` moved by the clamp, char.go:7773): without that line the match equals its reference |
| simul-corpus | 478 | Three rules of 047 together: the hit pause of old characters (482 without it), the command buffer in the hit pause and the whole-number distances (equal to its reference without the three) |

The three team matches that moved at tick 1 did so because of a new field of `TeamRunner` in the digest; it is now left out. Corrections 2 (the clamp and the swap of 048) move no match of `samematch` by themselves.

Checked against the real program: Hiryu against Kung Fu Man with the script of `samematch` (130 ticks, first button at tick 1) is identical frame by frame, the skip at tick 16 included, once the skip enters state 0 on the fighter's next tick (the recorded Hiryu is still of state type A on the tick of the skip). A simul match (kfm and kfm_zss) with a button at tick 41: the four fighters are in state 0 at their start place at tick 56, as in the real program (179 frames identical). Then Ikemen GO waits for a button to start the round call of a team match (fight at tick 211, 110 ticks after the second button) where the engine starts at 180: not modelled.
