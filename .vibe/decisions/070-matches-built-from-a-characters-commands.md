---
date: 2026-12-28
status: accepted
---
# Reference matches built from a character's commands, and traces that hold what the fighters make

**Context:** backlog item 129. The 222 matches of the store play random keys: 21 % of the attack states of their characters are entered, 11 matches reach a KO, and a trace told nothing of helpers, projectiles, explods and sounds. The Product Owner wants matches made on purpose, ten characters first.

**Decision:**
- `ikemen-trace coverage` measures what the matches show; a match is worth keeping for what it adds.
- `ikemen-trace build` looks for the moves on the engine, which plays as Ikemen GO on all the matches of the store, then writes scripts; the real program is run once, on the result. Where the two part, the match is worth more, not less.
- Full power and a long life are options of the program (`-p1.power`, `-maxpowermode`, `-p1.lifeMax`), never a change to its rules.
- A trace holds what the program's own Lua functions read (docs/differential.md, What a trace holds). Old traces stay as they are, and are compared on what they have.
- A match against the computer can be recorded and played again: the program draws the computer's keys and cheated commands from the seed, and the engine draws them in the same order.

**Reason:** a trace that only holds the fighters hid defects that a player sees or hears. The richer trace and the built matches showed those below; none was seen in the 222 matches.

| Rule | v1.0.0 | Seen in | The engine before |
|---|---|---|---|
| A helper has a player id: `ID`, `PlayerIDExist`, `playerid(n)`; the ids go on from a round to the next | `system.go:2162-2265`, `script.go:3089` | chaka-moves-1 (130), chaka-moves-ko (1740) | its player's id, and no one found |
| A postype is read by its first letter in a `.cns` | `compiler.go:6270-6297` | chaka-moves-1 (210) | whole words, `L` was none |
| A KO asks for the sound 11,0 | `char.go:12221-12231` | chaka-moves-ko (1058) | silent |
| A SuperPause asks for its `sound` | `bytecode.go:10521-10529` | homer-moves-2 (988) | silent |
| An explod placed on the opponent is bound to it for its bindtime, 1 by default | `char.go:1768, 1987-1994` | homer-moves-1 (1048) | left where the controller put it |
| `supermovetime` is for a SuperPause and `pausemovetime` for a Pause, each until an age | `char.go:1911-1923` | homer-moves-1 (2862) | either let it move in both, for ever |
| A bound explod is where its fighter is once pushed and held on the screen | `system.go:2888-2919` | ash-xiii-moves-1 (783) | where it was before |
| The letter of a file before a trigger, `sIfElse(...)`, in a `hitsound`, `sparkno` or `anim` | `compiler.go:6071-6115` | ash-xiii-moves-1 (1362: the Random it draws) | not evaluated when the attack is made |
| The least speed of a fall, -0.001, is in the attacker's space | `char.go:11166-11169` | ash-xiii-moves-2 (1982) | in the space of the one hit |
| `ScreenWidth` and `ScreenHeight` are decimal numbers | `bytecode.go:2336, 2342` | ash-xiii-moves-ko (609) | whole: half of 641 was 320 |
| The variables from `IntPersistIndex` and `FloatPersistIndex` on, and `map()`, go on to the next round | `system.go:2516-2526`, `char.go:3619` | ash-xiii-moves-ko (1491) | all started again at 0 |
| `bindid` binds an explod to whom it names; one with bind time stays where it is bound, or was made, whatever its velocity | `char.go:1759-2002` | homer-vs-computer-riesz (462) | `bindid` not read, moved by its velocity |
| A HitDef is the fighter's from the next controller on: `HitDefAttr` | `bytecode.go:7966-8000` | homer-vs-computer-riesz (710) | from the end of the state |
| `GameMakeAnim` makes an explod | `bytecode.go:7214-7271` | homer-vs-computer-riesz (805) | an event nobody drew |
| `HitAdd` adds to the hits received by the first target, or without a target by each enemy being hit, and to the combo of its side | `char.go:7521-7553` | kenshiro-moves-2 (1107), drill-explods (235, 304) | to the `GetHitVar(hitcount)` of all, no combo |
| An explod held since it was made does not end with its animation | `char.go:1955-1962` | kenshiro-moves-1 (3296) | it ended |
| An explod placed on a fighter is where the fighter is drawn: `size.draw.offset` and `Offset` count | `char.go:1773, 1990, 10141-10147` | lee-rekka-moves-1 (454) | at its position |
| Once the fight is over, a fighter turns toward the other without control too | `char.go:13261-13267` | lee-rekka-moves-ko (945) | only with control |
| `GameTime` goes on from a round to the next | `system.go:1806, 3989` | nakoruru-cvs-moves-ko (2221) | from 0 at each round |
| The distances, on both axes, of a character that a bind holds are from the place the bind gives it, for the choice of its P2 too | `char.go:8977-9012, 14297` | riesz-maab-moves-1 (790), drill-explods (572 on; the choice of the P2 by a test only) | from where it still was |
| The skip of the intros takes the explods away: `NumExplod` counts none | `system.go:2698-2736` | tag-riesz-kirby-kfm-chaka (117) | the count of the tick before, so Kirby did not make his again |
| An explod of an animation of `data/gofx` (`GO`, as `tag.zss` makes) exists | `compiler.go:6071-6115` | tag-riesz-kirby-kfm-chaka (411) | none; still none when a host does not give the animations |
| A helper is made at a float32 place | `char.go` (`Char.pos`) | tag-riesz-kirby-kfm-chaka (1063) | a distance of 35.999996 for 36 |
| Once the time is over, and with `noinput`, the keys do nothing | `char.go:9297-9310, 13280` | turns-ash-lee-nakoruru-kfm (982) | a move after the time |
| Nobody jumps between the decision and `over.waittime`, but with `postroundinput` | `char.go:11746-11747` | drill-wins (240) | a jump |
| A bound helper is drawn at its own place when its binder was updated first, even if a push of the tick before holds what the binder is drawn at | `char.go:9981-10015, 12431-12470` | simul-lee-nakoruru-homer-ash (1104) | held with its binder |
| Members that share their power have the highest cap of the first and the last one | `system.go:4231-4244` | simul-lee-nakoruru-homer-ash (1345) | the first one's |
| A round is won, and the match over, `over.hittime` after the decision: `RoundsWon`, `MatchOver` | `system.go:3331-3349`, `char.go:6109` | nakoruru-cvs-moves-ko (2981), drill-wins (237) | `RoundsWon` unknown, which stops a match; `MatchOver` at once |
| `RoundTime` starts again at each round | `system.go:2457, 2646`, `bytecode.go:3493` | drill-wins (595) | went on with `GameTime`, by the correction of `GameTime` above |
| A `ModifyExplod` acts before the update of the tick: a postype frees the explod and puts it back at 0, a `bindtime` cancels its step | `bytecode.go:6648-6673, 6821-6835` | drill-explods | bound still, one step ahead |
| On the screen, no bind holds an explod of a MUGEN 1.1 character placed from an edge | `char.go:1980-1987` | drill-explods | held in the tick it is made |
| `GameMakeAnim` without `value` shows animation 0; the `anim` of an `Explod` or a `SuperPause` may begin with a trigger | `compiler_functions.go:1181-1192`, `compiler.go:6071-6115` | drill-explods (510, 514) | an error, which stops a match |
| A `redirectid` may be the id of a helper: `RemapPal`, `TagIn`, `TagOut`, `LifebarAction` | `bytecode.go:4858-4874` | drill-explods (`TagIn`; the others by a test only) | nobody; -1, which is nobody's id (`system.go:1643-1646`), is so again |
| The effect of a `SuperPause` is in the space of the fighter, where it is drawn | `bytecode.go:10534-10550` | no recording: it has no id, which v1.0.0's Lua cannot read | 1 of scale, at the fighter's position |
| The max power mode and the most life of a host last the match | `system.go:4249-4303` | a test only | for the first round |
| A helper forgets the hits it received as a player does, keeps the combo of the other side, and can be hit first | `char.go:12085-12121, 12366-12372`, `fightscreen.go:5466-5480` | drill-helper-hits (240 on) | never forgotten, not counted |
| The damage of a hit is received when it is taken, a tick after the hit; none for one a `HitOverride` keeps | `char.go:8730, 12056-12061` | drill-helper-hits (237) | as the hit lands |
| A fighter that a controller moves on x looks again for the nearest of its enemies | `char.go:7465-7478, 14251-14330` | drill-nearest-again (236) | the P2 of the start of its turn |

**Not followed:** the echo of the KO sound (`ko.echo`, `char.go:12445-12460`), whose volume a `SoundEvent` cannot tell; a helper that a `TagOut` puts on standby; a drawn round that `maxdraws` gives to a side (`system.go:3336`; done on 2026-12-29, backlog item 139); the nearest enemy looked for again after the step of the velocity or when a bind moves an enemy, in the middle of a turn; a dialogue at the end of a match (`motif.go:3160-3172`, `system.go:3226-3271`, backlog item 131).

Two gaps were the comparison's own: the lengths of the common animations (`fightfx.air`) were not given to the engine, so an effect of `removetime = -2` never ended; and a match lost its settings (computer, most life, full power) in its second round.

## What was recorded, and what is open

49 matches were recorded (one more, zenia-valov-moves-ko, came last and is not kept): ten characters of different makes and Kung Fu Man against `kfm`, two against the computer, a Simul, a Tag and a Turns.
42 are in the store. Seven are not, because they show no attack nor situation that another does not: ash-xiii-moves-3 and -4, homer-moves-ko, kenshiro-moves-ko, kfm-moves-ko, kfm-zss-moves-3, nakoruru-cvs-moves-3.

Every match is identical to its end. Four were not when they were recorded, and three of the four hid more than their first gap: the table gives each cause.

| Match | First gap | Cause | Then |
|---|---|---|---|
| tag-riesz-kirby-kfm-chaka | 117 | the explods counted after the skip of the intros | 411 the `GO` animations, 1063 the place of a helper, 1077 the comparison's camera, whose zoom is a hair under 1 when its float32 edges are more than a screen apart (`camera.go:487`) |
| turns-ash-lee-nakoruru-kfm | 982 | the keys after the time | none |
| simul-lee-nakoruru-homer-ash | 1104 | the place a bound helper is drawn at | 1345 the shared power cap |
| nakoruru-cvs-moves-ko | 2981 | `MatchOver` 10 ticks early | none |

The first version of this decision deduced from a digit of the last one that Ikemen GO gave 10000 to the score of Nakoruru and the engine 30000. It is so: the 10000 is the bonus of her life, the engine added 20000 for a match over (`groove.cns`, `20000 * root,var(55)`), and with the correction every digit is the recorded one until the match ends.

`TestSameMatch` fails for its 19 matches. Its digest reads the state by reflection, so the fields added change it from tick 1. The state of each match was compared with v2.113.0's field by field, the new fields left out:

| Match | What else changes, from which tick | Correction |
|---|---|---|
| kfm-mirror, kfm-simul, kfm_zss-mirror, demitri, athena, ant-man, naruto, naruto-sennin, rock-lee | nothing | |
| hiryu (1), morrigan (1), blanka (200) | the place and the kind of a helper's bind that is over, now forgotten; morrigan's list of explod ids for tick 16, emptied by the skip of the intros | `resetBind`, the skip |
| felicia (1) | the ids of the helpers its variables hold; the explods it makes again a tick after the skip of the intros sooner (16, 17) | helper ids, the skip |
| jojo (10, 140) | the same ids; for 5 ticks from 140 its helpers | helper ids |
| baiken (17) | an explod whose id is that of a helper | helper ids |
| amaterasu (323) | the angle a bound helper is drawn at, computed from its distances | the distances of a bound character |
| sasuke (16) | the explods made again after the skip of the intros | the skip |
| simul-corpus (1, 16, 217, 380) | what felicia and sasuke, who play in it, show alone; a `GameMakeAnim` no longer an event; a fighter in another state for 4 ticks, then other random numbers for 14 | the same; `GameMakeAnim`; the distances of a bound helper |
| kfm_zss-tag (204) | the keys and the commands of a fighter that `tag.zss` gives `noinput` | `noinput` |

The places, lives and states of the players are the same in all of them but simul-corpus, where a player's state differs from 380 to 383. No recording of that match says which is right; the rule is the one drill-explods shows.

The ticks given above for chaka-moves-1 are those of a first recording, not kept: the match of that name in the store has another script. The store's chaka-moves-ko is the first recording.

Three kept matches add no attack nor situation by the measure (chaka-moves-ko, lee-rekka-moves-ko, nakoruru-cvs-moves-ko): each showed a divergence of the engine. So did simul-lee-nakoruru-homer-ash.
