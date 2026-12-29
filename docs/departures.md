# Where OpenKakutou departs from Ikemen GO v1.0.0

Ikemen GO v1.0.0 (81c6da71) is the reference (`docs/differential.md`). Five of its rules are bugs: MUGEN 1.1 beta 1 and the nightly `4aa65050`
(2026-12-26) agree against it (`docs/mugen-witness.md`). The engine plays the corrected rules (roadmap decision `058`). There is no other wanted departure in the engine, and a sixth needs a decision of its own. The game has one of its own, in the script `score.zss` it ships (roadmap decision `061`).

| | Rule | v1.0.0 (`src/`) | The engine, as the nightly 4aa65050 (`src/`) | In the engine | Match |
|---|---|---|---|---|---|
| B1 | How long a guard holds when the attack gives no `guard.hittime`, its owner in the states of a character without an `ikemenversion` | `ground.slidetime` (`char.go:878-884`) | `ground.hittime` (`char.go:982`) | `setGuardTimes`, `tick.go` | `guard-hittime` |
| B2 | A hit with a `p1stateno` that is not a throw, against a hit of the same priority | only the first one looked at lands (`char.go:10831`) | both land, and nobody enters the `p1stateno` (`char.go:11778-11817, 11964, 12105, 12731`) | `hitPhase.trades` and `land`, `hits.go` | `traded-p1stateno`, `traded-p1stateno-team` |
| B3 | An attack that a `ReversalDef` reverses | still hits the partner, or the owner of the helper that reverses it (`char.go:13445-13657`) | hits nobody else: the `ReversalDef`s are looked at first (`char.go:14696-14950, 15519-15569`) | `hitPhase.reversals`, `hits.go` | `reversed-attack`, `reversed-and-touched` |
| B4 | A `ReversalDef` with `hitonce = 1` that has reversed one attack | the second attacker hits one tick later (same lines) | it hits in the same tick (`char.go:11677-11680`) | `hitPhase.reversals`, `hits.go` | `spent-reversal` |
| B5 | How much farther the enemy behind counts when the nearest is chosen (`P2` and what reads it, the turn) | 30 of the character's own units (`char.go:14301`) | 30 of the common units, 60 for a character of 640 by 480 (`char.go:4319`) | `Context.BehindBuffer`, `evaluator/team.go` | `nearest-enemy` |

## Playing v1.0.0's five rules

`TickConfig.Ikemen100Bugs` gives the five back, all together. It is there to check matches recorded on v1.0.0, tick for tick; a game leaves it off. The host gives it at each tick,
as the rest of `TickConfig`, to `Tick`, `TickTeams`, `RoundRunner.Step` or `TeamRunner.Step`; the fighters and their helpers read it. The WebAssembly build has no such option: it plays the corrected rules.

```mermaid
flowchart LR
  config["TickConfig.Ikemen100Bugs"] -->|"false, the zero value"| corrected["the five corrected rules"]
  config -->|true| bugs["v1.0.0's five rules"]
  corrected --> game["a game, the WebAssembly build"]
  corrected --> nightly["testdata/nightly-4aa65050<br/>7 matches, nightly-4aa65050.jsonl"]
  bugs --> reference["testdata/differential and testdata/collection<br/>every match recorded on v1.0.0, ikemen.jsonl"]
```

The diagram shows who plays what: a match folder says itself which one it wants. `match.json` with `"recordedOn": "nightly-4aa65050"` is played with the corrected rules and compared with `nightly-4aa65050.jsonl`;
one without `recordedOn` was recorded on v1.0.0, and is played with its five rules.

## The matches of the corrected rules

`testdata/nightly-4aa65050/<match>`, played by our own characters (`kfm-drill5`, `kfm-drill-departures`): each must be the nightly's on every tick, and must not be when v1.0.0's rules play it (`differential/nightly_test.go`).
They are not the reference: nothing but these five rules is taken from them.

The nightly moves every day, so they can be recorded again only from the build named in `ikemen.commit`, whose checksum it holds. `record.sh -r nightly -o <folder>` writes `ikemen.jsonl`, which takes the name `nightly-4aa65050.jsonl` in the match folder:
check that `ikemen.commit` still says 4aa65050.

## What goes with each rule

- **B1.** Only the time the guard holds changes. `guard.slidetime` keeps the default it has in v1.0.0 (`char.go:886`), so `ground.slidetime` here, and `guard.ctrltime` follows it: the guard slides no farther, and the control comes back when it did. The guard is longer
  for most attacks, and shorter for one whose `ground.slidetime` is above its `ground.hittime`.
- **B2.** The `p2stateno` of the attack with the `p1stateno` is not entered either, one written alone is. A throw, or any attack that makes its fighter unhittable, is still decided as in v1.0.0.
  In a tick with such a trade the hits land attacker by attacker, by id, as in the nightly (`char.go:14696-14950`), so that a third fighter in reach is hit, or not, as there: the one that has beaten another attack and entered its `p1stateno`
  is no longer hit by the one it traded with, and the one already hit does not beat the third (`traded-p1stateno-team`). Every other tick keeps v1.0.0's order, each fighter in turn taking the hits that reach it.
  MUGEN is not the same here: the plain hit always lands, but the other fighter enters its `p1stateno` unhurt or is hit, by the tick. The nightly is followed.
- **B3.** The attacker reversed cannot be hit by a third one in that tick, for its `unhittabletime` has begun.
  When another attack, that the `ReversalDef` does not reverse, touches its fighter in the same tick, the reversal now comes first. **With a `p1stateno`, that other attack misses the fighter in that tick**, which is on its way to that state:
  a `ReversalDef` against normal attacks, a normal attack from P2 and a special one from P4. v1.0.0 lands P4's on it and nothing is reversed (`char.go:10831`). Without a `p1stateno` the attack is reversed and the other lands, as in v1.0.0.
  An attack that still stands then hits it one tick later, so that it does not escape: the life lost is the one MUGEN 1.1 takes, where the attack lands at once and the `p1stateno` is never entered (`testdata/nightly-4aa65050/reversed-and-touched/mugen.json`).
  The nightly does all this. It follows from B3 and was not decided for itself.
- **B4.** Which of two attackers a `ReversalDef` reverses stays v1.0.0's choice, the first one looked at; the nightly takes the nearest.
- **B5.** In MUGEN 1.1 the enemy behind counts between 32 and 33 common units farther, not 30 (`testdata/nightly-4aa65050/nearest-enemy/mugen.json`). The nightly's 30 is followed.

## What they change in the matches of the store

The 264 matches of `testdata/collection` played with the corrected rules, one rule at a time (2026-12-28): 41 are no longer v1.0.0's. The figures are what `ikemen-trace check` calls regressions when it is made to play
these rules, which it never does by itself.

| Rule | Matches that part | |
|---|---|---|
| B1 | 40 | the first difference of 39 is the state of a guard that ends later, or sooner; the other is `tag-riesz-kirby-kfm-chaka`, which has a gap before |
| B3 | 1 | `zenia-valov-vs-kfm`, 688: a helper reverses Kung Fu Man's kick, which hits Zenia too in v1.0.0 |
| B2, B4, B5 | 0 | only the drill matches show them |

## What the nightly does otherwise, and is not taken

Met in its recordings of the drill matches (2026-12-27), or read next to the five rules. v1.0.0 is followed for all of them.

| What | Seen |
|---|---|
| Of the fighters an attack reaches, the nearest is looked at first, those with a `ReversalDef` before it (`char.go:14801-14813`) | drill-reversal-rules 412, 594 |
| A throw against a plain hit, or against a throw, and two `ReversalDef`s draw lots (`char.go:11729-11766`) | drill-trades 473, 1607; drill-reversal-rules 1321, 1412 |
| `guard.slidetime` is by default the `ground.slidetime`, even with a `guard.hittime` or for a character with an `ikemenversion`, whose `guard.ctrltime` is then the `guard.hittime` (`char.go:987-996`) | read only |
| The height of an enemy counts for the nearest one (`char.go:4307, 4323-4326`) | read only |
| The speed of a fighter that walks back in the tick its guard starts, -1.87 where v1.0.0 has -1.59 | drill-guard 235 |
| A `ReversalDef` with a `teamside`, and `MoveContact` after a hit that a `HitOverride` with `keepstate` covers; causes not looked for | drill-reversal-rules 685, 777 |
