# Module: differential

**Role:** Frame-by-frame comparison of the engine with Ikemen GO (backlog item 036, `.vibe/decisions/036`). It covers two things:
- **Replaying a match:** a recorded match is replayed through the engine (`RunEngine`, over `engine.RoundRunner`) and compared with an Ikemen GO trace (`Compare`).
- **Reporting the result:** the comparison gives the frames identical before the first divergence (`IdenticalFrames`), the frames identical anywhere (`MatchingFrames`), and that first divergence. `CheckBaseline` fails when either figure differs from the match's `baseline.json`.

**Files:** `differential/script.go`, `replay.go`, `trace.go`, `compare.go`, `match.go`, `run.go`, `setup.go`, `team_run.go`, `collection.go`, `store.go`, `length.go`, `random_match.go`; `differential/record/` (Ikemen GO Lua dump module, Dockerfile, `nodraw.c`, `record.sh`); `cmd/ikemen-trace/main.go` (`replay`, `extract`, `setup`, `compare [-update-baseline] [-allow-gap]`) and `store.go` (`check`, `new`, `install`, `checksums`).

**Exports:**
- `ParseScript` reads input scripts: `<frames> <p1> <p2>`, with absolute directions and buttons.
- `EncodeReplay` writes Ikemen GO's `.replay` format.
- `Frame`, `Fighter`, `ParseStdout`, `WriteTrace` and `ReadTrace` handle the traces: `IKEMEN_DUMP:` lines, stored as JSON Lines.
- `Compare` returns a `Result` and its `Divergence`.
- `Match`, `Timings`, `LoadMatch`, `Baseline`, `ReadBaseline`, `WriteBaseline`, `CheckBaseline` and `CompareMatch` work on a match folder.
- `RunEngine` replays a match through the engine; a team match (`match.json` with `p3`/`p4` and `tmode1`/`tmode2`, four-player script lines) goes through `engine.TeamRunner` (`runTeamEngine`), loading Tag fighters with `LoadTagFighterProgram`.
- `Setup` and `CheckSetup` check a match folder against the Ikemen GO files: the stage `.def` bounds and start positions, and the `fight.def` `[Round]` timings.

- `CheckStore` plays the matches of a store and gives a `Report`: each `Checked` match with its `Outcome`; `CollectionDir`, `InstallContent` and `WriteChecksums` deal with the player's collection; `NewRandomMatch` makes a match folder.

**Data:** `testdata/collection/<match>/` holds 127 matches of real characters, which are not in the repository (decision 066): the same files, the trace compressed, and `content.sha256`. `testdata/differential/<match>/` holds `match.json`, `inputs.txt`, `ikemen.jsonl`, `ikemen.commit` (the release v1.0.0: its commit and the zip SHA-256) and `baseline.json`. `testdata/differential/fixtures/` holds a real Ikemen GO stdout.

**Depends on:** `modules/root.md` (`LoadFighterProgram`, `RoundRunner`, `DefaultComboWindow`), `modules/round.md`, `modules/match.md`, `modules/evaluator.md` (the anim element and the contact triggers are read as the state machine reads them), `modules/input.md`.
