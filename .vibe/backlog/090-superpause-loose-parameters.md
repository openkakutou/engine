---
status: todo
depends_on: []
---
# SuperPause Loose Parameters

## Description
Ikemen GO reads SuperPause's `movetime`, `pausebg` and `endcmdbuftime` with `paramValueLoose` (compiler_functions.go:3485-3495, compiler.go:6580-6619, Ikemen GO issue #4099): in a `.cns` file a value that does not parse is ignored with a warning and the default is kept, as MUGEN does. The engine reads them strictly and fails the controller (`statemachine/unevaluable_params_test.go`), and `statemachine.UnknownTriggers` reports them, so the conformance tool neutralizes a SuperPause that Ikemen GO runs.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, validated against the real files.

## Acceptance Criteria
- [ ] A `.cns` SuperPause with an unparsable or unknown-trigger `movetime`, `pausebg` or `endcmdbuftime` runs with that parameter's default, as Ikemen GO
- [ ] `UnknownTriggers` no longer reports those three parameters as making the controller unrunnable
- [ ] `.zss` behaviour checked against Ikemen GO (the loose read is `.cns` only per the issue)

## Notes
Found by the review of item 035 (2026-11-30).
