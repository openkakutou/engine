---
status: todo
depends_on: []
---
# A VarSet with both `value` and `var(n)` sets nothing

## Description
With `value = 5` and `var(1) = 3` in the same controller Ikemen GO sets nothing; the engine sets `var(1)` (seen while moving these controllers to the parameter table, decision 043). `RootVarSet` and `RootVarAdd` have no handler either. How often real characters do it is not counted.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Both follow Ikemen GO, checked by running it
