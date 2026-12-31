---
date: 2026-12-31
status: accepted
---
# What keeps being corrected in the engine has two causes
**Context:** Hot spot: tick.go. Hot spot: helper.go. Hot spot: target.go. Hot spot: pause.go. Hot spot: hits.go. Hot spot: evaluator/context.go. Hot spot: evaluator/opponent.go. Hot spot: evaluator/team.go. Hot spot: statemachine/statemachine.go. Hot spot: samematch/hash.go. In 90 days `tick.go` received 160 commits prefixed `fix`, `evaluator/context.go` 53, `helper.go` 48, `evaluator/opponent.go` 39.
**Decision:** Two causes are treated before any new feature: each fighter reads copies of the others, which some place must refresh at the right moment (backlog item 144); the order of the steps of a tick is spread in functions of several hundred lines (item 145).
**Reason:** Their subjects tell of a value read too early, too late or lost in a copy, or of a step out of its place. The rest are rules of Ikemen GO v1.0.0 that no match had shown yet: those will go on being found, and are not a defect of form. The share of each was not counted.
**Rejected alternatives:** Correcting one by one: every new field and every new moment adds a place to keep in step.
