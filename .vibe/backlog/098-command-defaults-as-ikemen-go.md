---
status: todo
depends_on: []
---
# Command defaults as Ikemen GO

## Description
A `.cmd` file without a `[Defaults]` section, or without its `command.time` / `command.buffer.time` keys, leaves those values at 0 in `character/cmd` ("zero means not set"). The command matcher then uses a recognition window of 0 or 1 tick, so a multi-step command in such a file can hardly complete. Ikemen GO starts every command list from `DefaultTime` 15, `DefaultBufferTime` 1, `DefaultAutoGreater` true and a step time equal to the time (`src/input.go:2726-2737` @ 54d4148a).

The corpus test of item 025 skips 5039 real commands with no recognition window for this reason.

## Acceptance Criteria
- [ ] A command whose file sets no time uses 15 ticks, and no buffer time uses 1 tick, as Ikemen GO does (cited)
- [ ] A real character whose `.cmd` has no `[Defaults]` section performs a multi-step special move in an end-to-end test
- [ ] The corpus test of item 025 no longer skips commands for a missing recognition window

## Notes
Found while doing item 025 (2026-12-10). The `autogreater` and `steptime` keys are not read by `character/cmd` either; item 025 assumes Ikemen GO's defaults for them.
- A recognized command stays active for buffer time + 1 ticks (`tick-p.matchedTick <= bufferWindow`, `input/matcher.go`), where Ikemen GO keeps it for buffer time ticks (`curbuftime`, `src/input.go:2557, 2707`); found by the review of item 025, older than that item. Settle it with the buffer-time default.
