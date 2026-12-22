---
status: in_progress
depends_on: []
---
# Each fighter plays in its own localcoord

## Description
A character's positions, speeds, boxes and offsets are written in its own localcoord, and Ikemen GO multiplies them by 320 divided by its width (`localscl`, about 350 uses in src/char.go @ 54d4148a) wherever two fighters, the stage or the camera meet. The engine takes every fighter for a 320-wide one. Ash XIII (854x480) therefore moves, hits and is hit in the wrong scale, on top of being drawn too large (game#142). 16 of the collection's 490 characters are concerned (character#106 has the list's origin).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Two fighters of different localcoords meet as in Ikemen GO: distances, pushing, hits, guard distance, throws and binds, the edges of the screen and stage, helpers, projectiles, explods, custom states of the other fighter
- [ ] The triggers and controllers that convert do it as Ikemen GO does (`const240p` and the like, `screenpos`, `p2dist`, `gamewidth`...)
- [ ] A recorded match of a 854-wide character against Kung Fu Man is identical to the real program's, or its first difference is explained
- [ ] Every match between 320-wide fighters is unchanged
