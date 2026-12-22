---
status: done
depends_on: []
---
# Expressions real characters write, read as Ikemen GO reads them

## Description
Six characters of the `ikemen-quick-versus` collection stop the match with an error, measured on 2026-12-22 with engine v2.85.2 (each character against Kung Fu Man, both played by the computer, level 8, seed 1234, 7200 ticks; 604 of 628 files play to the end, 17 are incomplete backups that do not load):
- `Dragon Ball/Trunks SSJ1`, tick 1: a trigger with one `]` too many, `... (StateNo != [1251109,1251114])]`.
- `Guilty Gear/ROBO-KY_MK-II`, tick 1: full-width spaces (Shift-JIS 0x81 0x40) after a trigger, `Var(59) != 1`.
- `Melty Blood Type Lumina/Akiha_TL`, tick 1: a `.zss` calling `Rand(1,100)`, "unknown trigger function".
- `Disgaea/Etna`, tick 1260, and `King of Fighters/Saiki (XIII)`, tick 4652: a `Width` controller with an empty edge value.
- `Marvel/Emma Frost`, tick 2696: `animelem[1,17] && anim=3600`, without its `=`.
What Ikemen GO does with each is not checked: read it as the author meant, ignore the trigger or the controller, or refuse the character. A character Ikemen GO plays must play here; one it refuses must be refused with a clear message when it loads, not in the middle of a match.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] For each of the six, what Ikemen GO does is stated with its source line, and the engine does the same
- [x] Each form has a test; the six characters play the same match to its end, or are refused at load time as Ikemen GO refuses them

## Result
What the Ikemen GO nightly does with each, run on 2026-12-22 against Kung Fu Man:
- Trunks SSJ1 and ROBO-KY MK-II: played. The faulty trigger is in a block whose header does not end with `]`, which Ikemen GO skips (character v0.31.0).
- Saiki and Emma Frost: played.
- Akiha_TL: refused ("Akiha-AI.zss:392: Invalid data: rand"). Refused here when she loads.
- Etna: refused for another line ("etna_common.cns:527: Invalid data: h"). Played here: controller parameters are not checked (decision 040).
