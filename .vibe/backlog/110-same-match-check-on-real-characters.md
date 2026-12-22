---
status: todo
depends_on: []
---
# A check that real matches stay the same, tick for tick

## Description
Items 108 and 109 were proven by a digest of the whole match state after every tick, over 15 real characters and 8800 ticks. It only exists in a temporary folder of the machine. The four recorded matches of testdata/differential only cover Kung Fu Man. Every refactor of roadmap decision 053 needs it.
The state of the other fighters is also copied by hand into `evaluator.Opponent`: a field forgotten there reads as 0 without any error (item 109).

## Acceptance Criteria
- [ ] The digest is a test of the repo, over real characters, skipped with a message when they are not on the machine; a changed match names the character and the first tick
- [ ] Updating its reference values is a separate, explicit command
- [ ] A test fails when a field of `evaluator.Opponent` is not written by `snapshotOf` or not read by `fillContext`
