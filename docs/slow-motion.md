# The KO slow motion: frames, ticks and what the game does

During the KO slow motion (`slow.time`, `slow.fadetime`, `slow.speed` of the fight.def's `[Round]`;
`system.go:2651-2693, 2985-3005, 3253`) one tick takes several frames of Ikemen GO's loop. What runs on which:

| Runs on | What |
|---|---|
| The first frame of a tick | the fighters, and the round's clock once the round is decided (`FightScreenRound.act` returns false on the other frames, `fightscreen.go:3604-3606`, and `stepRoundState` then does nothing, `system.go:3334-3337`): `over.waittime`, `over.wintime`, `over.time`, the inputs' wait (`inputWait`, `char.go:9526-9539`), the poses and their skip all count **ticks**, the same as without a slow motion |
| The last frame of a tick | the push of the fighters and the hits (v1.0.0, `system.go:2888-2891`). Every frame before it has ended by holding the fighters on the screen (`2909-2921`), so one a throw holds past the edge is back on it by then: `TickConfig.Frames`, which the runners set from `round.Pacer.Next` |
| Every frame | the fade out (`fightscreen.go:3573-3576`), the drawing, and a replay's inputs (`netplay.go:1257-1280`), of which a tick reads the ones of its first frame |

The engine owns that model (item 117, rounds 15 and 18).

| What | Where |
|---|---|
| The slow motion of a match | `round.Timings.Slow` (`round.Slow{Time, FadeTime, Speed}`); the zero value is none: every tick is one frame, the behaviour of a host that gives none |
| The frames of the last tick | `RoundRunner.Frames` and `TeamRunner.Frames` (1 without slow motion; 4 on the first slowed ticks of the nightly's 0.25), set by each `Step`; the host draws that many frames for the tick (interpolating between the tick before and this one) |
| The model | `round.Pacer` (`pace.go`): a function of `Slow`, of the tick that decided a KO and of the ticks since the round began, so a replay reproduces it |
| The clock | each `Step` runs the clock once, whatever `Frames` was |

Measured on the real program (nightly fbc481fa, whose `system.go`, `fightscreen.go` and `char.go` are those of
54d4148a), `sys.intro` dumped on every frame of a Kung Fu Man mirror decided at tick 260: tick 261 has
`sys.intro` -1 and one frame, tick 262 has -2 on its four frames, and `sys.intro` goes on by one a tick; over.waittime (45)
is reached at tick 305, the winner kicks when asked at ticks 281 and 301, the poses come at tick 375. That match
is `testdata/differential/kfm-ko-press`, identical to its last frame; the frames of each tick are in
`round/pace_test.go`. An earlier version of this page said that the clock counts frames ("the winner's inputs wait from tick
417" after a KO at 405): that was inferred from a dump without `sys.intro` and is wrong, the wait is from tick 450.

## What the game deletes and reads

The game's `Match.Advances`, `endFrame`, `slowSpeed` and the fields `slowLeft`, `tickBuilt`, `tickCount`,
`frameAdd`, `frameSpeed`, `noTick`, `framePending` (`native/internal/game/match.go`, branch `player-sees`) are
this model: they go, with `settleRound`'s `m.slowLeft = ...`. The game reads `Frames` after each `Step` and
draws that many frames for the tick, gives `Timings.Slow` from the fight.def's `[Round]` (`slow.time`,
`slow.fadetime`, `slow.speed`, and `AssertSpecial nokoslow` not read: shortcut), and no longer feeds the
clock itself. The two models must not live side by side.

## The fade out of the round

Ikemen GO starts the round's fade out before the round ends, not at its end (system.go:3385-3438). With
`rs4t = -over.waittime`, the fade's length (`fadeout.time`) and `overTime = max(over.time, fade)` (the round
lasts that long after RoundState 4 begins, fightscreen.go:3558-3560), the fade starts when
`sys.intro == rs4t - 2 - overTime + fade`, 29 ticks before the round is over for a fade of 30.

| What | Where |
|---|---|
| The fade's length | `round.Timings.FadeOut` (ticks; 0 is none, as before). `differential` takes `fadeOutTime` in match.json, 30 when absent |
| Where the fade is | `RoundRunner.FadeFrames` and `TeamRunner.FadeFrames` after each `Step`: the frames since the fade started (0 on the frame it starts, the slow motion's extra frames counted), -1 before it and before the first step |
| roundnotover | a fighter asserting it holds the clock one tick back at the fade's start until it is let go (system.go:3544-3547); the fade does not start meanwhile |
| Skipping the poses | a button pressed after the win poses began (two steps after they were sent) brings the clock down to the fade's start at once, unless a fighter asserts `roundnotskip`; the fade then starts even with `roundnotover` (system.go:3412-3425) |

The game draws the fade from `FadeFrames` and the fade's length, and no longer counts the end of the round on its
own. With no `FadeOut` (0) the round ends over.time ticks into RoundState 4, or at once with a button in the
poses, and roundnotover has no effect: the clock would turn back one tick after the round is over
(system.go:1977, 3388, 3545), so a host that wants roundnotover gives the fade out of its fight.def.
