---
status: in_progress
depends_on: [147]
---
# Every controller acts on the one its redirectid names

## Description
In Ikemen GO v1.0.0 nearly every controller takes a `redirectid` and then acts on the character it names (`getRedirectedChar`, bc.go:4858, called by some 110 controllers). Here only a few do (`redirectable` and `redirectableResolved`, `statemachine/redirected.go`, and the controllers that read it by themselves): `VarSet` and `VarAdd`, for instance, write nothing in the one named. Found on 2026-12-31 while the variables of others were made to be written at once (item 146); no recorded match showed it.

Once a controller acts on another fighter at once (item 147), running it on the one named should be one mechanism for all, not a list to keep.

## Acceptance Criteria
- [ ] A match of v1.0.0 recorded with `redirectid` on controllers of each family (variables, position and velocity, life and power, state, drawing, sound) is the same here, tick by tick
- [ ] An id that names nobody does nothing, as in v1.0.0
- [ ] No list of the controllers that take a `redirectid` has to be kept by hand, or a test fails when one is missing
