---
status: done
depends_on: []
---
# The flags of the match, as Ikemen GO holds them

## Description
Found by the review of game item 199 (2026-12-30), by reading v1.0.0; none was played in Ikemen GO yet. In v1.0.0 the global flags of `AssertSpecial` are one set of the match (`sys.specialFlag`), started over at every tick, in a pause too, but for NoKOSlow and TimerFreeze (system.go:2857-2864). The engine reads them from each fighter, and differs in three cases:

- `Intro`, `RoundNotSkip` and `RoundNotOver` count while a pause holds the fighter that asserted them (`globalAsserted`, roundflow.go): a winner that asserts `RoundNotOver` and is held when the fade-out should start holds the clock, where v1.0.0 starts the fade.
- `enabled = 0` clears a global flag for the one who runs it only; v1.0.0 clears it for all (`unsetGSF`, bytecode.go:5053-5059).
- `redirectid` of `AssertSpecial` is not read; v1.0.0 gives the flag to the character it names (bytecode.go:5036-5051). Two uses in the collection `ikemen-quick-versus` (counted by the review).

## Acceptance Criteria
- [x] Each case plays as in v1.0.0, seen in a recording, with a test
- [x] `GlobalAsserted` has a test for a helper a pause holds and for a helper that ends in the tick
- [x] The 628 matches run with no new error, and each reference match that changes has its cause

## Result (2026-12-30)
The match `drill-asserts` shows the three cases, recorded on v1.0.0 and identical on its 2009 ticks. A fourth was found on the way: `flag4` to `flag8` were not read. `IsAsserted` is still a trigger the engine does not know (`evaluator/ikemen_triggers.go`).

Left out: `noscore` or `noredlifedamage` given to another counts for the points and the red life it is given from the next tick only, when its turn is still to come (`giveFlag`, assertops.go). No use of it was looked for in the collection.
