---
status: todo
depends_on: []
---
# MapSet Map-Name Assignment Form

## Description
Ikemen GO's MapSet and MapAdd also accept `map(name) = expr` (compiler_functions.go:4785-4806, commit 54d4148a). The engine reads only the `map = name` / `value = expr` form (`applyMapSet`, statemachine.go:368-380) and fails the controller on the other one ("needs a map name"). The parameter audit (`UnknownTriggers`) now inspects the expression of a `map(...)` key, but nothing reports that the engine cannot run that form.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, validated against the real files.

## Acceptance Criteria
- [ ] MapSet and MapAdd run the `map(name) = expr` form as Ikemen GO, `.cns` and `.zss`
- [ ] An end-to-end scenario through Tick covers it

## Notes
Found by the review of item 035 (2026-11-30).
