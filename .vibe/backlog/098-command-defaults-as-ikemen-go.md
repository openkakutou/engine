---
status: todo
depends_on: []
---
# Command defaults as Ikemen GO

## Description
A `.cmd` file without a `[Defaults]` section, or without its `command.time` / `command.buffer.time` keys, leaves those values at 0 in `character/cmd` ("zero means not set"). The command matcher then uses a recognition window of 0 or 1 tick, so a multi-step command in such a file can hardly complete. Ikemen GO starts every command list from `DefaultTime` 15, `DefaultBufferTime` 1, `DefaultAutoGreater` true and a step time equal to the time (`src/input.go:2726-2737` @ 54d4148a).

The corpus test of item 025 skips 5039 real commands with no recognition window for this reason.

## Acceptance Criteria
- [x] A command whose file sets no time uses 15 ticks, and no buffer time uses 1 tick, as Ikemen GO does (cited)
- [x] A real character whose `.cmd` has no `[Defaults]` section performs a multi-step special move in an end-to-end test
- [x] The corpus test of item 025 no longer skips commands for a missing recognition window

## Notes
Found while doing item 025 (2026-12-10). The `autogreater` and `steptime` keys are not read by `character/cmd` either; item 025 assumes Ikemen GO's defaults for them.
- A recognized command stays active for buffer time + 1 ticks (`tick-p.matchedTick <= bufferWindow`, `input/matcher.go`), where Ikemen GO keeps it for buffer time ticks (`curbuftime`, `src/input.go:2557, 2707`); found by the review of item 025, older than that item. Settle it with the buffer-time default.

## Round 11 findings
At v2.102.1 the matcher already took 15 and 1 (`defaultCommandTime`, `max(bufferWindow, 1)`, input/matcher.go); what was missing was the proof. The collection: 523 `.cmd` files, 228 without `[Defaults]` and none with `steptime` or `autogreater` (so character/cmd not carrying them costs nothing today). `TestE2E_ACommandWithNoTimeAtAllStillDoublesTap` plays Kung Fu Man's double tap with the file's defaults and the command's time removed; the corpus test now reads the default for 4870 commands it skipped (169 are a written `time = 0`, a window of 0).
