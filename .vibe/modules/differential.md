# Module: differential

**Role:** Frame-by-frame comparison of the engine with Ikemen GO (backlog item 036, `.vibe/decisions/036`). It covers two things:
- **Replaying a match:** a recorded match is replayed through the engine (`RunEngine`, over `engine.RoundRunner`) and compared with an Ikemen GO trace (`Compare`).
- **Reporting the result:** the comparison gives the frames identical before the first divergence (`IdenticalFrames`), the frames identical anywhere (`MatchingFrames`), and that first divergence. `CheckBaseline` fails when either figure differs from the match's `baseline.json`.

**Files:** `differential/script.go`, `replay.go`, `trace.go`, `compare.go`, `match.go`, `run.go`, `setup.go`, `team_run.go`, `collection.go`, `store.go`, `length.go`, `random_match.go`, `detail.go`, `silence.go`, `moves.go`, `match_coverage.go`, `clone.go`, `rehearsal.go`, `build.go`; `differential/record/` (Ikemen GO Lua dump module, Dockerfile, `nodraw.c`, `record.sh`); `cmd/ikemen-trace/main.go` (`replay`, `extract`, `setup`, `compare [-update-baseline] [-allow-gap]`) and `store.go` (`check`, `new`, `install`, `checksums`) and `moves.go` (`coverage`, `build`).

**Exports:**
- `ParseScript` reads input scripts: `<frames> <p1> <p2>`, with absolute directions and buttons.
- `EncodeReplay` writes Ikemen GO's `.replay` format.
- `Frame`, `Fighter`, `ParseStdout`, `WriteTrace` and `ReadTrace` handle the traces: `IKEMEN_DUMP:` lines, stored as JSON Lines.
- `Compare` returns a `Result` and its `Divergence`.
- `Match`, `Timings`, `LoadMatch`, `Baseline`, `ReadBaseline`, `WriteBaseline`, `CheckBaseline` and `CompareMatch` work on a match folder.
- `RunEngine` replays a match through the engine; a team match (`match.json` with `p3`/`p4` and `tmode1`/`tmode2`, four-player script lines) goes through `engine.TeamRunner` (`runTeamEngine`), loading Tag fighters with `LoadTagFighterProgram`.
- `Setup` and `CheckSetup` check a match folder against the Ikemen GO files: the stage `.def` bounds and start positions, and the `fight.def` `[Round]` timings.

- `CheckStore` plays the matches of a store and gives a `Report`: each `Checked` match with its `Outcome`; `CollectionDir`, `InstallContent` and `WriteChecksums` deal with the player's collection; `RandomMatch.Write` makes a match folder.
- `Detail` (in a `Frame`) is what else a trace holds: helpers, projectiles, explods, sounds; nil in the traces recorded before.
- `MeasureCoverage` gives a `Coverage`: the attacks of each character (`Moves`, who enters each: `Access`) and the situations the traces show. `Coverage.Added` is what one match adds.
- `BuildMatches` makes matches that show a character's moves: it tries its commands on copies of a match in progress (`duel.copyOf`), keeps what enters an attack or touches in a new way, and writes the scripts (`.vibe/decisions/070`).

**Data:** `testdata/nightly-4aa65050/<match>/` holds the seven matches of the five rules the engine corrects (`docs/departures.md`): recorded on that nightly, not on v1.0.0, as `match.json` (`recordedOn`) and the name of the trace say. `testdata/collection/<match>/` holds 264 matches of real characters, which are not in the repository (decision 066): the same files, the trace compressed, and `content.sha256`. `testdata/differential/<match>/` holds `match.json`, `inputs.txt`, `ikemen.jsonl`, `ikemen.commit` (the release v1.0.0: its commit and the zip SHA-256) and `baseline.json`. `testdata/differential/fixtures/` holds a real Ikemen GO stdout.

**Depends on:** `modules/root.md` (`LoadFighterProgram`, `RoundRunner`, `DefaultComboWindow`), `modules/round.md`, `modules/match.md`, `modules/evaluator.md` (the anim element and the contact triggers are read as the state machine reads them), `modules/input.md`.
