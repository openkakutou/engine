---
status: todo
depends_on: [146]
---
# What a fighter does to another is done at once

## Description
In Ikemen GO v1.0.0 a controller that acts on another character changes it where it stands. Here it waits for the end of the turn (decision 075), or a target is lent then given back (`lentTarget`). Once the fighters are read directly (item 146, which also writes variables and projectiles at once), `lentTarget`, `AssertOps` and `RedirectedOps` go, and decision 075 is replaced. It is the step of the cleanup that may change a match.

## Acceptance Criteria
- [ ] A trigger read later in the same turn sees what the controller changed on the other fighter, checked against a recording of v1.0.0
- [ ] Every match that changes is proven closer to v1.0.0; the 628 fights of the collection run once with no new error
- [ ] `lentTarget`, `AssertOps` and `RedirectedOps` no longer exist
