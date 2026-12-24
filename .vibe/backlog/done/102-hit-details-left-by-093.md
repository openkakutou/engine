---
status: done
depends_on: []
---
# Hit details Ikemen GO has and the engine lacks

## Description
Read in Ikemen GO's source during item 093 (2026-12-22), not done there and not seen on a recording:
- a fighter knocked out by a plain hit gets the KO fall (`nokofall`, `kovelocity`, char.go:12012-12019);
- the hit pause is one tick shorter for a WinMUGEN player's own hits (the engine does it for projectiles only);
- commands keep buffering during the hit pause;
- a trip goes to 5070 and a hit on a lying fighter to 5080;
- `forcestand`, and the power a ReversalDef gives.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each point is checked in the source and follows Ikemen GO, with a test citing its line

## Result (2026-12-24)
v2.102.0, decision 060. A trip enters 5070, a hit on a lying fighter 5080, a ReversalDef gives its `getpower`. Left: items 125 (dizzy) and 126 (hit type none). The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
