---
status: done
depends_on: [147]
---
# tick.go cut into the steps of a tick

## Description
`tick.go` has 4,998 lines, and `tickSlots` 452: commands, turns, explods, collisions, camera and clocks follow each other in one function, and each rule added since joined them. After items 146 and 147, which remove a part of it, it is cut by step, one file each, in the order v1.0.0 runs them:

1. what the tick starts from; 2. the commands; 3. what everyone does before anyone acts; 4. the turns; 5. what follows the turns (explods, texts, camera, push); 6. the hits; 7. the end of the tick (binds, animations, pauses, clock).

Code is moved, not changed: a behaviour to correct gets its own commit.

## Acceptance Criteria
- [x] `tickSlots` reads as the list of the steps, and no function of the package is longer than about 100 lines without its reason written
- [x] No match changes, reference or recorded

## Notes
What the review of item 146 found, there before it:

- `tickSlots` holds every phase of a tick (about 430 lines), `applyHitReaction` is about 290 lines, and `tickFighter` mixes what readies the `Context` with the turn itself.
- `FighterRuntime` gathers unrelated concerns, and `evaluator.Context` has about 190 fields.
- The controllers that write a map are listed by hand in several places (`statemachine/inspect.go`, `statemachine/maps.go`): one list would do.

Done on 2026-12-31 (decisions 083 and 084): `tick.go` went from 4,806 lines to 428, `tickSlots` is the list of the seven steps, and no function of the root package is longer than 92 lines. The 628 fights and every recorded match are the same; a tick allocates what it did, through the runners too (`runner_alloc_test.go`). Left: the long functions of the other packages (item 155), the many concerns of `FighterRuntime` (item 112), the size of `evaluator.Context` and the maps listed by hand (item 156).
