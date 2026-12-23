---
date: 2026-12-23
status: accepted
---
# The lifebar's action messages are events of a `LifebarAction` controller, run by Ikemen GO's own action.zss
**Context:** item 124. Ikemen GO shows "First attack", "Counter hit", "Just defended", "Danger" and the others beside the lifebar: the Statedef -4 of `data/action.zss` calls functions of `data/functions.zss` and the `lifebarAction` controller (bytecode.go:12994-13070). The engine did not know the controller and loaded neither file.

**Decision.** The engine runs the two files themselves and reports each `lifebarAction` as an event, as it does for `EnvShake` or `PalFX` (`evaluator.ControllerEvent`, `TickResult.Events`).
- A host that wants the messages loads its fighters with `LoadActionFighterProgramFS` or `LoadActionFighterProgram` (same arguments as `LoadFighterProgramFS`; `data/` in the search folders). They add `functions.zss`, `action.zss`, `common.cmd` (the `holdback` command of "Just defended") and `common.const` (`MsgFirstAttack`, `StateGuard_start`...), loaded last as the Tag loader loads `tag.zss`. A file not found is named in `missing` and its messages do not come.
- The other loaders load none of them, so a match whose host gives no such file runs as before (the samematch digests of every match that plays no `lifebarAction` are unchanged).
- The event has the controller's parameters as written and evaluated (`spr`, `anim`, `snd`, `text`, `time`, `timemul`, `top`, `refreshtype`, the palfx ones...) and a `side` parameter, 1 or 2 as the `TeamSide` trigger numbers it: the side of the fighter that ran it, or of the one `redirectid` names (the parry goes to the enemy, action.zss:29-32). Not written: `refreshtype` is 2 and `time` the lifebar's own `displaytime`, which only the host knows; `timemul` is to be applied by the host (Ikemen GO multiplies the resting time, bytecode.go:13067-13068).
- A content's or character's own `lifebarAction` (tag.zss's partner change, any `.cns` or `.zss`) is reported the same way.

**What a host does, step by step.** (1) Load each fighter with the Action loader and `data/` in the search folders. (2) Run `Tick` or a runner as always. (3) After each tick, read the `Events` of the fighters and keep those of `Type` `"LifebarAction"`. (4) Read `side` to choose the message list of the lifebar, `spr` (group, number; the constant is already read, `const(MsgFirstAttack)` is 401), `anim`, `text` and `snd` to know what to show or play, `top`, `time` and `timemul` for how long. (5) Apply `refreshtype`: 0 adds, 1 and 2 refresh an identical message (2 makes it come in again, fightscreen.go:6076-6093). (6) Draw nothing when the lifebar has no `[action]` section (fightscreen.go:6052).

**Triggers added (each with its Ikemen GO line).**

| Trigger | Ikemen GO | The engine reads |
|---|---|---|
| `FirstAttack` | `sys.firstAttack[teamside] == playerNo` (bytecode.go:3735-3736); set in the get-hit fighter's update (char.go:12939-12945), closed once either side has it (system.go:2721-2723) | `Context.FirstAttack`, set after the actions of the tick of the hit, one per side, closed by the first one |
| `MoveCountered` | `\|mctime\|` while `counterHit` (char.go:5974-5979), `counterHit = getter.moveType == A` at a hit (char.go:12075-12077) | `Context.CounterHit` with `MoveContactTime`, cleared with it on a state entry; the defender's move type is the one the tick began with |
| `HitOverridden` | `hoverIdx >= 0` (bytecode.go:3757-3758), reset at the fighter's update (char.go:12985) | `Context.HitOverridden` |
| `ComboCount` | `sys.comboCount[teamside]` (char.go:5664-5669), added at each unguarded hit (char.go:12084, fightscreen.go:6185-6190), reset when no opponent is in a hit state (fightscreen.go:2628-2631) | one count for the side, added to every member of the side at the hit, read the next tick |
| `ReceivedDamage` | `receivedDmg += min(life, loss)` at each life loss (char.go:8954), reset out of a hit state or when guarded (12647-12679) | each hit's loss once, in `strike`, a kept state included |
| `ConsecutiveWins`, `Dizzy`, `GuardBreak` | counters and flags the engine has no source for | 0, false, false (shortcuts, commented) |

The new fields are skipped by the samematch digest with their reason: nothing reads them but these triggers.

**Messages of the two filmed matches.** The frames are those of the real program (`frames/ikemen`, numbered from 1); the tick is the engine's, by the film's own script (`match.json`, `inputs.txt`). A message slides in, so its first visible frame is one or two after the tick the controller ran in; the white text of a message that comes from the right shows two frames late.

| Film | Message | Real program, first visible frame | Engine, tick of the event |
|---|---|---|---|
| Kira | First attack (P1) | 598 (to 668) | 597 |
| Kira | Counter hit (P2) | 818 (to 848) | 816 |
| Kira | Counter hit again, comes in again (refresh 2) | 851 (to 917) | 849 |
| Dark Phoenix | First attack (P2) | 261 (to 329) | 259 |
| Dark Phoenix | Just defended (P2) | 336 (to 407) | 335 (`spr` 424) |
| Dark Phoenix | Danger (P1) | 425 (to 554) | 424 (`timemul` 2) |

The lifebar agent fitted the start of the messages on the real pictures at 597 (First attack), 849 (the refreshed Counter hit) and 480 (another film, not checked here). The engine's events fall on 597 and 849: **the host adds no offset**; it starts the message on the tick of the event. (The engine's own hit ticks are 595 and 848, one before the ticks the agent read for the hits; the order is hit, then Counter hit one tick later, then First attack one tick after that, as Ikemen GO's update sets it.)

The engine reports one more message after the film ends (Combo 5 at tick 792, the film stops at 643); no message of the film is missing. The offset is the same one or two frames for all, so the ticks agree to the precision of the pictures; no probe of the real program gave the tick of the controller itself.

**Not done.** `WinClutch`, `WinSpecial` and `WinHyper` stay false (the finishing move's kind is not tracked): their messages never come. `WinPerfect` and `WinStreak` come with the round-end triggers the engine already has and `ConsecutiveWins` 0. The Action loader does not combine with the Tag or Turns loader (a host with both loads one common file list only). The message's own sound and sprite are the host's.

| Alternative | Why not |
|---|---|
| A copy of the logic of action.zss and functions.zss in Go | two copies to keep, and the conditions are a file the content may replace; the game ships its own common files |
| A new controller-less API (`Tick` returns the messages) | the engine would need to know the messages; a character's own `lifebarAction` would be a second path |
| Load action.zss in every loader | a Statedef -4 run every tick costs and changes the digests of every match |

Licence: the two files are copied into `testdata/reference` as the others are (MIT, `LICENCE-ikemen-go.txt`, `PROVENANCE.md`); nothing of them is in the library.
