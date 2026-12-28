# MUGEN 1.1 as a second witness

Ikemen GO v1.0.0 is the reference (`docs/differential.md`). The drill matches are also played in MUGEN 1.1 beta 1, to know what each of their rules is:
one that both programs have, or one of Ikemen GO alone (roadmap decision `057`). A difference is listed, and the Product Owner decides. The five bugs of v1.0.0 found this way are corrected in the engine (roadmap decision `058`): `docs/departures.md`.

## Playing a match in MUGEN

```
docker build -t mugen-wine differential/witness
python3 differential/witness/witness.py play -m <MUGEN folder> -w /tmp/witness testdata/differential/drill-trades
```

prints, for each scene and fighter, the values the two programs give, as `value@tick`. It needs Docker, Python and a copy of
MUGEN 1.1 beta 1, which is only read and never comes into the repository. The state of every tick is in `<work>/<match>/mugen.jsonl`, with the names of `ikemen.jsonl`;
`compare` prints the comparison again, `--shot <tick>` keeps a picture, `--seed` takes another seed (MUGEN draws some results).

```mermaid
flowchart LR
  match["match.json, inputs.txt<br/>and our characters"] --> copy["copies of the characters:<br/>actions triggered by the time,<br/>numbers noted in variables"]
  copy --> mugen["MUGEN 1.1 in Wine,<br/>every tick drawn"]
  mugen -->|"debug text read<br/>from the screen"| lines["one line a tick"]
  lines --> twice{"two runs alike<br/>on every tick?"}
  twice -->|no| mugen
  twice -->|yes| trace["mugen.jsonl"]
  trace --> compare["compared with ikemen.jsonl"]
  compare --> verdict["mugen.json, beside the match"]
```

The diagram shows why a run can be trusted: nothing depends on a key pressed at the right time but walking, jumping and guarding, and a state counts only when two runs give it.

- **Actions.** `inputs.txt` says who enters which state in which tick: the copy has a `ChangeState` for each, triggered by the time. Directions
  held are real keys, sent at 20 ticks a second.
- **Numbers.** Each fighter notes its state in variables at the start of its turn, which is the state the tick before ended in. A helper that no pause stops prints the notes with
  `DisplayToClipboard`; `player.py` reads them from Xvfb's screen file. A fighter held by a pause notes nothing, and is read directly.
- **Every tick is drawn.** MUGEN leaves drawings out when the machine is late: Ctrl-F turns that off, and a tick that is missing makes the match played again.
- **Lining up.** MUGEN gives control 49 ticks after its `RoundState` 2 begins, Ikemen GO v1.0.0 at once. Ticks count from the `RoundState` 2 of each; the actions come later.

What is left out of every comparison, because it is one tick wide and always the same:

- the power of a hit is there in the tick of the hit in MUGEN, in the next one in Ikemen GO, which says so (`char.go:12160`, "In Mugen these happen instantly instead of in the next frame. This way is more consistent with damage, however");
- the end of a hit, a tick later in Ikemen GO (see the first line of the table).

`AnimElemNo` is not compared, nor are helpers, projectiles, explods and sounds: they are seen by what they do to the fighters.

## The verdicts

They are written beside each match, in `mugen.json`; `witness.py table testdata/differential/drill-*` puts them here. Lines are those of v1.0.0's `src`; "later" is the development version 54d4148a or the nightly named.

<!-- verdicts -->
| Match | Tick | Rule | Verdict | Seen in MUGEN, and the source |
|---|---|---|---|---|
| drill-alive | rounds 1, 2 | A fighter killed in a pause, or in its own hit pause, is knocked out when that ends | both agree |  |
| drill-alive | round 3 | `NoKO` keeps a fighter without life going until it stops | both agree |  |
| drill-alive | round 5 | One knocked out that gets life back has it for one tick; `kill = 0` leaves it 1 | both agree | 50, 0, 1, 0, 300, 0 at the same ticks |
| drill-alive | round 6 | Nobody alive loses life from the 12th tick after the time | both agree |  |
| drill-alive | rounds 1, 7 | One that dies while a hit holds it falls when the hit is over, not at once | both agree |  |
| drill-born-in-pause | 230, 311 | A helper made in a pause acts once before the pause holds it | both agree |  |
| drill-chip | 232 | A guard that the attack would kill through is not guarded: the fighter goes to its hit states | both agree |  |
| drill-chip | 233 | What that hit costs | not known **(a player can see it)** | The fighter dies: life 0. In Ikemen GO it loses the `damage` of a hit, 10, and lives. `char.go:10870-10880` turns the guard into a hit, and `11342-11347` then takes the damage of a hit; no comment says it is wanted, and the nightly 4aa65050 does the same |
| drill-chip | 226 | The speed of a fighter that walks back when its guard starts | not known **(a player can see it)** | Gone at once, so that the attack reaches it: the six attacks of drill-guard on one that has walked back land, on its guard or through it. In Ikemen GO it slides on for four ticks, 6 units, and none of the six touches it. `char.go:11745, 11976` change to state 120 and leave the speed; the nightly slides on too |
| drill-corner | 334, 692 | The corner push of a hit on the ground: 9.1, then 0.7 of it each tick | both agree |  |
| drill-corner | 513 | An attack in the air is not pushed back by a hit on a fighter in the corner | both agree |  |
| drill-corner | 350, 699 | When that push stops | a choice of Ikemen GO | It goes on for two or three ticks, 1.3 more in all (190.89, 192.16 in Ikemen GO). `char.go:9859-9863`: "In Mugen 1.1 this is actually 0.3333, but that would be different from normal friction"; the later version is the same |
| drill-falls | 415-537, 727-1068 | A fall, the bounce, the time on the ground and getting up, alone and under a body | both agree |  |
| drill-falls | 252-275 | The recovery in the air: when it is allowed, its flight, when it gives control | both agree | The same to a hundredth of a unit |
| drill-falls | 550 | The tick a fighter gets up | not known | A tick later here, the same tick in the two other falls (841, 1022). not found |
| drill-forcenofall | 257 | `forcenofall` ends the fall of a fighter hit in the air | both agree |  |
| drill-forcenofall | 438 | Without it the fall goes on | both agree |  |
| drill-forcenofall | 586-632 | A `ReversalDef` with `forcenofall` against an attacker that falls | both agree |  |
| drill-forcenofall | 257, 438 | The tick a fighter leaves state 5035 after a second hit in the air | not known | State 5040 or 5050 comes one tick earlier, and with it one tick of gravity: 0.35 lower from then on. not found |
| drill-guard | 236, 327, 509, 603 | A fighter that holds back guards an attack in reach, standing, crouching or in the air | both agree |  |
| drill-guard | 355, 537 | The tick a guard ends when the attack is over | not known | In the tick the attacker leaves its attack, in the next one in Ikemen GO. `char.go:13445-13490`: `inguarddist` is set by the hit detection, at the end of a tick; no comment about it |
| drill-guard | 235, 417, 703, 794, 885 | The speed of a fighter that walks back when its guard starts | not known **(a player can see it)** | Gone at once, so that the attack reaches it: the six attacks of drill-guard on one that has walked back land, on its guard or through it. In Ikemen GO it slides on for four ticks, 6 units, and none of the six touches it. `char.go:11745, 11976` change to state 120 and leave the speed; the nightly slides on too |
| drill-guard | drill-projectiles, 987 | How long a guard holds when the attack does not say (`guard.hittime`) | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | The `ground.hittime`, 14 ticks, as MUGEN's documentation says. v1.0.0 takes the `ground.slidetime`, 6. `char.go:878-884` says MUGEN "acts different from the documentation": MUGEN 1.1 beta 1 does not. Corrected later: the nightly 4aa65050 takes `ground.hittime` for all (its `char.go:982`) and holds as long as MUGEN (seen on drill-projectiles, 993) |
| drill-helper-reversals | 241 | A helper with a `ReversalDef` sends the attacker into its states | both agree |  |
| drill-helper-reversals | 329, 410, 491 | A helper's attack against a helper's reversal, and against a player's | both agree |  |
| drill-helper-reversals | 568 | A `HitOverride` catches a `ReversalDef` that has an `attr` | a choice of Ikemen GO | Not caught: the attack is reversed. Without an `attr` neither program lets it be caught (drill-reversals, 1121). MUGEN's documentation (sctrls, ReversalDef) gives it no `attr`: only content made for Ikemen GO has one |
| drill-helper-reversals | 330 | Who gets the power of a helper's hit | not known | Now the player that owns the helper, now nobody, now the one that is hit: the recorder is itself a helper of P1, which may be the cause, so this is no proof. `char.go:12160-12170` gives it to the helper's player |
| drill-helpers | 236, 317, 389, 479, 560, 732 | A helper's attack lands ten ticks after it is made, on a fighter and in a trade | both agree |  |
| drill-helpers | 650 | How long a guard holds when the attack does not say (`guard.hittime`) | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | The `ground.hittime`, 14 ticks, as MUGEN's documentation says. v1.0.0 takes the `ground.slidetime`, 6. `char.go:878-884` says MUGEN "acts different from the documentation": MUGEN 1.1 beta 1 does not. Corrected later: the nightly 4aa65050 takes `ground.hittime` for all (its `char.go:982`) and holds as long as MUGEN (seen on drill-projectiles, 993) |
| drill-helpers | 237, 480, 561 | Who gets the power of a helper's hit | not known | See drill-helper-reversals: no proof. see drill-helper-reversals |
| drill-ko | 234-346 | A KO by a projectile: the states, the fall and the pose of the winner | both agree |  |
| drill-ko | 254 | The tick a fighter leaves state 5035 | not known | One tick later here, one earlier in drill-forcenofall. not found |
| drill-ko-far | 230-464 | A KO that throws the fighter out: its flight, its fall and the camera that follows it | both agree | Within 0.25 of a unit |
| drill-ko-far | 299, 344 | The ticks of the round's end: control taken away, win pose | both agree |  |
| drill-lying | 302, 473 | A lying fighter thrown up again is moved first, by 0 and 15 when nothing says otherwise | both agree | Moved by 0, 15, Ikemen GO's default (`char.go:514`) |
| drill-lying | 644, 815 | A `PosFreeze` does not hold that move | both agree |  |
| drill-nearest | 286 | How much farther the enemy behind counts, for a character of 640 by 480 | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | The enemy 112 in front (224 of its units) is the nearest, not the one 90 behind (180): it counts more than 44 of its units farther. Ikemen GO v1.0.0 adds 30. `char.go:14301`: `dist -= 30.0`; the later version: `effectiveX -= 30.0 / c.localscl` (`char.go:3994`), 60 for this character, which gives MUGEN's answer |
| drill-pauses | 230-275, 490-513 | The time to move in a `SuperPause` and a `Pause`, which a hit pause stops | both agree |  |
| drill-pauses | 886 | A `movetime` longer than the pause is none | both agree |  |
| drill-pauses | 970, 1051 | A pause inside a pause | both agree |  |
| drill-pauses | 648, 743, 814, 1122 | Projectiles and helpers held by a pause | both agree |  |
| drill-pauses | 253 | How long a hit holds the fighter | a choice of Ikemen GO | The fighter is free a tick earlier than in Ikemen GO, in every match with a hit. `char.go:11179-11182`: "This compensates for characters being able to guard one frame sooner in Ikemen than in Mugen", for characters without an `ikemenversion`; the later version keeps it |
| drill-persistent | 241, 322 | The persistent counters start again when the hit pause ends | both agree |  |
| drill-persistent | 230-240, 311-321 | A state entered in a hit pause runs twice a tick until the pause ends | not known | Once a tick. `char.go:11990-11994` runs the state again after state +1 when a change of state is waiting, which it is for the whole hit pause: its comment ("If State +1 changed the current state, run the next one as well") is about another case. The nightly 4aa65050 runs it once a tick too, but its fighter then never leaves state 9110 |
| drill-prepared | 232, 342, 458 | A helper that acts before an enemy sees the state its keys have just moved it to | both agree |  |
| drill-prepared | 574 | A `TargetState` finds it there: that state is its `PrevStateNo` | both agree |  |
| drill-prepared | 687 | Of a `HitDef`'s `guard.dist` and an `AttackDist` in one tick, the last decides | both agree |  |
| drill-prepared | 687 | The speed of a fighter that walks back when its guard starts | not known **(a player can see it)** | Gone at once, so that the attack reaches it: the six attacks of drill-guard on one that has walked back land, on its guard or through it. In Ikemen GO it slides on for four ticks, 6 units, and none of the six touches it. `char.go:11745, 11976` change to state 120 and leave the speed; the nightly slides on too |
| drill-projectile-trades | 646, 746 | One projectile against one: both are cancelled, one made with no hit left too | both agree |  |
| drill-projectile-trades | 938, 1038 | Two of one fighter that hit the enemies only do not meet | both agree |  |
| drill-projectile-trades | 246, 346, 446, 1546 | One against two, two against two: each cancels one | not known **(a player can see it)** | One of the two goes on whoever made it, and two against two leave none. In Ikemen GO one of P1 cancels both of P2, one of P2 cancels one of P1, and one of P1 is left of two against two. `char.go:2742-2822`: a projectile with 0 hits left still meets the others of the same tick, and each pair is looked at from the first player's side only; "Projectiles can trade even if they are spawned with 0 hits". Same in the later version |
| drill-projectile-trades | 1346, 1446 | One of two hits against two of one | not known **(a player can see it)** | One of the two goes on. In Ikemen GO none does. as above |
| drill-projectile-trades | 1147, 1246 | One of priority 2 against two of priority 1: all are cancelled | both agree |  |
| drill-projectile-trades | 546, 846, 1646 | Two of one fighter that hit both sides meet | a choice of Ikemen GO | They never do. `char.go:2763`: "In Mugen, projectiles just never hit other projectiles from the same player"; content for MUGEN has no reason to say `affectteam = B` for it |
| drill-projectile-trades | 247 | `ProjCancelTime` is 1 in the second tick after | not known | It never was 1 in this match, whoever lost. not found |
| drill-projectiles | 561, 766, 876, 982, 1076 | A projectile hits, is guarded, and is cancelled by a `HitDef` of `hitflag` P | both agree |  |
| drill-projectiles | 245, 350, 455 | Two projectiles that meet in the tick they reach the fighters | not known **(a player can see it)** | Both fighters are hit. In Ikemen GO the projectiles cancel each other first and nobody is. `Projectile.tradeDetection` (`char.go:2742`) runs before the hits; no comment about the order, and the later version keeps it |
| drill-projectiles | 665, 677 | The time between the two hits of a projectile of `projmisstime` 6 and `pausetime` 4 | not known **(a player can see it)** | 12 ticks, 15 in Ikemen GO. `char.go:2833, 2847-2853` count the miss time only once the projectile's hit pause is over; no comment, and the later version is the same |
| drill-projectiles | 987 | How long a guard holds when the attack does not say (`guard.hittime`) | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | The `ground.hittime`, 14 ticks, as MUGEN's documentation says. v1.0.0 takes the `ground.slidetime`, 6. `char.go:878-884` says MUGEN "acts different from the documentation": MUGEN 1.1 beta 1 does not. Corrected later: the nightly 4aa65050 takes `ground.hittime` for all (its `char.go:982`) and holds as long as MUGEN (seen on drill-projectiles, 993) |
| drill-readings | 225-252, 300-327 | `P2BodyDist` X and Y, `P2Dist` X and Y, `GameWidth`, the ids | both agree | `P2BodyDist Y` is `P2Dist Y`; the first ids are 56 and 57 |
| drill-readings | 360-420 | A slide stops by the friction of the ground | both agree |  |
| drill-readings | 522-562 | Wide bodies, then no `PlayerPush` | both agree |  |
| drill-readings | 603-714 | A `PlayerPush` that affects both sides | both agree |  |
| drill-readings | 563 | How far two fighters standing in one place are pushed apart | not known **(a player can see it)** | To 40 from each other in one tick, 32 in Ikemen GO, the sum of their widths. not found |
| drill-reversal-rules | 230, 321, 594 | A `ReversalDef` against two attackers, with a `p1stateno`, with an attr that is a throw | both agree |  |
| drill-reversal-rules | 1139, 1230, 1321, 1412, 2141, 2232 | Two `ReversalDef`s that meet, and one that is spent | both agree |  |
| drill-reversal-rules | 1959, 2050 | A `ReversalDef` against throws only | both agree |  |
| drill-reversal-rules | 1686, 1777, 1868 | An attack that is reversed hits nobody else in that tick | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | It hits nobody. In v1.0.0 it still hits the partner behind the one that reverses it, or the owner of the helper that does. `char.go:13445-13657`, by the order the fighters are looked at. The nightly 4aa65050 gives MUGEN's states and lives at each of these ticks |
| drill-reversal-rules | 412, 503 | A `ReversalDef` of `hitonce` 1 that has reversed one attack: the second attacker hits | a bug of v1.0.0, corrected in OpenKakutou | In the same tick, one tick later in v1.0.0. as above: the nightly does as MUGEN |
| drill-reversals | 230, 392, 467, 1121 | A `ReversalDef` that sends both into states, against a hit, a throw, another `ReversalDef` | both agree |  |
| drill-reversals | 565, 646, 1294 | A reversed fighter cannot be hit for the `pausetime` + 1 ticks | both agree |  |
| drill-reversals | 791-914 | A `ReversalDef` given again reverses again | both agree |  |
| drill-reversals | 959, 1040, 1202, 1364 | A `HitOverride` catches an attack, while standing and while attacking | both agree |  |
| drill-reversals | 253 | How long a hit holds the fighter | a choice of Ikemen GO | The fighter is free a tick earlier than in Ikemen GO, in every match with a hit. `char.go:11179-11182`: "This compensates for characters being able to guard one frame sooner in Ikemen than in Mugen", for characters without an `ikemenversion`; the later version keeps it |
| drill-round-end | rounds 1 to 8 | Who wins when both lose life around the end of the time: no life is lost from the 12th tick after it, a KO just after it counts | both agree | The same lives, winners and poses in the eight rounds |
| drill-round-end | rounds 1, 2, 3 | The kind of victory when the loser dies in the last tick of the time or in the two after it | not known **(a player can see it)** | A KO, for the rest of the round. In Ikemen GO a victory on time from the second tick on (`WinTime`, not `WinKO`). `system.go:3546, 3599`: the time is looked at in every tick, the KO in the first two only (`s.intro >= -1`); no comment says why |
| drill-round-end-life | rounds 1, 2 | On time, the part of its life each has left decides, not the points: 700 of 800 beats 800 of 1000, and 700 of 800 draws with 875 of 1000 | both agree |  |
| drill-simul | 321, 412 | One attack hits every fighter it reaches, two attacks both land on one | both agree |  |
| drill-simul | 685, 867 | A `ReversalDef` against two attackers, and on either side | both agree |  |
| drill-simul | 230 | Which of two enemies a throw takes | not known **(a player can see it)** | P2, or P4 when the fight starts a tick later. Ikemen GO always takes the lower id, P2. `char.go:13445` looks at the fighters by id; the nightly takes the nearest, P4 |
| drill-simul | 594, 958 | Throws against hits, two against two | not known **(a player can see it)** | The throws land, all or a part of them with the tick the fight starts in. In Ikemen GO the hits do: see drill-trades. see drill-trades |
| drill-simul | 778-840 | A hit of `pausetime` 0 given during the pause of a reversal | not known **(a player can see it)** | The pause goes on to its end. In Ikemen GO it is cut short: the fighter is free 8 ticks earlier. `char.go:13622`: `hitPauseTime = Max(1, pausetime + 1)`, longer or not than what is left; the nightly is the same |
| drill-timeover | 440, 485, 529 | The end of the time gives the round: 45 ticks later control is taken away, 44 more and the poses come | both agree |  |
| drill-timeover | 549, 440 | When the time is over | not known **(a player can see it)** | The count 0 lasts its second like the others: the fight goes on 60 ticks under a clock that shows 0. In Ikemen GO it ends as 0 shows. `system.go:3316-3330`; no comment says why, and the nightly 4aa65050 counts the same way (its `system.go:3721-3726, 4035`) |
| drill-timeover-draw | 440 | The same life on time is a draw | both agree | `DrawGame` for both, and the pose of time over |
| drill-timeover-draw | 549, 440 | When the time is over | not known **(a player can see it)** | The count 0 lasts its second like the others: the fight goes on 60 ticks under a clock that shows 0. In Ikemen GO it ends as 0 shows. `system.go:3316-3330`; no comment says why, and the nightly 4aa65050 counts the same way (its `system.go:3721-3726, 4035`) |
| drill-trades | 230, 878, 959, 1040, 1121, 1202, 1364, 1526 | Two hits of one priority both land; the higher priority wins; Dodge: nobody is hit; Miss loses | both agree |  |
| drill-trades | 311, 392, 1445 | A throw against a plain hit of the same priority | not known **(a player can see it)** | The throw lands, whichever side it is on and whatever the tick the fight starts in. In Ikemen GO the first one looked at lands: P1's throw fails (392), P2's succeeds (311). `char.go:10774-10782`; the later version draws lots (`resolveHitTrade`, `char.go:11219`: "Mugen: same"), which was not seen here |
| drill-trades | 473, 554, 1607 | Two throws against each other: one lands | both agree | Not always the same one: starting the fight a tick later gives the other winner each time, another seed changes nothing. Ikemen GO draws lots |
| drill-trades | 635, 716, 797 | A hit with a `p1stateno` that is not a throw, against a plain hit or its like | a bug of v1.0.0, corrected in OpenKakutou **(a player can see it)** | The plain hit always lands too: the other goes into its `p1stateno` unhurt or is hit, by the tick. In v1.0.0 only the first one looked at lands. `char.go:10831`; the later version: "Skipped in a hit trade so that both hits land regardless of order" (`char.go:11453`). In the nightly both are hit |
| drill-trades | 253 | How long a hit holds the fighter | a choice of Ikemen GO | The fighter is free a tick earlier than in Ikemen GO, in every match with a hit. `char.go:11179-11182`: "This compensates for characters being able to guard one frame sooner in Ikemen than in Mugen", for characters without an `ikemenversion`; the later version keeps it |
| drill-versions | 235, 305 | `BackEdgeBodyDist` is half a unit less in the air | both agree |  |
| drill-versions | 372, 455 | `P2BodyDist Y` read through a redirection is `P2Dist Y` | both agree |  |
| drill-versions | 227-251, 297-322 | `P2Dist X` of a character of WinMUGEN is a whole number | a choice of Ikemen GO | MUGEN 1.1 keeps the decimals for it too: it does not go back to WinMUGEN's reading. `char.go:9095`: "Before Mugen 1.0, rounding down to the nearest whole number was performed": Ikemen GO follows WinMUGEN there |

| Match | Not played in MUGEN | Why |
|---|---|---|
| drill-alive | a part | Round 4: `GlobalNoKO` is a flag of Ikemen GO, MUGEN refuses it. |
| drill-corner-ik | the match | Its characters have an `ikemenversion`: the match shows a rule Ikemen GO keeps for its own characters, and MUGEN has no such characters. The same states without it are drill-corner. |
| drill-lying | a part | `movement.down.gethit.offset` is a constant of Ikemen GO: MUGEN does not read the 12, 20 of these characters. |
| drill-nearest | a part | `map()`, `RunOrder`, `ScreenWidth` and the redirection `P2,` are Ikemen GO's. |
| drill-neutral | the match | The match is about a member that belongs to no side, which `ModifyPlayer` makes: a controller of Ikemen GO. |
| drill-persistent-ik | the match | Its characters have an `ikemenversion`: the match shows a rule Ikemen GO keeps for its own characters, and MUGEN has no such characters. The same states without it are drill-persistent. |
| drill-readings | a part | `map()`, `RunOrder`, `ScreenWidth` and the redirection `P2,` are Ikemen GO's. |
| drill-readings-ik | the match | Its characters have an `ikemenversion`: the match shows a rule Ikemen GO keeps for its own characters, and MUGEN has no such characters. The same states without it are drill-readings. |
| drill-reversal-rules | a part | `keepstate` of a `HitOverride` (770 to 1125) and `teamside` of a `ReversalDef` (679) are Ikemen GO's. |
| drill-reversals | a part | `unhittabletime` (710) is Ikemen GO's. |
| drill-round-end | a part | `WinClutch` is Ikemen GO's; `TimeRemaining` too, counted by hand in the copy. |
| drill-round-end-life | a part | `TimeRemaining` is Ikemen GO's, counted by hand in the copy. |
| drill-timeover | a part | `map()`, `RunOrder`, `ScreenWidth` and the redirection `P2,` are Ikemen GO's. |
| drill-trades-ik | the match | Its characters have an `ikemenversion`: the match shows a rule Ikemen GO keeps for its own characters, and MUGEN has no such characters. The same states without it are drill-trades. |
| drill-turns | the match | The command line of MUGEN has no Turns mode (its `-h` gives `-p<n>`, a Simul match), and the match reads `RunOrder`, a trigger of Ikemen GO. |
| drill-versions | a part | The nested redirection `(EnemyNear, EnemyNear, StateNo)` (366 to 371) is Ikemen GO's. |
| drill-versions-ik | the match | Its characters have an `ikemenversion`: the match shows a rule Ikemen GO keeps for its own characters, and MUGEN has no such characters. The same states without it are drill-versions. One of its two characters has it. |
<!-- /verdicts -->
