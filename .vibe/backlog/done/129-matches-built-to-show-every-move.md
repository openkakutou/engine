---
status: done
depends_on: []
---
# Reference matches built to show every move, not drawn at random

## Description
The 222 recorded matches of the store play random keys. Measured on 2026-12-27 (engine v2.113.0), over 191 characters of the collection:
- 21 % of the attack states (`movetype = A`, 200 to 4999) that the characters' files define are entered by a player (2714 of 13180), 9 % of those numbered 1000 and more (721 of 8148); 28 characters enter none of these;
- 11 matches of 222 reach a KO, 2 have a computer player, 1 has teams;
- 82 % of the engine's statements run at least once in the store and `testdata/differential` together;
- a trace holds the players' state, position, speed, life and power: no helper, explod, projectile or sound.

The Product Owner (2026-12-27): the quality of the matches counts, not their number. Agreed: matches built on purpose, ten characters first, then a decision on the rest.
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056).

## Acceptance Criteria
- [x] One command measures what the matches cover: attack states entered per character, situations (KO, rounds, teams, computer), and says what a new match adds
- [x] A match is built from a character's own commands: each move asked for with full power, against an opponent standing, crouching, in the air, guarding
- [x] The trace also compares helpers, projectiles, explods and sounds, as far as v1.0.0 lets them be read; what cannot be is written down
- [x] Ten characters of different makes are recorded, each divergence has its cause and is corrected or listed
- [x] Only the matches that add something are kept

## Progress (2026-12-28)
- `ikemen-trace coverage` reproduces the measure of the need: 191 characters of the collection, 2714 attack states entered of 13186 (the need said 13180; the 6 more are not explained). The four characters of the repository are counted too: 2754 of 13334.
- A trace also holds helpers, projectiles, explods and sounds (docs/differential.md, What a trace holds). Two matches of the store recorded again give the same fighters.
- `ikemen-trace build` makes matches from a character's `.cmd` on the engine.
- The matches recorded so far showed what decision 070 lists, each corrected with a test.
- 42 matches kept of 50 recorded, all identical to their end: the four that were not showed ten more causes (decision 070). A second reading found ten defects in the corrections, corrected and most of them shown by drill-explods and drill-wins. To decide: the other characters.
- A third reading corrected three more defects of these corrections; a dialogue at a match's end is item 131.
