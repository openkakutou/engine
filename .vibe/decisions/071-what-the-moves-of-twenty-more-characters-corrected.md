---
date: 2026-12-28
status: accepted
---
# What the moves of twenty more characters corrected

**Context:** decision 070 builds matches from a character's commands. The Product Owner asked for twenty more characters, chosen among those that use the controllers and triggers the store showed least.

**Decision:** 80 matches of 20 characters are recorded on Ikemen GO v1.0.0 and kept: 57 were identical at once, 23 parted from the engine. Each cause was found in v1.0.0's source and corrected; all 80 are identical. The rules are tested in `recorded_moves_test.go`, `evaluator/undefined_test.go` and the packages' own tests.

| Rule | v1.0.0 | Seen in (tick) | The engine before |
|---|---|---|---|
| What is not there is undefined: it counts as 0, but `!`, intervals and most functions keep it | `bytecode.go:1095-1895` | ramlethal-ex-moves-2 (412) | 0, so `!target,ishelper` was true without a target |
| A fighter whose enemies are all over KO has no P2 | `char.go:5178, 14286` | eko-moves-ko (5050) | the last one |
| `Max` and `Min` give a float; an int is an int32 | `bytecode.go:1790-1812`, `compiler.go:709-715` | ramlethal-ex-moves-2 (507) | ints without an end |
| A projectile keeps the attack multiplier of its throw | `char.go:2513` | link-young-moves-2 (803) | its thrower's when it hits |
| One thrown backward faces the way it goes; its remove velocity goes its thrower's way | `char.go:7638-7643, 2655` | ramlethal-ex-moves-4 (516) | after its first move |
| One whose animation is missing takes its thrower's | `char.go:7605-7617` | ramlethal-ex-moves-2 (2819) | none |
| Projectiles are kept in the order they are thrown | `char.go:7555-7571` | ramlethal-ex-moves-4 (1283) | the player's last |
| A `SuperPause` raises the defence of the enemies hit before its tick | `char.go:12414-12422` | ramlethal-ex-moves-2 (2777) | those hit in it too |
| A new helper counts in the parameters that make it | `bytecode.go:5625` | magneto-moves-1 (1626) | from its making on |
| A helper with `helpertype = player` runs -3 and -2, stands on the screen and pushes as a player | `char.go:11790, 11934` | doctor-strange-giang-moves-1 (2712) | as any helper |
| The target of a helper that destroys itself is freed and stays as it is | `char.go:9952, 12182` | ronald-moves-2 (479) | sent to 5050 |
| The camera moves on every frame of a KO's slow motion | `system.go:2894` | goku-moves-ko (481) | once a tick |
| An explod the last frame finds held keeps the part of its step already shown | `char.go:1976-2007` | popeye-moves-ko (2893) | none of it |
| Every parameter draws its `Random`, read by the engine or not; a `ModifyExplod` without its explod draws those of `remappal` and `id` only | `bytecode.go:5790, 6615` | gohan-z2-moves-3 (1321) | the `freqmul` of a `PlaySnd` drew none |
| A postype forgets the facing of an explod before the new one is read | `bytecode.go:6652-6690` | majin-vegeta-z2-moves-ko (1075) | after |
| `ExplodBindTime` leaves the explod its next step | `char.go:7165` | majin-vegeta-z2-moves-1 (2120) | took it |
| A sound stopped later in its tick is not heard | `char.go` (`Char.playSound`) | ice-ryu-vs-kfm (727) | told to the host |

An independent review compared the change with v1.0.0's source and found rules no match shows, corrected and tested as well: the order of a `Helper`'s `size.*` (`compiler_functions.go:680-742`), the power given to a helper of the player type (`char.go:8461-8469`), `IsHelper(-1)` for a MUGEN character (`char.go:5519-5526`), a variable of negative number (`char.go:8104-8108`), a refused helper that reads nothing (`bytecode.go:5625`), and a `StopSnd` that reaches the sounds of the earlier states of its tick (`bytecode.go:11302-11325`).

What the camera of the host does with a slow tick:

```mermaid
sequenceDiagram
  participant R as Round runner
  participant T as Tick
  participant H as Host (FollowCamera)
  R->>T: Frames 4, Shown 0.25 0.5 0.75 1
  T->>T: states, movement, pushes
  loop each frame of the tick
    T->>H: where the fighters are shown on this frame
    H-->>T: what the camera shows
    T->>T: holds the fighters inside
  end
  T->>T: hits, once, as the last frame leaves them
```

**Not followed:** a helper of the player type as the P2 of its enemies (backlog item 133).

**Reason:** the matches of a character's own moves, on characters that use other functions, still show rules that no random key had: 80 matches, 17 rules.

**Rejected alternatives:** keeping only the 23 that parted: the others hold the moves of characters no other match plays, which `ikemen-trace coverage -adds` measures.
