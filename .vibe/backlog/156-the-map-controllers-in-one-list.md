---
status: in_progress
---
# The Controllers That Write a Map, in One List

## Description
The controllers that write a map are listed by hand in several places (`statemachine/inspect.go`, `statemachine/maps.go`): one added to a list and forgotten in the other is not refused by anything.

## Acceptance Criteria
- [ ] One list says which controllers write a map, and everything that asks reads it
- [ ] No match changes

## Notes
Found by the review of item 146. `evaluator.Context` has about 190 fields: gathering them by subject is worth a study of its own, after item 112.
