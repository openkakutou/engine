---
date: 2026-12-27
status: accepted
---
# The last rules of Ikemen GO v1.0.0, each shown by a match of our own characters
**Context:** backlog item 127 listed what the engine still took from the development version 54d4148a, found by reading only. The Product Owner wants the engine as faithful as possible, to have matches that guard against a regression: a recorded match is worth keeping only when the engine plays it right.

**Decision:** every rule is first shown in a match played by the real program, then followed.

- The fighters are ours: `chars/kfm/kfm-drill.cns`, `kfm-drill2.cns` and `kfm-drill3.cns`, over Kung Fu Man's sprites and animations. A button, alone or with a direction, enters one state, one situation each; the start button puts everyone back in place. The frame shown, the third of the light punch, holds its boxes for the whole attack, so that everything happens in the tick a controller runs in.
- What the recording does not hold is written into what it does: the state of 8000 gives its `power` the value of a trigger.
- A script says, before each line that presses a button, in which tick who enters which state.
- The 25 matches are committed whether the engine was right or not. Lines below are v1.0.0's.

| Rule | v1.0.0 | Seen in | The engine before |
|---|---|---|---|
| Who hits whom first: each fighter in turn, those with a `ReversalDef`, then with a `HitDef`, then by id, is hit by the others in run order; the trade is part of it (`hittableByChar`) | `char.go:10706-10788, 13445-13657, 14158-14207` | drill-trades, -ik (from ticks 467, 629, 710 and 791), drill-simul | each attacker in turn, the nearest first; a pair decided once, a throw drawn against any attack |
| An attack spent on its only target, or reversed, is no attack any more | `char.go:1018-1022, 12999-13003` | drill-reversals (801) | it could still answer another |
| Unhittable after a `ReversalDef`, `forcenofall`, a `HitOverride` against it, helpers | `char.go:966-981, 13542-13647` | drill-reversals (from ticks 548 and 710), drill-helper-reversals, drill-forcenofall | not there |
| A `HitDef` given in a hit pause hits | `char.go:12409-12411` | drill-reversals (565) | left out |
| A state entered in a hit pause runs twice a tick until it ends | `char.go:11990-11994` | drill-persistent, -ik (230) | once |
| The time to move in a pause stops in a hit pause; more than the pause is none | `char.go:9165-9190, 11783-11833` | drill-pauses (239) | it ran on; cut to the pause |
| Projectiles that meet: hit pause of the survivor; one with no hit left meets too, and one that is cancelled goes on until its turn ends; two of one fighter when their `affectteam` says so | `char.go:2721-2824` | drill-projectiles (350); drill-projectile-trades (246, 546) | only the hits counted; enemies only |
| The round's time counts before the clock steps | `system.go:3316-3330` | drill-timeover, -draw (440) | after, one tick late |
| Ids of the members that join in Turns | `system.go:2163-2212` | drill-turns (240 of the 2nd and 3rd parts) | those of the slots |
| Corner push in the air | `char.go:919-928` | drill-corner-ik (513) | the ground velocity |
| `map()`, the enemy behind, `P2BodyDist Y`, the ids in a match of two | `bytecode.go:3412`, `char.go:9052-9072, 14294-14302` | drill-readings, -ik (237, 252, 300), drill-nearest (258) | whole numbers kept; 30 of the common space; `P2Dist Y` |

```mermaid
flowchart TD
  A[Fighters act, in run order] --> B[Bodies push each other]
  B --> C[Projectiles move, then meet]
  C --> D{Each fighter in turn:<br/>ReversalDef, HitDef, others, by id}
  D --> E[For each other fighter, in run order:<br/>does its attack reach this one?]
  E --> F{Does this one's own attack<br/>answer and win?}
  F -- yes --> D
  F -- no --> G{Was the attacker already hit,<br/>and has its attack a p1stateno?}
  G -- yes: the throw fails --> D
  G -- no --> H[The hit lands]
  H --> D
  D --> I[Projectiles hit, on each fighter in run order]
```

The diagram shows the hits of one tick: why, of a hit and a throw that touch each other, only the one looked at first lands.

**Not recorded, and why**
- The place of a hit spark and the message "Reversal" of the lifebar are not in a recording, which holds the fighters only: the first is followed by reading, with a test; the second is the content's, `data/functions.zss`, now v1.0.0's in the reference files.
- The two constants: a one-on-one match of the comparison loads no `common.const`.
- "The speed under which a fighter stops leaves out the screen's width" was a wrong reading: Ikemen GO divides a character's space by the screen's width when it loads it (`char.go:3857`) and takes it out again there (`9836`); the engine's space is always the one of 320.

**Reason:** a rule read in the source alone was wrong once above, and the recordings showed nine more than the list had: the pauses, the pause of a projectile, the projectile cancelled that still meets others, the state that runs twice, the attack in a hit pause, the time over, the spent attack, the id in parentheses, the enemy's id.

**Rejected alternatives:** characters of the collections, which show a rule by chance, in the middle of others, and cannot be committed.

**Consequences:** a host reads `Default.Legacy*` constants, and a timed round ends a tick earlier.
