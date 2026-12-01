# Differential conformance against Ikemen GO

Backlog item 036, decisions `036` (traces) and roadmap `038` (Ikemen GO is the
reference). The engine and an Ikemen GO nightly play the same scripted match;
the `differential` package compares their state frame by frame and reports
the first frame where they differ.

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

## A match folder

`testdata/differential/<name>/`:

| file | content |
|---|---|
| `match.json` | both characters (`.def` paths under `testdata/reference`), `stage` (the stage `.def` as Ikemen GO names it, passed to `-s`), `seed`, start x of each fighter, `leftbound`/`rightbound`, round `timings` (`startWaitTime`, `ctrlTime`, ...; 0 is Ikemen GO's default) |
| `inputs.txt` | the input script: one line per run, `<frames> <p1> <p2>`; a player is `-` or letters, directions `U D L R` (screen directions, not facing-relative) and buttons `a b c x y z s`; `#` starts a comment |
| `ikemen.jsonl` | the recorded Ikemen GO trace, one JSON frame per line; as long as the script |
| `ikemen.commit` | provenance, two lines: `commit <sha>` of the nightly and `zip-sha256 <sha>` of the zip used |
| `baseline.json` | `{"identicalFrames": N, "matchingFrames": M}`: the two figures the engine must keep |

Every match folder must hold all of these: a folder without trace or baseline
fails the tests.

Both players are scripted, there is no CPU, and the seed is fixed. The first
210 frames of a script are the intro (the fight starts at tick 208).

## Recording a trace

Needs `gh` (logged in), Docker, Go, `unzip` and `sha256sum`. From the repo root:

```
differential/record/record.sh -w /tmp/ikemen-work testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
go run ./cmd/ikemen-trace compare -update-baseline testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
```

`record.sh` reads the nightly's commit, downloads it and checks its SHA-256
against `SHA256SUMS.txt`, installs `differential/record/okdiff.lua` as an
Ikemen GO module, and copies both `common1.cns` and `common1.cns.zss` from
`testdata/reference` over the build's, so the trace runs the common states the
engine loads. It runs `ikemen-trace setup -match <dir> -ikemen <unpacked Ikemen GO>`, which
loads `match.json` (the one parser of the format) and fails, naming the key,
both values and the file, unless the stage named in `match.json` has the same
`leftbound`, `rightbound`, `p1startx` and `p2startx` (`[PlayerInfo]`) and
`data/fight.def` has the same `[Round]` timings (`start.waittime`, `ctrl.time`,
`over.waittime`, `over.wintime`, `over.time`); a key the file leaves out is
Ikemen GO's default, and a 0 in `match.json` is that default too. On success it
prints `p1=`, `p2=` and `stage=` lines, which the script runs Ikemen GO with.
It then writes the `.replay`
file (`ikemen-trace replay`, which prints the frame count), runs Ikemen GO
under Xvfb with software OpenGL, and extracts the `IKEMEN_DUMP:` lines it
prints (`-debugdump`) into `ikemen.jsonl`, failing unless there is one per
script frame. The module's keys are the JSON names of `differential.Frame` and
`differential.Fighter` (a test checks it). Commit `ikemen.jsonl`,
`ikemen.commit` and `baseline.json`.

## Comparing

`go test ./differential` compares every match folder. A frame is identical
when the round state and every field of both fighters are equal (floats within
0.001, Ikemen GO stores float32). Two figures come out, and the report line
shows both:

- `identicalFrames`: frames identical before the first divergence (the
  headline, decision 042);
- `matchingFrames`: frames identical over the whole match, in any position, so
  that a new divergence after the first one is caught too.

`TestDifferential_RecordedMatches` fails when either figure differs from
`baseline.json`, a rise as well as a fall: the baseline moves with the change
that moves it. Update it with

```
go run ./cmd/ikemen-trace compare -update-baseline testdata/differential/<match>
```

which refuses to lower a figure unless `-allow-lower` is given. Without
`-update-baseline` the command only prints the report lines.

## The round runner

The engine side starts and drives the round with `engine.RoundRunner`
(`roundrunner.go`), which owns the sequence a match follows: state 5900 without
control, the round clock, inputs held while it waits (`InputWait`), the first
decided result latched, `StartFight`, `EnterPoses`, the end of the round. The
game keeps its camera, training and slow motion around it. `engine.DefaultComboWindow`
is the combo window both use. `differential.RunEngine` is the runner plus the
conversion to Ikemen GO's conventions.

## Conventions and limits

- Tick `k` of the engine reads script line frame `k-1` and is compared with
  Ikemen GO's `gameTime` `k` (it reads replay frame `i` for `gameTime` `i+1`).
- Ikemen GO's conventions are kept in the trace: `y` is negative above the
  ground, `vx` is relative to the facing. `x` is the stage position (the module
  adds the camera position back to `posX`).
- The screen edges are not modelled: the stage bounds stand in for them.
- Not compared yet: anything else than the fields of `differential.Fighter`
  (helpers, projectiles, explods, sounds).
