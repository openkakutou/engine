---
date: 2026-12-27
status: accepted
---
# What a second reading of the rules and 19 matches of real characters corrected
**Context:** an independent review of decision 065 found nine defects, and the characters whose control fights the change of rules had moved were recorded against Ikemen GO v1.0.0.

**Decision:** each is shown on the real program first where a recording can show it, then followed. Lines are v1.0.0's; the tick is the first one the engine played otherwise.

| Rule | v1.0.0 | Seen in | The engine before |
|---|---|---|---|
| The round is decided again at every step until `over.hittime`: a KO counts in the step after the decision, then the time; the lives are compared in parts of the most, to a thousandth, one on one too | `system.go:1796-1798, 3326, 3495-3609` | drill-round-end (a round each: 259, 865, 1470, 2079, 3287, 3811, 4337), drill-round-end-life (260, 865) | decided once; raw lives one on one |
| `Alive` is a flag set at the end of an action, which sends one that no hit holds to 5030; the bounce of one never hit | `char.go:1141, 5225, 12218-12244` | drill-round-end (259, 271) | life above 0; no 5030, no bounce |
| A ReversalDef has the owner of the state that gave it, `hitonce`, a `teamside`, no HitDef beside it, and meets others | `char.go:841, 844-850, 10740-10747, 10820, 13452, 13517, 13641` | drill-reversal-rules (230, 412, 503, 594, 685, 1139, 1230, 1321, 1412) | the slot of player 1; none of them |
| No hit pause from its own attack for a fighter hit before in the tick, `keepstate` included | `char.go:11327, 13620-13637` | drill-reversal-rules (777, 959, 1050) | it was paused |
| An attack that hits, then is reversed, has no contact | `char.go:5639-5669, 13560` | zenia-valov-vs-kfm (688), drill-reversal-rules (1777, 1868) | both read |
| Numbers with many decimals | `evalI` | donkey-kong-sd-vs-kfm (301) | read as 0 |
| `AttackDist`: `value`, `width` | `compiler_functions.go:3892-3899` | buu-vs-kfm (454), koichi-vs-kfm (1153) | read as `x`, which does not exist |

The spark of a reversal, whose roles are the other way round (`char.go:11540-11542`), is not in a recording: it is followed by reading, with a test.

**The recorder** keeps a trace once it has two runs more than all the others together, refuses one that stops before its script without a cause, and gives no baseline to a match that is not identical unless told to. The store counts a folder without a match and a repository character that is not there as errors.

**Reason:** seven of the nine could be recorded, and the recordings gave two more that nobody had read: `Alive` and the bounce.

**Consequences:** a host counts a win when the round is over, not at the first decision.

## The KO is a flag, everywhere

A review of these corrections found the flag read in some places and the life in others. `match.FighterState.KnockedOut` is now the one thing that says it:

- it is set once everyone has acted (`char.go:13386-13399`), on who has no life, unless a pause or a hit pause holds it, or a `NoKO` of its own or a `GlobalNoKO` of anyone spares it (`12218-12221`);
- the decision of the round, the poses, the pushes, getting up and the red life read it (`system.go:3469, 3529`, `char.go:8872, 11791, 11794, 12021, 12246`), and a life put back leaves it (`8698-8743`);
- nobody alive loses life once `over.hittime` has passed, by a deadly hit, a helper's or a `TargetLifeAdd` neither (`8738-8741`);
- a member that belongs to no side counts neither for the KO nor for the score on time, and takes no pose (`system.go:3528, 3566`, `char.go:5231`).

| Shown by | Tick |
|---|---|
| drill-alive, a round each: killed in a pause, in its own hit pause, under `NoKO`, under `GlobalNoKO`, healed once knocked out, killed after `over.hittime`, killed by a target order | knocked out at 214, 807, 1393 and 1979; its life changes at 2515, 2521 and 2529; nothing from 3221 on; 3743 |
| drill-neutral | 469 |

One point of the review is contradicted: a `ReversalDef` that is spent guards no more. The end of the tick of its contact makes its `reversal.attr` one that is none (`char.go:12537-12541, 1018-1022`), and in drill-reversal-rules the second attacker hits it at tick 2151.

Training, which Ikemen GO plays under `GlobalNoKO`, `NoKOFall` and `NoKOVelocity` (`data/training.zss`), is `TickConfig.NoKO`; a host that heals a knocked out fighter by hand calls `FighterProgram.Revive`.
