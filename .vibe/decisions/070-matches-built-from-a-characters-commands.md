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
| `HitAdd` adds to the hits received by the first target | `char.go:7521-7540` | kenshiro-moves-2 (1107) | to the `GetHitVar(hitcount)` of all |
| An explod held since it was made does not end with its animation | `char.go:1955-1962` | kenshiro-moves-1 (3296) | it ended |
| An explod placed on a fighter is where the fighter is drawn: `size.draw.offset` and `Offset` count | `char.go:1773, 1990, 10141-10147` | lee-rekka-moves-1 (454) | at its position |
| Once the fight is over, a fighter turns toward the other without control too | `char.go:13261-13267` | lee-rekka-moves-ko (945) | only with control |
| `GameTime` goes on from a round to the next | `system.go:1806, 3989` | nakoruru-cvs-moves-ko (2221) | from 0 at each round |
| The distances of a helper bound to its parent or root are from the place the bind gives it | `char.go:8980-8992` | riesz-maab-moves-1 (790) | from where it still was |

**Followed in part, for want of a match that shows the rest:** the echo of the KO sound (`ko.echo`, `char.go:12445-12460`), whose volume a `SoundEvent` cannot tell; `HitAdd` without a target, which gives its hits to the enemies being hit (`char.go:7541-7552`).

Two gaps were the comparison's own: the lengths of the common animations (`fightfx.air`) were not given to the engine, so an effect of `removetime = -2` never ended; and a match lost its settings (computer, most life, full power) in its second round.

## What was recorded, and what is open

49 matches were recorded (one more, zenia-valov-moves-ko, came last and is not kept): ten characters of different makes and Kung Fu Man against `kfm`, two against the computer, a Simul, a Tag and a Turns.
42 are in the store. Seven are not, because they show no attack nor situation that another does not: ash-xiii-moves-3 and -4, homer-moves-ko, kenshiro-moves-ko, kfm-moves-ko, kfm-zss-moves-3, nakoruru-cvs-moves-3.

Four differ and their cause is not found. They are in the store with that gap as their baseline:

| Match | Tick | Ikemen GO | The engine |
|---|---|---|---|
| tag-riesz-kirby-kfm-chaka | 117 | Kirby, not leading, makes explod 9876 (his state -2 asks for no `MatchOver`, `lose` nor `NumHelper(2957)`) | none |
| turns-ash-lee-nakoruru-kfm | 982 | P2 lands (52) | P2 enters 421 |
| simul-lee-nakoruru-homer-ash | 1104 | an explod of Nakoruru's bird at y -49.25 | -39.5 |
| nakoruru-cvs-moves-ko | 2981 | a KO gives 10000 to her score, `var(50)` | 30000 |

`TestSameMatch` fails, its matches differing from tick 1. Its digest reads the state by reflection, so the fields added here are enough to change it, but that they are the only cause was not checked.

The ticks given above for chaka-moves-1 are those of a first recording, not kept: the match of that name in the store has another script. The store's chaka-moves-ko is the first recording.

Three kept matches add no attack nor situation by the measure (chaka-moves-ko, lee-rekka-moves-ko, nakoruru-cvs-moves-ko): each showed a divergence of the engine. So did simul-lee-nakoruru-homer-ash, whose gap is open.
