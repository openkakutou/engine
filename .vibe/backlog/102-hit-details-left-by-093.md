---
status: todo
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
- [ ] Each point is checked in the source and follows Ikemen GO, with a test citing its line
