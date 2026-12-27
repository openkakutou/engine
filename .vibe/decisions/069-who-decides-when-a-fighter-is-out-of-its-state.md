# Who decides when a fighter is out of its state
**Context:** a third review, of the corrections of decision 068, found nine points. Three of them were regressions of those corrections.

**Decision:** each is recorded on Ikemen GO v1.0.0 before it is corrected, with a seventh drill character in three versions (`kfm-drill7.def`, `-win`, `-ik`). The recordings agree with the source on every point. Lines are v1.0.0's; the tick is the first one the engine played otherwise.

| Rule | v1.0.0 | Seen in | The engine before |
|---|---|---|---|
| The version of the states' owner counts only while the current state runs (`minus` 0): in its negative states and for its commands a fighter follows its own, in another's states too | `char.go:3679-3685, 11927-11991, 13294, 13311` | drill-versions (228) | the owner's, since 068 |
| So does one that another reads | `char.go:5299-5310` | drill-versions-ik (235) | the version of nobody |
| A helper made in a pause acts once before the pause holds it | `char.go:11717-11731, 12524-12536` | drill-born-in-pause (230) | held at once, since 068 |
| `movement.down.gethit.offset` x goes to the right whichever way the fighter faces | `char.go:7509, 9811` | drill-lying (302) | the way it faces |
| A PosFreeze does not hold that offset | `char.go:9807-9824` | drill-lying (644) | held |
| A helper sees the enemy its keys have just moved | `char.go:13385-13387` | drill-prepared (232) | the state of the tick before |
| A TargetState finds it there: that state is its PrevStateNo | the same | drill-prepared (574) | the one before |
| Of a HitDef's `guard.dist` and an AttackDist in one tick, the last decides | `bytecode.go:10986-10991` | drill-prepared (676) | the HitDef |
| `Enemy`, `EnemyNear` and `NumEnemy` of a fighter read through a redirection | `char.go:5674-5684, 14247-14317` | drill-versions (366) | none, 0 |
| `P2BodyDist Y` read through one follows the reader's version | `char.go:9137-9145` | drill-versions-ik (372) | the version of the one read |
| The postype of an Explod of an Ikemen GO character defaults to none | `bytecode.go:6202-6205`, `compiler.go:8152-8156` | no trace holds an explod: `ExplodVar` in the real program, x 30 against -40 | `p1` |

`Context.OutOfState` tells which: `tickFighter` sets it until the current state runs, and a redirection always has it.

The recorder itself was broken by 068: it looked for a stage's `zoffset` in `[Camera]`, where no stage has it, and refused every match. It is in `[StageInfo]`.

**Reason:** reading `stWgi` as "the owner of the states" was half of it; a rule of who decides needs its two halves shown, the one that changes and the one that must not.

**Consequences:** none for a host.
