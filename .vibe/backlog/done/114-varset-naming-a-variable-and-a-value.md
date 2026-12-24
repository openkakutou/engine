---
status: done
depends_on: []
---
# A VarSet with both `value` and `var(n)` sets nothing

## Description
With `value = 5` and `var(1) = 3` in the same controller Ikemen GO sets nothing; the engine sets `var(1)` (seen while moving these controllers to the parameter table, decision 043). `RootVarSet` and `RootVarAdd` have no handler either. How often real characters do it is not counted.

Result (round 12, run in the real program, `value = 5` with `var(26) = 3`): nothing is set in var(26), and var(0) is set to 0. Ikemen GO reads the `value` without a `v`, `fv`, `sysv` or `sysfv` as a value with no variable number (`varSetOlderSub`, compiler_functions.go:2671-2739), makes the controller with no index and no value, and `cnsVarSet(0, none, ...)` sets var(0) to 0 (adds 0 for VarAdd). `var(27) = 7` alone and `value = 9, v = 28` alone set theirs. The engine now does the same, and a `value` with no variable at all (Hulk's `value = var(31) = 0`) does too, where it did nothing. `RootVarSet` and `RootVarAdd` are handlers: a player writes its own variable, a helper's write goes to the player at the end of its turn.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Both follow Ikemen GO, checked by running it (RootVarSet and RootVarAdd by the source only: the player-side write is unit tested, a helper's is not)
