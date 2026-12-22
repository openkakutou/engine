---
status: done
depends_on: []
---
# Hundreds of state changes in one tick are too slow

## Description
Felicia (`Darkstalkers/Felicia` of the `ikemen-quick-versus` collection) runs a helper whose state 66666 (Helper.st:5926) changes to itself over and over within one tick, to search for player ids. A tick of her match takes about 90 ms (measured on 2026-12-22 on a desktop, 415 ticks in 40 s), where 60 frames per second leave 16.6 ms: she cannot be played. It was so in v2.85.2 too. The profile puts 53 % of the time in `stateRuns.followChanges` (tick.go) and about 21 % in the garbage collector.
Ikemen GO allows up to 2500 changes in one tick as well (src/char.go:6803, 6986, `MaxLoop` @ 54d4148a); how fast it runs her is not measured.

## Acceptance Criteria
- [x] A tick of Felicia's match against Kung Fu Man stays under 16 ms on the same machine, with a benchmark
- [x] The match is the same tick for tick, before and after

## Result
The diagnosis above was wrong: state 66666 stops after 61 runs. State 60000 ran 2500 times in every tick because its projectile was never counted (item 109). With that fixed, a tick of her match takes 1.5 to 2.9 ms instead of 96 to 105 (measured on a shared machine). Running a state in place (decision 041) and reading another fighter without building a full copy were kept: Hiryu, Athena and Rock Lee take 15 to 40 % less time a tick. Over 15 real characters and 8800 ticks, only Felicia's match changes.
