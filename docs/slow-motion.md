# The KO slow motion: frames, ticks and what the game does

Ikemen GO's loop runs the round's clock (`stepRoundState`, `system.go:2862`) on every frame, and the
fighters only on the first frame of a tick. During the KO slow motion (`slow.time`, `slow.fadetime`,
`slow.speed` of the fight.def's `[Round]`; `system.go:2651-2693, 2985-3005, 3253`) one tick takes several
frames, so `over.waittime`, `over.wintime`, the inputs' wait (`inputWait`, `char.go:9526-9539`), the
control's return and the poses are counted in frames. The engine owns that model (item 117, round 15).

| What | Where |
|---|---|
| The slow motion of a match | `round.Timings.Slow` (`round.Slow{Time, FadeTime, Speed}`); the zero value is none: every tick is one frame, the behaviour of a host that gives none |
| The frames of the last tick | `RoundRunner.Frames` and `TeamRunner.Frames` (1 without slow motion; 4 on the first slowed ticks of the nightly's 0.25), set by each `Step`; the host draws that many frames for the tick (interpolating between the tick before and this one) |
| The model | `round.Pacer` (`pace.go`): a function of `Slow`, of the tick that decided a KO and of the ticks, so a replay reproduces it |
| The clock | each `Step` runs the clock once for each frame the last tick took after its first, then once for its own; `Clock.InputWait`, `TakesControl` and the poses follow |

Measured against the real program (KO at tick 405): the nightly's `[Round]` (slow.time 60, fade 45) takes
84 frames for ticks 406-427 and the winner's inputs wait from tick 417; SFZ3's (40, 30) takes 90 frames for
ticks 406-438. Both are tests (`round/pace_test.go`).

## What the game deletes and reads

The game's `Match.Advances`, `endFrame`, `slowSpeed` and the fields `slowLeft`, `tickBuilt`, `tickCount`,
`frameAdd`, `frameSpeed`, `noTick`, `framePending` (`native/internal/game/match.go`, branch `player-sees`) are
this model: they go, with `settleRound`'s `m.slowLeft = ...`. The game reads `Frames` after each `Step` and
draws that many frames for the tick, gives `Timings.Slow` from the fight.def's `[Round]` (`slow.time`,
`slow.fadetime`, `slow.speed`, and `AssertSpecial nokoslow` not read: shortcut), and no longer feeds the
clock itself. The two models must not live side by side: the engine's clock already counts the frames.

## The fade out of the round

Ikemen GO starts the round's fade out before the round ends, not at its end (system.go:3385-3438). With
`rs4t = -over.waittime`, the fade's length (`fadeout.time`) and `overTime = max(over.time, fade)` (the round
lasts that long after RoundState 4 begins, fightscreen.go:3558-3560), the fade starts when
`sys.intro == rs4t - 2 - overTime + fade`, 29 ticks before the round is over for a fade of 30.

| What | Where |
|---|---|
| The fade's length | `round.Timings.FadeOut` (ticks; 0 is none, as before). `differential` takes `fadeOutTime` in match.json, 30 when absent |
| Where the fade is | `RoundRunner.FadeFrames` and `TeamRunner.FadeFrames` after each `Step`: the frames since the fade started (0 on the frame it starts, counted with the slow motion's extra frames), -1 before it and before the first step |
| roundnotover | a fighter asserting it holds the clock one tick back at the fade's start until it is let go (system.go:3544-3547); the fade does not start meanwhile |
| Skipping the poses | a button pressed after the win poses began (two steps after they were sent) brings the clock down to the fade's start at once, unless a fighter asserts `roundnotskip`; the fade then starts even with `roundnotover` (system.go:3412-3425) |

The game draws the fade from `FadeFrames` and the fade's length, and no longer counts the end of the round on its
own. With no `FadeOut` (0) the round ends over.time ticks into RoundState 4, or at once with a button in the
poses, and roundnotover has no effect: the clock would turn back one tick after the round is over
(system.go:1977, 3388, 3545), so a host that wants roundnotover gives the fade out of its fight.def.
