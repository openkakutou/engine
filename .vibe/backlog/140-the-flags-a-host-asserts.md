---
status: todo
depends_on: []
---
# The flags a host asserts for everyone, in place of `NoKO`

## Description
`TickConfig.NoKO` reads as a neutral setting, but what it does is the training mode's: `trainingFlags` (`roundflow.go`) lists the flags of Ikemen GO's `data/training.zss:41-46` (GlobalNoKO, NoKOFall, NoKOVelocity). A mode that wants another set needs a change of the engine, which `CLAUDE.md` forbids (no mode in the engine).

`TickConfig` takes the flags the host asserts for everyone at each tick instead; `game` gives those three for a mode with `rules.training`. It is the only case found on 2026-12-29 in a search of the names of the modes in the engine's code, tests left out.

## Acceptance Criteria
- [ ] No flag of a mode is named in the engine outside its tests
- [ ] `NoKO` and `trainingFlags` are gone, the training mode of the game plays as before
