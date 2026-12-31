---
status: done
depends_on: [146]
---
# What a fighter does to another is done at once

## Description
In Ikemen GO v1.0.0 a controller that acts on another character changes it where it stands. Here it waits for the end of the turn (decision 075), or a target is lent then given back (`lentTarget`). Once the fighters are read directly (item 146, which also writes variables and projectiles at once), `lentTarget`, `AssertOps` and `RedirectedOps` go, and decision 075 is replaced. It is the step of the cleanup that may change a match.

## Acceptance Criteria
- [x] A trigger read later in the same turn sees what the controller changed on the other fighter, checked against a recording of v1.0.0
- [x] Every match that changes is proven closer to v1.0.0; the 628 fights of the collection run once with no new error
- [x] `lentTarget`, `AssertOps` and `RedirectedOps` no longer exist

## Notes
Studied on 2026-12-31 against v1.0.0's source; the values marked "today" were measured on engine v2.142.0, those of v1.0.0 are to be recorded.

| In one turn | v1.0.0 | today |
|---|---|---|
| a helper's `TargetAdd` with `redirectid` the root, then `root, NumTarget` | 1 | 0 |
| `LifeAdd` on the enemy, then `enemynear, Life` | changed | unchanged |
| `TargetState` for the root, then `enemynear, StateNo` | new | old |
| `noscore` on the enemy, then `ScoreAdd` 7 for it | +0 | +7 |
| `TargetAdd` then `TargetBind`: the enemy is placed | that tick | the next |
| `TargetAdd` then `TargetLifeAdd`, `target, Life` | changed | unchanged |
| `LifeAdd` for a helper made in the turn, its `Life` | changed | unchanged |
| `TargetDrop` with `redirectid` and `keepone`: the draw it makes | in the match's sequence | not in it |
| `TargetLifeAdd` with `index = 0`, the first target destroyed earlier in the tick | the enemy is hit | missed |

A helper whose states are `.zss` runs on a copy of its `Context`: what it reads or writes of itself through `root, helper` is lost.

Steps, each with the tests green:

1. The nine cases recorded on v1.0.0 in one match of the `game` repository (`probe-act`).
2. A `.zss` turn runs in place, and `ApplyController` without a copy. (done on 2026-12-31)
3. One function sets the life, which refuses in the time where no damage is taken. (done on 2026-12-31)
4. What a turn needs to act on others works for any fighter; the seed, the score and the flags of the match stay those of the one that runs. (done on 2026-12-31)
5. The targets are looked up at each controller, and the holder is noted at once: `lentTarget` and `AddedTargets` go. (done on 2026-12-31)
6. The function of a controller receives two fighters, the one that runs it and the one it acts on, as v1.0.0's `c` and `crun`; `redirectid` is resolved in one place. The 18 types that wait today move first: `RedirectedOps` and the values written back as text go. The others move in item 148, the compiler telling when none is left. (done on 2026-12-31)
7. `AssertSpecial` acts at once: `AssertOps` goes. (done on 2026-12-31)
8. The combo of a `HitAdd` and the power a helper adds are seen at once. (done on 2026-12-31)

What v1.0.0 delays too, and stays so: the entry of a state given to another, the placing of a bound target, the damage and power of a hit, the pauses, the KO, the removal of destroyed helpers.

Done on 2026-12-31 (decision 080). The fifteen cases of `probe-act` are the same as v1.0.0. The 628 fights are the same as before. The digests of 13 matches of `samematch` changed: a helper no longer holds a copy of its player's power; with that copy put back in a trial, the 13 are identical.
