---
status: done
depends_on: []
---
# What still follows the development version 54d4148a of Ikemen GO, not v1.0.0

## Description
Decision 063 brings the engine to v1.0.0 on every rule the 113 recorded matches showed. The points below were found by reading the two sources; no recorded match shows them, so none is proven in the real program.

| What | v1.0.0 | 54d4148a | The engine |
|---|---|---|---|
| Two attacks that meet, one with a `p1stateno` (most throws): the first treated lands and the other fails; 54d4148a lets both land, without the states | `char.go:10706-10789, 13432-13657` | `char.go:11168-11313, 12207-12214, 14122-14376` | `hits.go` (the trade) |
| One attack that reaches several fighters: in the order they acted; 54d4148a takes the nearest first, and before them those with a ReversalDef | `char.go:13445` | `char.go:14222-14242` | `hits.go` (order of the getters) |
| Corner push of an attack in the air by an Ikemen GO character: 0; 54d4148a takes its ground velocity | `char.go:919-928` | `char.go:977-1003` | `combat/combat.go` |
| `*.cornerpush.velmul` and `legacy.cornerpushdefaults`: do not exist in v1.0.0, so no content for it uses them; may stay | - | `char.go:977-1021` | `combat/combat.go`, `cornerpush.go` |
| A map holds a decimal number, so `map(x)/2` of 3 is 1.5; 54d4148a keeps the type written and gives 1 | `char.go:9553`, `bytecode.go:3412` | `char.go:9797-9835` | `evaluator/context.go` |
| How much farther an enemy behind counts, for P2: 30, or 30 over the character's scale | `char.go:14247-14310` | `char.go:3985-3998` | `tick.go` |
| The constants are `Default.LegacyGameDistanceSpec` and `Default.LegacyFallYVelYAccel`, not `Legacy.*` | `bytecode.go:2227`, `data/common.const:19-20` | `bytecode.go:2584` | `evaluator/constants.go` |
| The message "Reversal" of the lifebar looks two ticks back; one in 54d4148a | `data/functions.zss:34-56` | `data/functions.zss:34-54` | read from the content |
| Where a hit spark appears: on the side of the fighter hit that its facing gives, less its back width when both face the same way, with what `Width` adds; 54d4148a takes the width without it | `char.go:11468-11484` | `char.go:11313-11360` | `hitSpark` (`tick.go`), which reads the ground widths and adds the back one |

Rules of a ReversalDef, the same block in both versions, that the engine does not have:
- the reversed attacker cannot be hit for `pausetime` + 1 ticks by default, or `unhittabletime`'s second number (v1.0.0, `char.go:984-997, 13568-13570`), and the reverser for its first (`13648-13650`);
- a ReversalDef against a fighter whose HitOverride would catch it;
- `forcenofall`, which drops the fall flag (`13583`), not read for a HitDef either (`11076`).

Found by the review of decision 063, read in v1.0.0 and not seen in a match:
- a Turns member that joins takes an id above every other (`system.go:2171-2176, 2203-2213`), so from then on the other side acts first at equal priority; the engine keeps the order of the slots;
- 5110 to 5120 (getting up) and the end of the guard 140 change the state after the body is settled and before the movement (`char.go:11999, 12021-12028`): where the engine makes them, against the body, is to be compared;
- the speed under which a standing fighter and a corner push stop is 1 over the scale times 320 / `gameWidth` (`char.go:9836-9864`): the engine leaves out the screen's width;
- `P2BodyDist Y` for the states of an Ikemen GO character is the gap between the two bodies (`char.go:9137-9145`); the engine gives `P2Dist Y` to all.

Shortcuts of decision 063:
- two changes of state in a hit pause before the second state runs: the counters are corrected at each change in Ikemen GO (`char.go:6656`), once in the engine;
- a `.zss` state of a MUGEN character keeps the counters it is given as they are;
- a fighter with `PlayerPush` whose push affects its own team is marked as pushed by itself in v1.0.0 (`char.go:13846-14003`), and so keeps its place when it is bound to a fighter that is pushed: `rebindIfPushed` puts back only a bound one that was not (`char.go:14146-14155`); the smoothing of its position between two frames stops too;
- in a tick of several frames (the slow motion of a KO) the fighters are held by the edges of the tick before, where Ikemen GO's camera has moved at each frame (`system.go:2893-2921`).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO v1.0.0 (roadmap decision 038, item 056).

## Acceptance Criteria
- [x] Each point of the table is recorded in a match of v1.0.0 that shows it, then follows it, or says why it stays
- [x] Each fix has a test citing the line of v1.0.0, and the 113 matches stay identical
- [x] The rules of a ReversalDef above are in the engine, each with a test

## Result (2026-12-27, decision 065)
Every point of the table, the rules of a ReversalDef and the points of the review are settled, on 25 matches recorded on v1.0.0 with characters of our own (`testdata/differential/drill-*`); one was a wrong reading (the screen's width), two cannot be recorded (the spark, the lifebar's message).

Left, all rare, none seen in a match:
- two changes of state in a hit pause before the second state runs correct the persistent counters once here, at each change there; a `.zss` state of a MUGEN character keeps the counters it is given;
- the edges of the screen in the slow motion of a KO are those of the tick before (drill-ko-far does not show it);
- a fighter's attack given in the tick counts for the order of the pushes from the tick itself, a spent one until its state ends;
- `*.cornerpush.velmul`, which v1.0.0 does not know, is still read;
- the engine reads the states of a character's `cns` file as a last resort (item 066), where Ikemen GO reads its constants only: a character that has state 180 there alone shows it here, not there.
