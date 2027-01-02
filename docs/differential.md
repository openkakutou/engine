# Differential conformance against Ikemen GO

Backlog item 036, decisions `036` (traces) and roadmap `038` (Ikemen GO is the
reference; decision `056`: its last stable release, v1.0.0). The engine and the published
Ikemen GO v1.0.0 play the same scripted match;
the `differential` package compares their state frame by frame and reports
the first frame where they differ.

The engine corrects five bugs of v1.0.0 (`docs/departures.md`). A match recorded on v1.0.0 is played with these bugs
(`TickConfig.Ikemen100Bugs`), so that it stays comparable on every tick: `RunEngine` asks for them.

```
inputs.txt + seed ──► cmd/ikemen-trace replay ──► .replay ──► Ikemen GO (Docker) ──► stdout
                                                                                      │ extract
testdata/differential/<match>/ikemen.jsonl  ◄─────────────────────────────────────────┘
        │ committed
        ▼                                         inputs.txt ──► engine run (differential.RunEngine)
  differential.Compare  ◄────────────────────────────────────────────────┘
        │
        └─► report line, and a failure when the identical frames fall below baseline.json
```

The diagram shows the two sides: Ikemen GO is run once, locally, to record a
trace that is committed; CI only runs the engine and compares.

## The three sets of matches

```mermaid
flowchart TB
  ikemen["Ikemen GO v1.0.0 (Docker, once)"]
  collection["the player's collection<br/>(characters, never committed)"]
  engine["the engine of today"]
  yesterday["the engine of the last accepted change"]
  committed["testdata/differential<br/>characters of the repository"]
  store["testdata/collection<br/>344 matches, 30 with characters of the repository only"]
  same["samematch<br/>19 matches"]
  nightly["testdata/nightly-4aa65050<br/>7 matches of the corrected rules"]
  build["the nightly 4aa65050 (Docker, once)"]
  ikemen -->|traces| committed
  ikemen -->|traces, compressed| store
  yesterday -->|digest of the whole state| same
  collection --> store
  collection --> same
  engine -->|"v1.0.0's five bugs"| committed & store
  engine -->|"as the game plays"| same & nightly
  build -->|traces| nightly
  committed & nightly -->|every match| ci["go test ./... (CI and local)"]
  store -->|the 30| ci
  store -->|the 344| check["ikemen-trace check (local)"]
  same -->|4 in CI, 19 locally| ci
```

The diagram shows where each set's expected values come from, what it needs, and which command plays it.

| Set | Says | Needs | When |
|---|---|---|---|
| `testdata/differential` | the engine plays as Ikemen GO | nothing | a rule shown with a character of ours or Kung Fu Man: always here first, CI holds it |
| `testdata/collection` | the same, on real characters | the collection for 314 of the 344 | before a change of the engine is released, and after any change of a fight's rules |
| `samematch` (`docs/samematch.md`) | the engine plays as before, right or wrong, to the last bit of its state | the collection for 15 of the 19 | a change that must change nothing (speed, order of the code); it says nothing of Ikemen GO |

## The collection's matches

```
go run ./cmd/ikemen-trace check testdata/collection
```

plays the 344 matches one after the other (eleven minutes of processor time, 2026-12-28) and prints a line for each that is not what its
baseline says, with the first tick and the first field that differ, then the count of each outcome:

| outcome | meaning | fails |
|---|---|---|
| `kept` | its figures are its baseline's | no |
| `REGRESSION` | they are not | yes |
| `not played` | a character is not on this machine | no, and it is not counted with those kept |
| `character changed` | the collection's character is not the one recorded | yes: record the match again |
| `ERROR` | it could not be read or played: a folder without a match, a character of the repository that is not there, a trace cut short | yes |

The characters are not in the repository: a match names them by their path in the `chars` folder of
the collection (`Marvel/Dark Phoenix/Dark Phoenix.def`), and a path that starts with `chars/` is one of `testdata/reference`.
The collection is the folder `OPENKAKUTOU_COLLECTION` names, else `~/workspace/ikemen-quick-versus`.
`go test ./differential` plays the matches that need none of them, in CI too.

A folder of the store is a match folder (below) with two changes: the trace is `ikemen.jsonl.gz`, and
`content.sha256` holds a checksum of each character of the collection. The checksum is of the names and the content of the
files of the character's folder, but pictures, sounds, palettes and archives, which no fight reads.

Every match of the store is identical to Ikemen GO on every tick. One that differs from its baseline is reported whichever way it goes: a gap that closes asks for its new baseline.

To record a new match there (its characters are copied from the collection into a copy of Ikemen GO, the rest as below):

```
go run ./cmd/ikemen-trace new -match testdata/collection/<name> -p1 "Series/Fighter/Fighter.def" -p2 chars/kfm/kfm.def -seed 7 &&
  differential/record/record.sh -w /tmp/ikemen-work testdata/collection/<name>
```

`new` writes `match.json` and random inputs (`-idle` for a character whose intro is longer than 210 frames); write them by hand for a scene of your own. The recorder writes the trace, the
checksums and, when the engine plays the match tick for tick, the baseline: one that is not identical shows a gap to look into, and gets a baseline only with `-g`. A character whose folder has the name of one that Ikemen GO or the repository has is refused.

## What the matches cover

```
go run ./cmd/ikemen-trace coverage testdata/collection
go run ./cmd/ikemen-trace coverage -adds <match> testdata/collection
go run ./cmd/ikemen-trace coverage -character "Series/Fighter/Fighter.def" testdata/collection
```

The first reads the traces and prints, for each character, how many of its attack states (`movetype = A`, 200 to 4999) a player was in,
then the situations met: KO, several rounds, time over, team modes, computer, stance of the fighter hit or guarding, helpers, projectiles,
explods and sounds. The second prints what no other match shows, the third each attack of one character. No engine runs.

Next to the attacks a character's files define stand those its player can enter, followed from the files alone (`differential/moves.go`):
from the states a fighter is always in, through `ChangeState`, `p1stateno` and the like. The others are entered by a helper only, by the fighter
that is hit (`TargetState`, `p2stateno`), by the computer only (`AILevel`), or no controller names them. A computed number whose value no literal shows is taken for unnamed, and an attack
that lasts no whole tick (Kung Fu Man's 800, whose throw enters 810 at once) is in no trace.

## Matches built on purpose

```
go run ./cmd/ikemen-trace build -name <name> -p1 "Series/Fighter/Fighter.def"
differential/record/record.sh -w /tmp/ikemen-work testdata/collection/<name>-1 ...
```

`new` draws keys by chance, `build` looks for the ones that show something. It gives each command of the character's `.cmd` on the engine, and writes the scripts of what worked:

```mermaid
flowchart TD
  cmd["each command its controllers ask for"] --> alone["given near, far, crouching, rising, falling,<br/>with forward or back held"]
  alone --> kept{"does an attack start,<br/>or touch in a new way?"}
  kept -- no --> dropped["dropped"]
  kept -- yes --> follow["the commands that ask for that state,<br/>0 to 46 ticks later"]
  follow --> modes["the missing ones again, after a move that<br/>changes the character's variables, then with 15 % of life"]
  modes --> others["the shortest attempt of each attack against P2<br/>crouching, jumping, guarding high and low, attacking"]
  others --> script["scripts: what adds the most for its length first,<br/>both fighters back to a stand between two moves"]
```

The diagram shows the search: each box makes attempts from a copy of the match, and only those that show something new are written.

- **Power.** The first match gives both the full power at its start (`p1power`, `p2power`) and lets them spend it; the next ones keep it full (`maxPower`). Both are options of the real program
  (`-p1.power`, `-maxpowermode`), no rule is changed.
- **Life.** `p1lifeMax` and `p2lifeMax` (`-p1.lifeMax`) are 20000, so that no attack ends the match. One match gives P1 little life, and `<name>-ko` is two rounds won by a KO with the characters' own life.
- **What is not found** is printed with the commands that lead to it (`not entered: 920 (holdfwd+z)`): a mode chosen before the fight, a condition on the opponent, a distance the search does not try. A script written by hand can show it.
- Before each move, the script says in which tick it starts, what it is and what P2 does.

## The drill matches

`drill-*` are played by characters of our own (`testdata/reference/chars/kfm/kfm-drill*.def`, decision `065`): Kung Fu
Man's sprites with states made to show one rule each. A button, alone or with a direction held, enters one state; start
puts everyone back at 25 from the centre. `inputs.txt` says, before each line that presses a button, in which tick who
enters which state and what it is; the states and their notes are in `kfm-drill.cns`, `kfm-drill2.cns`, `kfm-drill3.cns` (projectiles that meet), `kfm-drill7.cns` (whose version a rule follows, what is read of a fighter before it acts), `kfm-drill8.cns` (HitAdd, explods that are modified, distances of a bound character, rounds won, hits on a helper, the nearest enemy after a PosSet), `kfm-drill9.cns` (the tags of a `Dialogue`), `kfm-drill10.cns` (who gets the points), `kfm-drill11.cns` (who gets the flags of an `AssertSpecial`) and `kfm-drill-departures.cns` (the matches of the corrected rules, `docs/departures.md`). To show a new
rule, add a state to one of them and a few lines to a script: no sprite nor animation is needed, the third frame of
the light punch (animation 200) is shown for the whole attack and its boxes reach 61 in front. What the trace does not
hold is written into what it holds: state 8000 of `kfm-drill2.cns` gives its `power` the value of a trigger.

They are played in MUGEN 1.1 too, and `mugen.json` beside each says what was seen there (`docs/mugen-witness.md`).

## A match folder

`testdata/differential/<name>/`:

| file | content |
|---|---|
| `inputs.txt` | (a line `sync` stands where a Turns match loads the next member, see Turns) the input script: one line per run, `<frames> <p1> <p2>` (`<frames> <p1> <p2> <p3> <p4>` in a team match; a two-player line leaves P3 and P4 at rest); a player is `-` or letters, directions `U D L R` (screen directions, not facing-relative) and buttons `a b c x y z s w` (`w` is the tag command of `data/common.cmd`); `#` starts a comment |
| `match.json` | `recordedOn` (absent for v1.0.0; `nightly-4aa65050` for the matches of the corrected rules, whose trace is `nightly-4aa65050.jsonl`, `docs/departures.md`), `mode` (the game mode of Ikemen GO the match was recorded in, `training`; absent for a quick versus; the engine's own run plays none, only a game that loads the mode's files reads it), both characters (`.def` paths under `testdata/reference`; a team match adds `p3`, `p4`, `p3x`, `p4x`, `tmode1`, `tmode2`, see Team matches), `stage` (the stage `.def` as Ikemen GO names it, passed to `-s`), `seed`, start x of each fighter, `leftbound`/`rightbound`, round `timings` (`startWaitTime`, `ctrlTime`, ..., `overHitTime`, `overForceWinTime`; 0 is Ikemen GO's default), and for a one-on-one match `rounds` (how many rounds it plays, passed as `-rounds`: P1 must win each) and `p1life`, `p2life` (a fighter's life in round 1, passed as `-p<n>.life`), `p1lifeMax`, `p2lifeMax` (its most life, `-p<n>.lifeMax`), `p1power`, `p2power` (its power at the start, `-p<n>.power`), `maxPower` (the power always full, `-maxpowermode`), `score` (the points of each side are compared, `sc` in the trace; the fighters then load `data/functions.zss`, `action.zss` and `score.zss`, and `time` must be given, since a bonus depends on the time left), `ai` (the level of each computer, `-p<n>.ai`), `time` (the round's seconds, passed as `-time`; without it no script is long enough for the 99 of the program to run out), and for a stage other than stage0 `camera` (`boundLeft`, `boundRight`, `tension`, `screenMargin`, `boundHigh`, `boundLow`, `verticalFollow`, `floorTension`, `groundLevel`, checked against the stage) and `stageMusic` (the stage names a music: Ikemen GO draws one of the match's random numbers each time a round starts, `music.go:390-466`) |
| `ikemen.jsonl` | the recorded Ikemen GO trace, one JSON frame per line, one line per tick; as long as the script unless the match has a KO (see Conventions) |
| `ikemen.commit` | provenance: `commit <sha>` of the build, `release <tag>` when it is a stable release, `zip-sha256 <sha>` of the zip used |
| `baseline.json` | `{"identicalFrames": N, "matchingFrames": M}`: the two figures the engine must keep |

Every match folder must hold all of these: a folder without trace or baseline
fails the tests.

Every player is scripted, or a computer (`ai`) whose keys and cheated commands both programs draw from the seed, which is fixed. The first
210 frames of a one-on-one script are the intro (the fight starts at tick 208).

## Recording a trace

Needs `gh` (logged in), Docker, Go, `unzip` and `sha256sum`. From the repo root:

```
differential/record/record.sh -w /tmp/ikemen-work testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
go run ./cmd/ikemen-trace compare -update-baseline testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
```

`record.sh` takes the release v1.0.0 (`-r` for another, see Which version). It reads the build's commit, downloads it and checks its SHA-256
against `SHA256SUMS.txt`, installs `differential/record/okdiff.lua` as an
Ikemen GO module, and copies both `common1.cns` and `common1.cns.zss` from
`testdata/reference` over the build's, and `tag.zss`, `common.cmd` and `common.const`,
so the trace runs the common data the engine loads. It runs `ikemen-trace setup -match <dir> -ikemen <unpacked Ikemen GO>`, which
loads `match.json` (the one parser of the format) and fails, naming the key,
both values and the file, unless the stage named in `match.json` has the same
`leftbound`, `rightbound`, `p1startx` and `p2startx` (`[PlayerInfo]`) and
`data/fight.def` has the same `[Round]` timings (`start.waittime`, `ctrl.time`,
`over.waittime`, `over.wintime`, `over.time`, `callfight.time`, `over.hittime`, `over.forcewintime`); a key the file
leaves out is Ikemen GO's code default (`fightscreen.go:3301-3312`), and a 0 in
`match.json` is the engine's `round.DefaultTimings`, the release's own
`data/fight.def` (ctrl.time 50, over.time 300, callfight.time 60). On success it
prints `p1=` to `p4=`, `stage=`, in a team match `tmode1=` and `tmode2=`, and what the match writes
of `rounds=`, `life1=`, `life2=`, `ai1=` and `ai2=` lines, which the script runs Ikemen GO with (`-p3 ... -p3.input 3`, `-tmode1 N`: a partner reads its own
replay controller, Ikemen GO's default being the pad of its side, main.lua:1074-1080).
It then writes the `.replay`
file (`ikemen-trace replay`, which prints the frame count), runs Ikemen GO
under Xvfb with software OpenGL, and extracts the `IKEMEN_DUMP:` lines it
prints into `ikemen.jsonl`, failing unless there is one per
script frame (a match with a life or several rounds ends before its script: any number is taken). The module dumps every player present (P1 to P4). The module's keys are the JSON names of `differential.Frame` and
`differential.Fighter` (a test checks it). Commit `ikemen.jsonl`,
`ikemen.commit` and `baseline.json`.

## What a trace holds

A line is a tick: `t` the tick, `rs` the round state, `p` the fighters (`differential.Fighter`), and since 2026-12-27 `d`, what else is in the match (`differential.Detail`). Traces recorded before have no `d` and are compared on the rest.

| in `d` | holds | read by | not there |
|---|---|---|---|
| `h`, helpers | player, helper id, state, animation, place, speed, life, move and state type | `helper(-1, n)` | its variables |
| `pr`, projectiles | player, id, animation, place, speed, facing, hits left | `projVar` | one that has hit or is being removed (`isActive`, v1.0.0, `char.go:2559, 7679`) |
| `ex`, explods | player, which of its fighters made it, id, animation, place, facing, age | `explodVar` | those the program makes itself, which have no id: hit sparks, dust, the effect of a SuperPause (`matchId`, `char.go:1849`; an `Explod` that writes no id has 0); one whose helper is gone |
| `snd`, sounds | player, group, number, channel | `soundVar` | below |

- The place of a projectile or an explod is in the space of who made it, as the program keeps it.
- **Sounds.** `soundVar` tells the first sound of a player and its helpers, and the one of each channel 0 to 15 of the player. The recorder stops them all once read, so that the next tick's are told apart. So the
  comparison asks that each sound of the trace is one the engine asks for in that tick, and that the engine asks for none when the trace has none. A second sound without a channel in one tick is not seen; whether it is of the character or common is not told; a sound the file does not hold is never played. A sound of channel 0 of a fighter hit in the same tick is stopped by the hit, and left out on both sides.
- The recorder replaces the sounds of its copies by a tenth of a second of silence under the same numbers: mixing the real ones made the program late, and a late frame is skipped. No rule reads a sound but the trigger `SoundVar`, which no character of the collection has (`grep`, 2026-12-27).
- The tick after the match's end has no `d` on the engine's side: the real program has taken the helpers and explods away before it plays it (`chaka-moves-ko`).
- The reading changes nothing: `sagat-cvs2-vs-kfm` (helpers, projectiles and explods all along) and the Simul match of the store recorded again with it have, on every tick, the fighters of the traces recorded without it. `OK_DETAIL=0` in the recorder's environment leaves it out.
- Not read, for the program does not show it: hit sparks, the place of a spark, afterimages, palette effects, the camera's shake, texts of the lifebar.

## Which version

```
differential/record/record.sh -w /tmp/ikemen-work -r nightly -o /tmp/traces-nightly testdata/differential/kfm-mirror
```

The reference is v1.0.0 (81c6da71, roadmap decision `056`): it is the default, and the committed
traces are recorded on it. `-r` takes another release of Ikemen GO by its tag, `-o` writes the traces
somewhere else than in the match folders, to compare two versions.

The program is the published one, never a rebuild. What v1.0.0 needs that a nightly does not
(read in both sources, and seen by running both):

- no `-debugdump`: it is newer than v1.0.0. The module prints the frames itself (`OK_DUMP=module`),
  from the hook `loop`, which `uiAction` runs (v1.0.0 `system.go:3000-3008`) at the point of the main loop where a
  nightly dumps, and from the debug status, which is asked for each frame drawn. The second is
  needed in the KO slow motion only, where a tick ends on a frame that `loop` does not see;
- three more libraries in the container: libXss, libgbm, libdecor;
- the replay file, the module's folder (`external/mods`), the Lua names the module reads, `-loadmotif`, `-p<n>` and `-s` are the same.

The recorder puts five files of `testdata/reference` over the build's `data/` for any version.
v1.0.0 ships four of them (not `common1.cns`), the same as ours. The other files of `data/` are the
build's own: `system.zss`, `functions.zss` and `guardbreak.zss` are not the same in the two
versions, and `system.zss` changes the play (the first tick after a hit).

## No frame skipped

Ikemen GO skips the drawing of a frame when it is late, and the animation of a projectile only moves on with
a frame that is drawn (see "A recording with projectiles is one of several"). Under Mesa's
software OpenGL a frame of 1280x720 takes 22 ms where 16.7 are allowed: four frames in ten
were skipped in a match of Kung Fu Man against himself, on a machine that did nothing else. So:

- the container loads `nodraw.so` (`nodraw.c`, `LD_PRELOAD`), which makes the OpenGL calls that draw do
  nothing. The program is unchanged and nothing it plays with reads the picture. A frame then costs next to nothing;
- the module prints a line for each turn of the main loop and one for each frame drawn;
  `record.sh` counts the turns that were not drawn and throws away a run that has one while a projectile exists or in the 90 ticks after one, whose animation alone depends on it. A trace is kept once
  it has two runs more than all the others together: two runs that agree, or three when one was different, and so on; the recorder gives up after seven, or after fifteen with those thrown away. The first ten ticks are left out: the first frame after the loading
  is always late, and no projectile exists yet.

Two runs, because one can be wrong without a frame skipped: of four recordings of `kfm-time-over-low-life` on 2026-12-27,
two had both fighters press "start" from the start of the fight, which the script does not, and one stopped 190 ticks early. The cause is not known, and neither came back in six
runs of the same match later that day. What those six did show: the program prints a tick once or twice as the machine goes (1584 or 1585 lines for 793
ticks), so the raw output of equal fights differs; the recorder compares the ticks, each counted once (`uniq`), and the six are the same. A trace that stops before its script, with no
KO, time over nor end of the match to explain it, is refused too (`CheckLength`), by the recorder and by `check`. Neither fault can be in a match that is
identical on every tick: the comparison counts a frame one side lacks, and the engine plays the script alone.

Checked: the same match recorded twice gives the same bytes, and the `kfm-mirror` trace that was committed before,
recorded on a nightly, comes back byte for byte from the nightly fbc481fa (2026-11-18) under the new recorder. It does not from a nightly
of today (4aa65050, 2026-12-26: a velocity from tick 234 on): a nightly moves, a release does not.

## Team matches

`kfm-simul` (2v2 Simul: P1 and P2 are `kfm`, their partners P3 and P4 `kfm_zss`, so both
loaders are exercised in one recorded run; the mirrors already cover each alone) and
`kfm_zss-tag` (2v2 Tag) play through `engine.TeamRunner`. `match.json` adds:

| key | content |
|---|---|
| `p3`, `p4` | the partners of P1 and P2 (`.def` paths under `chars/`) |
| `p3x`, `p4x` | their start x. `setup` checks them against the stage's `p3startx`/`p4startx`, or, when the stage leaves them out, Ikemen GO's default: the start of the player before it, plus or minus `partnerspacing` (25), away from the other side (`src/stage.go:1348-1352`; stage0 gives -95 and 95) |
| `tmode1`, `tmode2` | the team mode of each side, `simul` or `tag`; all of `p3`, `p4`, `tmode1`, `tmode2` come together or not at all |

The trace holds four fighters per frame (`"p"` has four entries); a frame with another
number of fighters than the engine's is a divergence of field `p`. Tag loads
`LoadTagFighterProgram` for the four, as Ikemen GO loads `tag.zss` for every character.

Things a team recording needs, found while recording:

- A team match needs no button to start: with Kung Fu Man four times the fight starts at tick 208, as in a one-on-one
  match (recorded for 1500 frames, not kept). What holds the round is the dialogue that Kung Fu Man ZSS, on side 1, first
  or second member, starts with a Kung Fu Man in front (`kfm.zss`, state 191): a cancel button ends it (the `z` of P1 at
  frame 100 of `kfm_zss-tag`, whose fight starts at tick 211), and without one it plays until tick 1030
  (`kfm-tag-dialogue`). As a member of side 2 it starts none.
- A Tag switch is the button `w` (`TagShiftFwd`, `common.cmd:23`) of a leader with control;
  Ikemen GO's replay carries it as input bit 4096 (`IB_W`, `input.go:373`). It needs no
  other Tag setting of Ikemen GO's quick versus.
- The engine run has no camera: the screen edges are fixed at 145 either side of the centre
  (`teamScreenEdge`), the value of stage0 at camera 0. Tag's leaving and entering states read
  them, and `posSet` is relative to the camera (`bytecode.go:6377`), which the engine does not
  model: with the camera of the recording fed to the engine, the states, controls and leaders
  of the Tag match agree on every tick, and the positions of the fighters waiting outside
  and of the ones leaving and entering differ by the camera's offset (backlog item 094).

### Turns

`"tmode1": "turns"`: `p1` and `p3` (`p2` and `p4`) fight one after the other, from the same place, the second reading
the keys of the first. The real program loads the next member between two rounds and synchronizes its replay again
(`ReplayFile.Synchronize`, `netplay.go:1102-1160`): it looks for the next sync chunk, which the line `sync` of the script writes,
takes the match's seed from it, and counts `gameTime` from 1 again. The frames before the line that the round did not use
are skipped, so a part only has to be long enough. `drill-turns` is the example. A drawn round that takes nobody away has no `sync` line after it (`drill-turns-draws`).

## Comparing

`go test ./differential` compares every match folder. A frame is identical
when the round state and every field of both fighters are equal (floats within
0.001, Ikemen GO stores float32). Two figures come out, and the report line
shows both:

- `identicalFrames`: frames identical before the first divergence (the
  headline, roadmap decision `042`);
- `matchingFrames`: frames identical over the whole match, in any position, so
  that a new divergence after the first one is caught too.

`TestDifferential_RecordedMatches` fails when either figure differs from
`baseline.json`, a rise as well as a fall: the baseline moves with the change
that moves it. Update it with

```
go run ./cmd/ikemen-trace compare -update-baseline testdata/differential/<match>
```

which refuses a match that is not identical unless `-allow-gap` is given. Without
`-update-baseline` the command only prints the report lines.

## The round runner

The engine side starts and drives the round with `engine.RoundRunner`
(`roundrunner.go`), which owns the sequence a match follows: state 5900 without
control, the round clock, inputs held while it waits (`InputWait`), the
decision taken again until `over.hittime`, `StartFight`, `EnterPoses`, the end of the round. The
game keeps its camera and slow motion around it (a Training round is this runner's too, with the rules of `training.zss`). `engine.DefaultComboWindow`
is the combo window both use. `differential.RunEngine` is the runner plus the
conversion to Ikemen GO's conventions.

## Conventions and limits

- Tick `k` of the engine is compared with Ikemen GO's `gameTime` `k` and reads script frame `k-1`, until a KO:
  a replay gives one script frame to each frame of Ikemen GO's loop (`ReplayFile.Update`,
  `netplay.go:1257-1280`), and the KO slow motion takes several frames to a tick, of which the tick reads the first. The
  slow motion uses up 86 script frames more than it has ticks: a script with a KO is that much longer than
  its trace.
- The match's end: the real program plays one more tick after the round is over (`runNextRound`,
  `system.go:4500-4504`), and so does the run here.
- Ikemen GO's conventions are kept in the trace: `y` is negative above the
  ground, `vx` is relative to the facing. `x` is the stage position (the module
  adds the camera position back to `posX`).
- One-on-one: the run has the camera of Ikemen GO's stage0 (`differential/camera.go`: x only, no zoom,
  no height), which gives the fighters the screen edges the game gives them; team matches use fixed
  edges at 145 either side (see Team matches and item 094). The edges the engine clamps with are the
  ones the camera had at the end of the tick before; Ikemen GO moves its camera after the fighters
  have moved and clamps with the new one (`system.go:2958-2972`), so a fighter pressed against an
  edge while the camera moves can differ by under one unit (decision 046).
- The character dialogue, backlog item 097: kfm_zss's `dialogue` controller holds the round
  call, which the engine does not model, so the kfm_zss mirror, kfm-simul and kfm_zss-tag stay
  at 207 identical frames. Holding the round call 175 ticks longer, the kfm_zss mirror is
  identical on all its 1015 frames.
- The camera, backlog item 094: the engine has none, so a team match's positions of the fighters
  waiting outside, entering and leaving in Tag differ from Ikemen GO's by the camera's offset.
- Not compared: what Ikemen GO does not let be read (see What a trace holds).

## Round flow order

`RoundRunner.Step` and `TeamRunner.Step` step the round clock before the
fighters, as Ikemen GO does (`stepRoundState`, `system.go:2862`, before
`charUpdate`, `system.go:2935`): a fighter reads the RoundState of its own tick
(kfm's intro 191 stops restarting its animation at tick 30), and the clock reads
the flags the fighters asserted the tick before (`intro`, `roundnotover`). The
clock holds the intro at ctrl.time for `callfight.time` ticks while the round
call plays (`FightScreenRound.act`, `fightscreen.go:3563-3640`): the kfm mirror
starts its fight at tick 208. The trace's animation element is Ikemen GO's Lua
`animElemNo(0)`, which is the trigger `AnimElemNo(-1)` (`script.go:8059-8060`):
the element of the tick before, so the first tick of an element reads the
element before it and the first tick of the loop reads the last one
(`anim.go:636-651`); `dumpedAnimElem` reads exactly that. Known gap: the kfm_zss mirror's fight starts
at tick 383 in the trace, held by kfm_zss's `dialogue` controller
(`kfm.zss:175-190`, `motif.di.active`, `fightscreen.go:3625`), which the engine
does not model.

## A recording with projectiles is one of several (item 117, round 20)

Ikemen GO moves a projectile's animation on in `Projectile.cueDraw` (`char.go:3273-3275`), which `System.cueDraw` does not call for a frame it skips (`system.go:2821-2825`), and it skips frames when the machine is late (`await`, `system.go:949-958`). So on a loaded machine a projectile's animation, and the boxes its hits read, run late by the frames skipped: the same match, same seed and same keys, hits on another tick.

Seen on two pairs: the recording, and two or three more runs of the same program, each hit on a tick of their own. With the skip taken out of the program (`s.frameSkip = false` in `await`) both matches are the engine's, frame for frame. The engine moves every projectile's animation on at each tick, which is what a machine that keeps up does.

The recorder no longer does this (see No frame skipped); recordings made before it may.

Before looking for the cause of a difference that starts at a projectile's hit: record the match again, or compare the tick the projectile's animation changed element.

## Matches with fighters of another localcoord (item 116)

`kfm640-mirror`, `kfm640-throws-kfm` and `kfm-throws-kfm640` play `chars/kfm640` (Kung Fu Man with every
length doubled and `localcoord = 640,480`, made by `chars/kfm640/double.py`) against
`chars/kfm`: the kfm mirror's script (1015 frames, identical), and a throw each way (880 frames,
identical: the difference at tick 312, x 143 against 145.8, was the thrown fighter moving by its
velocity of 2.8 while bound, which Ikemen GO does not do; the one at tick 364 was a screen edge, which
the run now has through the stage0 camera. Neither was a localcoord difference).

## The Target* controllers (item 117, round 19)

`kfm-targets` plays `chars/kfm/kfm-targets.def`: Kung Fu Man with five grabs of our own (`kfm-targets.cns`
says what each one shows), one after the other against `kfm`. Each Target* controller is followed, in the
same tick, by a controller of the fighter that reads what it did, so an effect applied late moves the
fighter elsewhere. The grabbed fighter acts after its binder in the first grab and before it in the second
(`runfirst`); in the others it hits the binder that holds it. The recording settled one thing the source read
alone had wrong: the flag of a hit taken (`CSF_gethit`) is gone when the fighter next acts out of a hit pause
(`c.specialFlag = 0`, char.go:12350), not only at the next hit detection (14966).

## A real character of the corpus (item 116, round 6)

A match of `Street Fighter/Sagat (CVS2)` (`size.xscale 0.8333`, a helper throwing a Projectile each tick)
against `kfm` (`testdata/collection/sagat-cvs2-vs-kfm`) was at first identical over its
first 631 frames; what it corrected, and the divergence left at tick 632, are in decision 046. A script
for a character whose intro is long must stay idle until its fight begins: Ikemen GO skips the intros on
a button press (`system.go:2753-2790`, not verified by a run), which the engine does not model.
