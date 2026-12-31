---
status: todo
depends_on: [147]
---
# tick.go cut into the steps of a tick

## Description
`tick.go` has 4,998 lines, and `tickSlots` 452: commands, turns, explods, collisions, camera and clocks follow each other in one function, and each rule added since joined them. After items 146 and 147, which remove a part of it, it is cut by step, one file each, in the order v1.0.0 runs them:

1. what the tick starts from; 2. the commands; 3. what everyone does before anyone acts; 4. the turns; 5. what follows the turns (explods, texts, camera, push); 6. the hits; 7. the end of the tick (binds, animations, pauses, clock).

Code is moved, not changed: a behaviour to correct gets its own commit.

## Acceptance Criteria
- [ ] `tickSlots` reads as the list of the steps, and no function of the package is longer than about 100 lines without its reason written
- [ ] No match changes, reference or recorded
