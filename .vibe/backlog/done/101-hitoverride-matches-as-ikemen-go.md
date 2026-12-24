---
status: done
depends_on: []
---
# HitOverride matches attacks as Ikemen GO

## Description
Left out or found wrong while working on item 093 (2026-12-22), from reading Ikemen GO's source (char.go @ 54d4148a), not seen on a recording:
- For a hit that is not a projectile, the slot's state types are compared with the attacker's (11541, `c.ss.stateType`, c being the attacker); `evaluator.OverrideMatches` compares the defender's.
- `forceguard` also makes a guard of a hit that was not guarded (11582-11589).
- `forceair`, `guardflag`, `guardflag.not` and the HitDef's `missonoverride` are not read.
- The override's state is entered at once, where the other hit states are entered on the next tick (decision 039).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each point follows Ikemen GO, with a test citing its line, or is recorded as a deliberate difference

## Result (2026-12-24)
v2.102.0, decision 060. HitOverride reads `forceguard`, `guardflag`, `guardflag.not`, `forceair`; a HitDef reads `missonoverride`. The 628 matches of the collection run with no new error (22 known contents that do not load); the 53 recordings are as close to Ikemen GO as before.
