---
status: in_progress
depends_on: []
---
# Triggers Ikemen GO refuses and the engine plays

## Description
Etna is refused by Ikemen GO for `trigger2 = enemynear,movetype! = H` (etna_common.cns line 527): an `!` followed by spaces then `=` is not `!=` ("Invalid data: h", runs of 2026-12-22 in decision 043). Decision 040 wrongly said a controller parameter was the cause. Two things are missing: that rule in `IkemenRefusal`, and the order of the trigger lines (character#103), without which a faulty `trigger2` is dropped instead of refusing.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `movetype! = H` and `movetype ! = H` are refused, `movetype != H` plays
- [ ] A faulty trigger of group 2 and up refuses the character when Ikemen GO does; every character of the collection newly refused is refused by the real program too
