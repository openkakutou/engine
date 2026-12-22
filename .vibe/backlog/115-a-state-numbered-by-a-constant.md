---
status: todo
depends_on: []
---
# A state numbered by a constant of the character

## Description
`[Statedef const(name)]` gives the state the number of a constant of the character's `[Constants]` section; Ikemen GO refuses the character when the constant is missing or not an integer (compiler.go:7759-7792 @ 54d4148a). `character` v0.33.0 gives the name (`StateDef.ConstantName()`) with a `Number` of 0, so the engine must resolve it before it fills its state table: otherwise the state takes the place of state 0. `[Statedef +1]` is Ikemen GO's state -10, to check too. No file of the collection writes `const` or `+` there (grep, 2026-12-22).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Such a state has the constant's number; a missing or non-integer constant refuses the character with Ikemen GO's message, run in the real program
- [ ] What state -10 does in Ikemen GO is known and done, or recorded
