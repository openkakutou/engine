---
status: done
depends_on: []
---
# A state numbered by a constant of the character

## Description
`[Statedef const(name)]` gives the state the number of a constant of the character's `[Constants]` section; Ikemen GO refuses the character when the constant is missing or not an integer (compiler.go:7759-7792 @ 54d4148a). `character` v0.33.0 gives the name (`StateDef.ConstantName()`) with a `Number` of 0, so the engine must resolve it before it fills its state table: otherwise the state takes the place of state 0. `[Statedef +1]` is Ikemen GO's state -10, to check too. No file of the collection writes `const` or `+` there (grep, 2026-12-22).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Such a state has the constant's number; a missing or non-integer constant refuses the character with Ikemen GO's message ("StateDef constant not found: name", "StateDef constant is not an integer: name", compiler.go:7766-7772). From the source, not run in the real program: no character of the collection writes it
- [x] What state -10 does in Ikemen GO is known and done: `[Statedef +1]` is state -10, run after the current state's controllers with the minus phase -4, in a pause too, and a state change it makes runs the new state as well (char.go:12557-12571, 7030); the library gives the number and `tick.go` runs it (the "State +1" step)
