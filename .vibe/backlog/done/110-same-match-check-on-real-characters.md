---
status: done
depends_on: []
---
# A check that real matches stay the same, tick for tick

## Description
Items 108 and 109 were proven by a digest of the whole match state after every tick, over 15 real characters and 8800 ticks. It only exists in a temporary folder of the machine. The four recorded matches of testdata/differential only cover Kung Fu Man. Every refactor of roadmap decision 053 needs it.
The state of the other fighters is also copied by hand into `evaluator.Opponent`: a field forgotten there reads as 0 without any error (item 109).

## Acceptance Criteria
- [x] The digest is a test of the repo, over real characters, skipped with a message when they are not on the machine; a changed match names the character and the first tick
- [x] Updating its reference values is a separate, explicit command
- [x] A test fails when a field of `evaluator.Opponent` is not written by `snapshotOf` or not read by `fillContext`

## Result
`samematch/` and docs/samematch.md: 19 matches of 600 ticks, 15 of them with real characters, in about 40 s. Putting back the bug of item 109 fails on Felicia at tick 1, Ant Man at tick 526 and the Simul match. In CI only the four matches of the repo's own characters run.
