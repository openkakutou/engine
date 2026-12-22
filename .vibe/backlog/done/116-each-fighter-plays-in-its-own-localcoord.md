---
status: done
depends_on: []
---
# Each fighter plays in its own localcoord

## Description
A character's positions, speeds, boxes and offsets are written in its own localcoord, and Ikemen GO multiplies them by 320 divided by its width (`localscl`, about 350 uses in src/char.go @ 54d4148a) wherever two fighters, the stage or the camera meet. The engine takes every fighter for a 320-wide one. Ash XIII (854x480) therefore moves, hits and is hit in the wrong scale, on top of being drawn too large (game#142). 19 of the collection's 490 characters are concerned (listed in character#106).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Two fighters of different localcoords meet as in Ikemen GO: distances, pushing, hits, guard distance, throws and binds, the edges of the screen and stage, helpers, projectiles, explods, custom states of the other fighter
- [x] The triggers and controllers that convert do it as Ikemen GO does (`const240p` and the like, `screenpos`, `p2dist`, `gamewidth`...)
- [x] A recorded match of a 854-wide character against Kung Fu Man is identical to the real program's, or its first difference is explained
- [x] Every match between 320-wide fighters is unchanged

## Result
Decisions 045 (the spaces and where they meet) and 046 (what random inputs and a real character showed). Ash XIII against Kung Fu Man is identical to the real program over the 1015 frames of the recorded script, and a 640-wide Kung Fu Man plays the normal one's match. The last criterion does not hold as written: matches of 320-wide fighters changed, on purpose, because the comparison found faults that touched every character (box scale, air jump, run order, hit trades, fast recovery, damage kept, reversals, projectile damage): the 19 samematch references were replaced once, with the user's agreement (2026-12-22), the causes being listed in decision 046's round. The 628 matches of the collection run with no error or refusal more. Consumers: docs/localcoord.md, game#142. What is left is item 117.
