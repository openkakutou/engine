---
status: done
depends_on: [028]
---
# True semantics for .cmd modifier prefixes (~, $, /, >)

## Description
Decision 006 deliberately recognised the command-string modifiers without implementing them. Real characters rely on release detection (~), 4-way direction ($), hold (/) and strict timing (>). Implement their semantics and find real .cmd files where the simplification gives a wrong match or non-match.

## Acceptance Criteria
- [x] ~ release, / hold, $ direction guarantee and > strict one-tick timing each have distinct tested behaviour
- [x] A corpus test over real .cmd files lists commands whose match result changes versus the old simplification
- [x] Decision 006 is superseded by a new decision recording the final semantics

## Notes
Combat-completeness milestone, step order in roadmap decision `036`.

## Progress
- 2026-11-21 (v2.75.0): "$" done as Ikemen GO (input.go:901-960): a step's directions held whatever else is, so `/$F` holds on UF and DF. Left: "~" release detection and ">" strict timing.
- 2026-12-10: "~" release with charge time, ">" strict steps and auto-greater done as Ikemen GO (decision 038, supersedes 006), with the corpus test `input/corpus_test.go` and an e2e charge scenario. Open: character/cmd carries no autogreater/steptime, and a file without [Defaults] has time 0 (Ikemen GO: 15).

## Done
2026-12-10: "~" release with charge time and ">" strict steps match as Ikemen GO (input.go), with auto-greater repeats and independent completed steps; decision 038 supersedes 006; corpus regression guard and change report; end-to-end charge move through Tick. Command defaults (time 15, buffer time) are item 098.
