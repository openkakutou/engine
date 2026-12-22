# 046: Causes found by seeded random inputs, rounds 5 and 6

Context: decision 045 left four first differences of a plain Kung Fu Man mirror under random inputs (seeds 116, 21, 22, 23: 1100 frames after the 210-frame intro). Each was traced to Ikemen GO's source (commit `54d4148a`) and fixed with a test written first. Seeds 116, 22 and 23 are now identical over all their frames (the committed `kfm-random-116`, `-22`, `-23`: 1313, 1320 and 1313 frames). Round 6 closed the hit trade, gave `Tick` the camera after the move, and corrected seven points of an independent review and five found by a recorded match of a real character.

## Causes fixed, round 5

| # | Cause in Ikemen GO | What the engine did | What a player sees now |
|---|---|---|---|
| 1 | Air jump: `actionPrepare` enters state 45 on a press of up (`Buffer.Ub == 1`) in the air, at least `movement.airjump.height` above the ground, with fewer than `movement.airjump.num` jumps made; the count resets out of the air (char.go:12313-12319, 12347) | No air jump (listed as a shortcut) | A character with `airjump.num` jumps a second time in the air (seed 116 tick 925, seed 23 tick 333) |
| 2 | Run order: players run attacking first, then idle, then the others, lower player id first (`updateRunOrder`, char.go:14012-14063); the engine used it only for pushing | Player 1 always acted first | A throw by player 2 holds player 1: the thrower's TargetBind runs before the victim's `isbound` check, so the victim no longer drops out of the throw at once (seed 21 tick 270). In a Simul match the ids run P1, P3, P2, P4 (`initPlayerID`, system.go:2235-2262), so P3 acts before P2 |
| 3 | A fighter bound by a TargetBind keeps its place, its velocity is not applied (`posUpdate`, `nobind`, char.go:10081-10117) | The thrown fighter also moved by its velocity on the tick the bind placed it | The thrown fighter starts its flight from the bind's place, 2.8 units nearer than before (seed 21 tick 310; the 143 against 145.8 of the `kfm640` throws, decision 045) |
| 4 | Fast recovery from lying down: a key pressed while lying (not the menu key) takes `RandI(1, (time+1)/2)` off the lie-down time, unless `down.recover = 0` or `nofastrecoverfromliedown` (char.go:13231-13242) | The lie-down always lasted its full time | A knocked-down fighter gets up earlier when its player taps a key (seed 21 tick 397) |
| 5 | Reversal frame handling: `system.zss` State +1 runs state -1 again on the tick a fighter gets out of a hit state with control (system.zss:25-37) | A fighter acted one tick after regaining control | A move pressed on the last tick of hit stun comes out that tick (seed 22 tick 485) |
| 6 | The camera (`Camera.action`, camera.go:340-625) and the screen edges it gives (`system.go:2871-2876`) | The differential run had none, the stage bounds stood in | In the differential run: fighters stop at the screen edge, as in the recording (seed 23 tick 486, both throws of decision 045) |

## Closed in round 6

- **Hit trade** (seed n35, a trade of P1's 230 and P2's 400). Two HitDefs that reach each other go through `resolveHitTrade` (char.go:11222-11262): the higher `priority` lands alone; at the same priority a Dodge lands nobody, a Miss loses to a Hit, two Misses land nobody, two Hits trade. The default is priority 4, Hit (char.go:755-756). The trace `n35k` is identical over 1310 frames. shortcut: the coin toss for a HitDef that makes its target unhittable on contact (a throw) and the ReversalDef case are not done.
- **The camera API.** `TickConfig.FollowCamera` is called once the fighters have moved and pushed each other, with what each gives the camera (`CameraTarget`: `InterPos`, `MoveCamera`, `VelX`, in the common space: the position and the velocity times `Scl`, char.go:12832-12873; a fighter in hit pause or in `PosFreeze` gives a velocity of 0, char.go:12836-12852), and returns the screen edges to clamp the fighters with. Ikemen GO moves its camera there and clamps with the new edges (`system.go:2958-2972`). `Screen` stays the camera of the tick before, which the fighters' own triggers read. Without `FollowCamera`, `Screen` clamps. The differential harness uses it (`differential/camera.go`); the game keeps its own camera (`game/native/internal/game/camera.go`) and can pass its own function.
- **Corrections of decision 045**, found by the review and by a recorded match (below). Decision 045 rows 11 (boxes) and 16 (projectiles) left a thrown projectile's boxes at `size.xscale` and `size.yscale` 1.

| Point | Source in Ikemen GO | Before | Now |
|---|---|---|---|
| A turn on a state change (a MUGEN character's `ChangeState` or its guard entry) reads where the opponent is at that moment | `changeStateEx`, char.go:6971-6974; `rdDistX`, char.go:9318-9322 | It read where the opponent stood as the tick began, which only the turn of the commands reads (char.go:13954-13958) | An opponent that crossed this tick, having acted first, turns the fighter that changes state |
| A projectile takes its thrower's `size.xscale` and `size.yscale` for its boxes | char.go:7923-7925, 2998-2999 | 1 and 1 | `Projectile.XScale`, `YScale`; a thrower of scale 0.8333 throws a box 0.8333 times as wide |
| A ReversalDef's `p2stateno` is pended like a HitDef's | char.go:11597-11609 | The attacker entered the state at once | Its number changes at the reversal, its movetype is H and control goes, the state is entered at its next tick |
| The animation of a custom state's owner scales the boxes of a fighter that plays it | `animPN`, char.go:8078-8080 | It read P2's, who in a team match need not be the owner | `Context.ClsnScale` reads the state owner |
| `P2,Const(size.ground.front)` and the other lengths | bytecode.go:2864-3110 (the character read's base `localscl` over the reader's) | Converted to the target's space | Converted to the reader's (`Context.ReaderScl`, set on the Context a redirection reads) |
| A bound explod follows its owner's `InterPos` in its own space | char.go:2184-2186 | Raw, wrong once the owner changed space | Converted by the owner's `localscl` over its own |
| A stage explod from the right edge adds the game width as it is | char.go:2253-2257 | Divided by its `localscl` | 320, as Ikemen GO does (only `setPos`'s offsets divide, char.go:1983-1990) |

## A recorded match of a real character (round 6)

`Street Fighter/Sagat (CVS2)` of `ikemen-quick-versus/chars` (`size.xscale = 0.8333`, a helper that throws a Projectile every tick, `localcoord` 320) against `chars/kfm`, a script of 420 idle ticks then 1100 ticks of random keys and Tiger Shot motions, recorded with the nightly of the other matches. Not committed: the character is the corpus's. Compared frame by frame, each line is the first divergence after the fix of the line above it:

| Fix | Identical frames before the first divergence |
|---|---|
| none: Sagat's groove helper asserts `intro` for 300 ticks (state 8000, `time = [0,299]`), which holds the round at RoundState 1 | the engine began the fight at tick 281, Ikemen GO at 352 |
| `AssertSpecial intro` of a helper holds the round, as the global flag it is (`GSF_intro`, compiler_functions.go:146; `IntroAsserted`) | 449 |
| Collision detection takes the frame once the states ran: a `ChangeAnim` of the state replaces the frame at once (`updateCurFrame`, char.go:5043, 12608-12610); the engine did it only for a state entered. kfm's walk (state 20) shows its first frame to the hit the tick it is entered | 450 |
| A Projectile's HitDef numbers are evaluated as the controller runs, in its thrower's context, with the draws of `Random` in the fighter's sequence (bytecode.go:8631-8650); they were read raw at the hit, so Sagat's damage `ifelse(ceil((56+var(1)*7)*parent,fvar(7))...)` landed 0 | 487 |
| `$` counts from the last change of any direction (input.go:901-960): kfm's blocking, `$F, x`, is recognised when D is let go with F held and x pressed | 631 |

The first recording had 210 idle ticks and showed a fight 71 ticks later than the engine's: Ikemen GO skips the intros on a button press (`runIntroSkip`, system.go:2753-2790) and the script's first button was at tick 211 (not verified by a run); a script of a character with a long intro must stay idle until its fight begins. First divergence of the match now: tick 632, P2 guards a projectile of Sagat's helper in Ikemen GO (state 150, life 937, power +36) and the engine does not land it: the projectile box (x 131.9 to 146.9 at the scale 0.8333) lies 1.6 units from P2's hurt box (x up to 130.3); not looked into.

## Left, named

- Seed 21, trace `s21k`: tick 1056, P2 pressed against the screen edge, 45 in Ikemen GO against 46.0 in the engine. `FollowCamera` does what the first idea for it was (clamping with the camera after the move) and the difference stays, so the order of the camera is not the whole cause. Seeds n31 (tick 753, P1 jump attack, element 1 against 2 after a hit pause) and n33 (tick 863, P1 and P2 in states 210 and 200 at distance 32, Ikemen GO moves each 7.5 away, the engine does not) are not looked into.
- Helpers run after all the players. Ikemen GO sorts them with the players (`updateRunOrder`): an attacking helper (priority 5) runs before an idle player (4), an idle helper (2) after every player. Not done: no recorded match shows it yet.
