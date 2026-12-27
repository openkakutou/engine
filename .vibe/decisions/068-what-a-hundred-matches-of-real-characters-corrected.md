# What a hundred matches of real characters corrected
**Context:** a hundred more matches, a hundred characters who each fight the next one with keys drawn by chance, were recorded on Ikemen GO v1.0.0. The engine played most of them tick for tick; each of the others led to a rule.

**Decision:** every gap is traced to its cause in v1.0.0, corrected with a test, and the 95 matches that could be recorded are kept, all of them identical (decision 066). The tick is the first one the engine played otherwise. Lines are v1.0.0's.

| Rule | v1.0.0 | Seen in | The engine before |
|---|---|---|---|
| A fighter read through a redirection has its own P2 | `char.go:5136-5146, 14247-14317` | rayman-vs-nool (973) | none: `EnemyNear, P2Dist X` was 0 |
| A helper with `keyctrl` has the walk, jump, crouch and guard of its player's keys, unless the computer plays it | `char.go:11740, 11973` | ggx-baiken-ex-vs-devo (771), devo-vs-athena-cvs (1293), athena-cvs-vs-black-widow (909), black-widow-vs-megaman (594) | players only |
| Those moves of every char are made before any of them acts | `char.go:13385-13387` | devo-vs-athena-cvs (1293) | shown for the P2 alone |
| The camera follows a helper whose `ScreenBound` has `movecamera` | `char.go:12256-12310, 11789-11793` | bardock-vs-natsu (432), ggx-baiken-ex-vs-devo (556) | players only |
| Everyone starts a round in state 5900, its character having it or not | `system.go:2536-2554` | invisible-vs-link (1), megaman-vs-invisible (1) | state 0 with control when it lacks it |
| A helper enters its first state at its own turn | `char.go:3497, 6746, 6939` | erza-vs-vivi (1002) | when it is made |
| Attack and defence are float32 | `char.go:11360, 12428` | ranma-ranko-vs-rayman (296), catherine-vs-ragna (1032) | float64: 2 over 0.8 was 2.5 |
| The edges that push are float32 | `char.go:13893-13916` | babidiz2-vs-erza (711) | float64 |
| `airguard.velocity` with an x alone keeps the default y | `char.go:893`, `bytecode.go:7823-7830` | maria-vs-bison-cvs2 (1306), bison-cvs2-vs-leonardo (688) | y 0 |
| A Pause and a SuperPause of one tick both start | `char.go:9150-9195`, `system.go:2833-2853` | athena-98-vs-ant-man (958) | the last one |
| `guard.dist` of a ReversalDef | `char.go:771-822` | blaque-vs-athena-98 (366) | not read |
| The end of the guard turns the fighter | `char.go:6732-6735, 12024-12028` | blaque-vs-athena-98 (501) | it did not |
| `movement.down.gethit.offset` | `char.go:9807-9817, 12627-12630` | mai-vs-bomberman (1289) | not read |
| A fighter taken out of another's states is in its own space at once | `char.go:6572-6614` | akainu-vs-saitama-by-boyboyz (1040) | from its next action |
| `NoKO` of a MUGEN character is `GlobalNoKO` | `bytecode.go:5059-5077` | akainu-vs-saitama-by-boyboyz (1042), saitama-by-boyboyz-vs-emolga (1296) | its own only |
| `[Remap]` gives the buttons of the commands | `compiler.go:8217-8268`, `input.go:2233-2262` | bonus-kun-kofa-vs-eko (391), eko-vs-ruby (539) | read by `character/cmd`, never applied |
| `projstagebound` is counted from the limits of the camera's view | `char.go:2595-2596`, `camera.go:122-123` | eko-vs-ruby (632) | from the stage's `leftbound` and `rightbound` |
| A projectile that is over, with a hit left, still has its guard distance | `char.go:13680-13741` | green-arrow-vs-donovan (929) | only a live one |
| The version of the states' owner decides (`stWgi`): distances cut to whole numbers, and nine other rules read with it | `char.go:9096, 9130, 880, 5303, 9746, 12648, 13265, 13294`, `bytecode.go:2226, 6036, 6208, 10098, 11070` | galka-monk-vs-ggx-jam (1059) for the distances; the others by reading | the fighter's own version |
| Two fighters less than 0.0001 apart are at one place, 0 from each other | `char.go:8993-8997, 13466` | luigi-vs-cavendish (647) | a hair ahead, within guard distance |
| Only a move time of 0 is held by a pause: a helper's below 0 moves for ever | `char.go:11725-11730, 5700-5703` | cavendish-vs-pikachu (744: its `pausemovetime` of 30 nines wraps below 0) | held |
| A HitDef or a ReversalDef without `guard.dist` keeps the reach of an AttackDist | `char.go:760`, `bytecode.go:4902-4909, 10986-10991` | lee-rekka-vs-lilith (627) | the constants again |

One gap was the comparison's own: its camera had no height, which `ScreenPos Y` reads (rayman-vs-nool, 850). `differential/camera.go` now follows the highest fighter as `Camera.action` does (`camera.go:389-417`), and puts the ground on the stage's row.

Five of the hundred are not kept, for the real program gives no trace of them: Yiori 1 and Yiori 2 have a `.def` that names an `iori.cmd` which is not there, so it stops as it loads them (mina-cvs-vs-yiori1, yiori1-vs-riesz-maab, nakoruru-cvs-vs-yiori2, yiori2-vs-riesz), and beerus-vs-galka-monk is not played twice the same (two traces in five runs).

**Reason:** two readings of the rules (decisions 065 and 067) had not found these; real characters combine them in ways no drill was written for.

**Consequences:** a host's camera must read `CameraTarget.Helpers`, or Bardock leaves its view, and the host gives `TickConfig.ViewLimits`.
