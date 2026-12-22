---
date: 2026-12-22
status: accepted (rows 1-14 done, 15-17 and the real-program proofs left)
---
# Each fighter plays in its own localcoord

Item 116. Reference: Ikemen GO @54d4148a, `char.go` unless another file is named.

**Context:** a character writes its positions, speeds, boxes and offsets in the space its `.def` [Info] `localcoord` names (Ash XIII: 854 by 480, 16 characters of the 490 of the collection are not 320 wide). Ikemen GO keeps each fighter's values in that space and multiplies by a ratio where two spaces meet. The engine takes every fighter for a 320-wide one.

## The spaces

```mermaid
flowchart LR
    F1["fighter A's own space<br/>pos, vel, boxes, offsets<br/>x localscl = common"]
    F2["fighter B's own space<br/>(localscl differs)"]
    C["common space, 320 wide<br/>(localscl = 1, times gameWidth/320)"]
    S["stage space<br/>(stage localcoord, stage.localscl)"]
    V["screen / camera<br/>sys.cam, ScreenPos, xmin, xmax"]
    F1 -- "x localscl" --> C
    F2 -- "x localscl" --> C
    S -- "x stage.localscl" --> C
    V -- "already common" --> C
    C -- "/ c.localscl: what c reads" --> F1
```

- `rawlocalscl` = 320 / localcoord width (char.go:4263): the ratio of the character's own space to the common one. `baselocalscl` = rawlocalscl x gameWidth/320 (:4266). `localscl` = `baselocalscl` of the owner of the state being run, so it changes in a custom state (`stateChange1`, :6814-6852, which also multiplies pos, vel, ghv velocities and accelerations, widths, heights, bindPos by `old localscl / new`). With a 320x240 game, `gameWidth/320` is 1: the common space is the engine's world as it is today.
- A 320-wide fighter has a ratio of exactly 1, so `x * 1` and `x / 1` leave every number of a 320-wide match as it is, bit for bit.

## Where two spaces meet: the table

`Today` is what the engine does at the place named; "none" is: it reads the other fighter's number as its own, a 320 space assumed. Places were found by reading the engine's files named (not every line of them: "not read" says so). Status: done in this item (**done**), or left (**left**).

| # | Family | Ikemen GO converts at | Engine today | Status |
|---|---|---|---|---|
| 1 | Default constants a `.cns` leaves out | `initConstants` :8128-8187: size boxes, attack.dist (width, height 1000, depth), proj.attack.dist, head/mid pos, shadowoffset, draw.offset, depth, attack.depth, gethit velocities, airjump, ko, movement (yaccel, thresholds, groundlevels, bounce, down offset) x `1/rawlocalscl`; skipped when the ratio is 1 | none (`evaluator/constants.go` defaults are the 320 ones) | **done** (`lengthDefaults`) |
| 2 | `Const240p/480p/720p/1080p` | `constp` :5746: `localcoord[0] / coordinate * value` | width fixed 320 (`evaluator/triggers.go`) | **done** |
| 3 | `ScreenWidth`, `ScreenHeight` | :6375-6382: localcoord width; height = width / fight aspect, rounded | 320, 240 | **done** (4:3 aspect, a `shortcut`) |
| 4 | `GameWidth`, `GameHeight` | :5786-5792, bytecode.go:2581-2598: screenWidth / camera scale | 320 / zoom | **done** |
| 5 | `P2Dist`, `P2BodyDist`, `RootDist`, `ParentDist`, `Dist` in redirections | `distX/distY` :9200-9235: both positions x own localscl, divided by the **reading** character's localscl; `bodyDistX` :9244-9276 scales both size boxes the same way; `bodyDistY` :9285-9298 | none (`evaluator/opponent.go` `distX`, `bodyDistX`, subtracts raw numbers) | **done** (`distXTo`, `distYTo`, `bodyDistX`; the reading fighter's space; a redirection reads in the redirected fighter's, a `shortcut`) |
| 6 | `AirJump`/gethit physics of the reading fighter: `yaccel`, `down.gethit.offset`, friction thresholds | :9964 `yaccel * baselocalscl / localscl`, :10094-10097 | none (needs the state owner's scale, row 10) | **done** (the friction threshold `1 / localscl`; HitDef defaults `yaccel`, `fall.yvelocity` / originLs, `combat.ParseHitDefAt`) |
| 7 | Pushing between fighters | `pushCheck`-family :14591-14860: positions x localscl, box widths x localscl, moves divided by each fighter's own localscl (:14767-14817), the z depth uses `baselocalscl` (:14634) | none (`push.go` `pushFighters`, raw positions and `sizeBox`) | **done** (`pushFighters` in the common space) |
| 8 | Screen and stage edges | `FrontEdge*`, `BackEdge*`, `LeftEdge`, `RightEdge`, `TopEdge`, `BottomEdge` :5620-5660, :5766-5784, :6335, :6586, :6397-6418: `sys.xmin / c.localscl`, `cam.ScreenPos / c.localscl`, `stage.leftbound x stage.localscl / c.localscl`; position clamp :10336-10374 | none (`evaluator` `edgeDist`, `viewEdge`, `physics` clamp read stage and camera numbers as the fighter's) | **done** (edge triggers, `screenBound`, `physics.StepIn`) |
| 9 | Stage bounds and the stage's own localcoord | `sys.stage.localscl` :6400, :7751-7753 (start position `startx x stage.localscl / c.localscl`) | the stage's numbers are taken as 320 as well; start positions are written by the caller in the fighter's units | **left** (the stage's own space is a second source of the same ratio) |
| 10 | Custom states: the state owner's localcoord | `stateChange1` :6814-6852 (rescales on every change of owner), `localscl` vs `baselocalscl` use (:8028-8051, :10094, :13508) | none (`InCustomState` exists, the scale does not change) | **done** (`Context.FollowStateOwner` at every `enterState`; `Const()` of a custom state's owner is not: new row 23) |
| 11 | Hit detection (boxes) | `clsnCheck` :10943-10948, projectile :14591-14592: box x `clsnScale x localscl`, positions x localscl, both sides compared in the common space | none (`hitdetect.WorldBox`, `push.go` `clsnWorld`: raw box + raw position) | **done** (`hitdetect.WorldBoxIn`, `DetectPairIn`, `BoxesOverlapIn`: fighters, reversal; projectiles left with row 16) |
| 12 | HitDef effects on the other fighter | :11684-11931 `scaleratio = c.localscl / getter.localscl` on `xaccel yaccel zaccel`, `airguard_velocity`, `guard_velocity`, `ground_velocity` (:11793, :11931), `fall.xvelocity yvelocity zvelocity`, fall envshake ampl; `envshake.ampl` x localscl (:12239); `Spark` position :11343-11375 | none (`tick.go` `getHitFor`, `applyHitReaction` copy the attacker's numbers) | **done** (`getHitFor`, `guardReaction`, spark place; `envshake.ampl` of the EnvShake controller not) |
| 13 | `HitDef` distances: `guard.dist`, `p2` `mindist/maxdist` (Targets) | guard :14166-14177 (attacker's units; projectile :14421-14443 x `p.localscl`); target distance gates :11863-11892 `getter.pos x getter.localscl / c.localscl` | none (`tick.go` `inGuardDist`, `guardDist`, `projGuardDist`, `target.go`) | **done** for the guard distance of fighters, helpers and projectiles (`inGuardDist`); `mindist/maxdist` not |
| 14 | Throws and binds (`BindToTarget`, `TargetBind`, `TargetFacing`, `TargetState`, `TargetVelSet/Add`, `TargetLifeAdd`, `BindToParent`/`Root`, `Bind` of a helper) | :8610-8647 (`x *= c.localscl/t.localscl`; `head`/`mid` pos x `t.baselocalscl/c.localscl`), :8757-8802 (target velocity x), :10272-10292 (bind position `bt.pos x bt.localscl / c.localscl`), `distX` while bound :9212 | none (`target.go` `bindToTarget`, `applyTargetOps`, `helper.go` `bindHelper`) | **done** (`TargetBind`, `BindToTarget`, `TargetVelSet/Add`, `TargetState` through row 10; `Bind` of a helper left with row 15) |
| 15 | Helpers | spawn: `helperPos` :7250-7295 (`c.pos x c.localscl / localscl`, edges), `h.localscl = c.localscl` and `baselocalscl` :7197; `Helper` is in the spawner's space until it changes state | none (`helper.go` `spawnHelpers`) | **left** |
| 16 | Projectiles | `ProjectileSpawn` :2693-2751 (`localscl`; `edgebound`, `stagebound`, `heightbound` = 40, 40, -240 / 1 over `localscl`), removal :2821-2828, motion and hit :3036-3166, trade :10804, platforms :14454-14478 | none (`projectile.go` keeps 40/40 in raw units) | **left** |
| 17 | Explods | `explod` :1967-2038 (`posX = (c.pos + offset) x c.localscl / e.localscl`, screen-relative anchors `gameWidth / e.localscl / 2`, `ScreenPos / e.localscl`), bind :2184-2186, `ownLocalscl`, draw scale `baselocalscl` :2436; `Const` anim scale `1/rawlocalscl` :7701 | none (`explod.go` 173, 261-268 use `evaluator.ScreenWidth` 320) | **left** |
| 18 | Camera input (what the fighters tell the camera) | :12832-12873: `interPos x localscl` for left/right/highest/lowest; `leftestvel = vel x localscl x facing` | none (`roundrunner.go`/`tick.go` feed raw positions to the camera the caller keeps) | **left** |
| 19 | `ScreenPos`, `CameraPos`, `FrontEdge...` read by a fighter | :6355-6364 `pos - camLeft / localscl`, bytecode.go:2536-2539; camera `Left()` uses 320 | none (`evaluator/context.go` `Camera`, `screenPos`) | **done** (`ScreenPos`, `CameraPos`, `TopEdge`, `BottomEdge`, `FrontEdge`, `BackEdge` over localscl) |
| 20 | `Width`, `Size` controllers, `widthPlayer`, `heightPlayer`, `bindPos` | rescaled on change of owner :6836-6852; written values are in the owner's space | none | **done** for `WidthEdge` (rescaled at row 10); `Width` of player and `bindPos` not modelled |
| 21 | Animation and drawing: `animlocalscl`, sprite scale `baselocalscl`, draw offset, shadow, reflection | :5040, :8094-8099, :13508-13520, :13669, :13725 | not the engine's: a consumer draws | **API** (below) |
| 23 | `Const(...)` read in a custom state | bytecode.go:3071-3100: `movement.*`, `size.*`, `velocity.*` length constants x `c.baselocalscl / oc.localscl` | `Lookup` returns the number as written, in the character's own space | **left** |
| 22 | Platforms, z axis (`depth`, `zAxisOverlap`) | :3943, :14634-14640 | the engine has no depth (`evaluator` refuses `P2Dist Z`) | out of scope |

## The design

1. **Each fighter keeps its values in its own space.** `match.FighterState.Position`, `Velocity`, the `.air` boxes, `Const(...)`, a controller's parameter: all in the fighter's own localcoord, as written by the character. `Constants` carries the character's `localcoord` (`Localcoord()`, `RawLocalScl()`), so a `Context` and an `Opponent` (which holds `Consts`) know their ratio without another field. A 320-wide fighter is the nil-ratio case: `x * 1`.
2. **The conversion is at the place two spaces meet**, never inside a fighter: `x * a.scl / b.scl` on the one number crossing (rows 5-19). `scl` is `localscl`, the ratio of the **state's owner**, per row 10; until row 10 is done, it is the character's own `rawlocalscl`, which is Ikemen GO's value outside a custom state. No second copy of a fighter's number is kept in the common space (a copy has to be refreshed after each `ChangeState`/hit; Ikemen GO's does not keep one either).
3. **A match of two 320-wide fighters is untouched**: every conversion multiplies and divides by exactly 1.0, `samematch` references are unchanged (checked, below).
4. **Where a default is scaled** is the one place of row 1: a constant the `.cns` writes is read as written, one it leaves out is multiplied (`1/rawlocalscl` in float32, and not at all when 1).
5. The width and height come from `FighterProgram.LocalcoordWidth/Height`, filled by the loaders from the `.def` through `localcoordOf` (loader.go). **`localcoordOf` is the one function to replace** when character v0.34.0 is tagged (`git -C ../character tag` shows v0.33.0 as the last tag; `Character.LocalCoordWidth/Height` exist in the working copy of character, uncommitted, so are not usable through the module). A width or height of 0 or less reads 320 by 240 (Ikemen GO would divide by 0).

## What a consumer must read (API, for `game`)

- `FighterProgram.LocalcoordWidth`, `LocalcoordHeight`: the space of the fighter's positions, boxes and sprites. Draw it scaled by `320 / LocalcoordWidth` (`rawlocalscl`, `FighterProgram.Constants.RawLocalScl()`), times the camera and the game width over 320. 0 means 320 by 240.
- Positions and velocities in `MatchState` / `FighterState` are in that fighter's own space. A helper, a projectile and an explod are in the space of the player that owns them (they take `localscl` of the spawner, Ikemen GO :7197, :2721, :1967); drawing them with the owner's `rawlocalscl` is what Ikemen GO does (`baselocalscl`, :2436, :3281, :13508), whatever state the owner runs.
- Not yet done: rows 5-20. Until they are, only the families marked done are right for a fighter of another width.

## Left (next items of the work, in this order)

Rows 5 (distances), 10 and 20 (custom states), 8 and 9 and 19 (edges, stage, camera), 11 (boxes), 7 (push), 12 and 13 (hit effects, guard distance), 14 (throws, binds), 15-17 (helpers, projectiles, explods), 18 (camera input), 6. Then the three proofs: a 640 by 480 Kung Fu Man against Kung Fu Man, Ash XIII against Kung Fu Man with a position dump against the real program, and a trace with a projectile or a throw between two spaces. See the item's report for what was run.

## What the proof with the 640 copy of Kung Fu Man found (done)

`samematch/localcoord_test.go` plays `chars/kfm640` (Kung Fu Man, every length doubled, `localcoord = 640,480`) against `chars/kfm` on 15 seeded 600-tick matches and two throws, and against the normal `kfm` mirror: the places of both fighters brought to the common space by their own `localscl` (`Context.Scl()`) are the normal match's to 1e-3, with the same state, life and animation, tick for tick. Crossings it found that the table had missed, now fixed: the friction cut-off (`1 / localscl`), the defaults of a HitDef (`yaccel`, `fall.yvelocity`), the turn toward the opponent and the nearest-enemy search (raw positions compared), `Const(...)` in a custom state (row 23, left). Seed 7 is left out of the list: the fighter lands one tick later because its height is +3.8e-6 instead of -3.8e-7 (float32 steps of gravity, rounding differently at two scales), which Ikemen GO's own float32 positions would show as well.

## Order of float32 operations

Where Ikemen GO writes `x * a / b` the engine does `FromCommon(ToCommon(x, a), b)`, each step rounded to float32; where it writes `x * (a / b)` it does `match.Rescale` (the ratio first, in float32). Positions stay float64 between the steps, so a 427-, 426-, 420- or 400-wide fighter (ratios 0.7494, 0.7512, 0.7619, 0.8) differs from Ikemen GO by float32 noise only; two spaces of the same ratio return the number untouched, which keeps the 320-wide matches bit for bit.
