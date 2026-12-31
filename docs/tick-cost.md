# What a tick costs

`cmd/matchcost` plays a character against itself, both sides driven by the
engine's computer, round after round, and says what one tick costs in CPU time.
With `-digests` it writes the digest of the whole state after every tick instead
(`docs/samematch.md`), to compare two versions of the engine.

```
           ┌─ -digests ─► one line a character: 8 hex digits a tick
CHAR.def ──► samematch.ComputerMatch, 1,800 ticks
           └─ (none) ───► one line a character: ms of CPU a tick, the first 300 left out
```

The characters are given by path and read where they are: nothing of the
collection is copied into the repo.

## Measure

```
CHARS=~/workspace/ikemen-quick-versus/chars
go build -o matchcost ./cmd/matchcost
./matchcost "$CHARS/Dragon Ball/C18/C18.def" "$CHARS/King of Fighters/Ash/Ash.def"

GOOS=js GOARCH=wasm go build -o matchcost.wasm ./cmd/matchcost
node --stack-size=8192 "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" matchcost.wasm \
  -reference "$PWD/testdata/reference" "$CHARS/King of Fighters/Ash/Ash.def"
```

- The time is CPU time, not the clock's: native, the process's with its garbage
  collector; under Node, the main thread's, which runs the WebAssembly (Linux only,
  from `/proc`).
- A loaded machine still moves it, by a third or more. To compare two versions,
  alternate them, several runs each, and take the median.
- `-cpuprofile` writes a profile of a native run. For WebAssembly, `node --cpu-prof`
  names the Go functions.

## Check what a tick asks of the allocator, and how many copies of a fighter it makes

`go test ./samematch` also plays the four matches of the repo that need no
collection (`kfm-mirror`, `kfm_zss-mirror`, `kfm-simul`, `kfm_zss-tag`) and counts,
after 100 ticks of warm-up, what the engine's `Step` asks for a tick: the bytes and
the allocations (`runtime.MemStats`: `TotalAlloc` and `Mallocs`) and the copies of a
fighter made for another to read (`evaluator.FighterCopies`, added to by `Snapshot`,
which `snapshotOf` calls, and by `fillContext`: 3 KB or more each, whether they
allocate or not). The figures are in `samematch/testdata/cost.json`. A match that
asks for more than 10 % above its bytes or allocations, or for one more copy, fails,
naming the match, the figure and the recorded one. Bytes and allocations do not move with the machine: twelve
runs (six with `GOMAXPROCS=2`) differed by one byte a tick. The copies are exact: three
runs gave the same count to the unit, 3,000, 3,500, 10,500 and 18,581 in the 500 ticks
measured (6, 7, 21 and 37 a tick).

```
go test ./samematch -run TestMatchCost                         # check
go test ./samematch -run TestMatchCost -update-samematch-cost  # record, when a change is meant
```

One more copy of each fighter in each tick (a `Snapshot` in the loop of `tickSlots`,
tried once and taken out) made the four matches fail: 8 copies a tick against 6, 9
against 7, 25 against 21 and 41 against 37. The counter costs nothing measurable: `cmd/matchcost` on Ash and Felicia, five
runs each, alternating, median 2.11 ms and 7.61 ms a tick without it, 2.09 ms and
7.35 ms with it.

The copies counted are those two functions' only. Other copies of an `Opponent` are
made by assignment and are not counted: `snapshotOf` copies the parent and the root
of a helper, `enterRedirect` gives a redirected fighter its P2 (`CurrentP2`,
`enemyOf`, `playerOf`), and `helperWithLiveParent` and `ownerOfHelpers` fill `readHelper`
and `liveOwner`. A target lent to a turn (`lentTarget`) is no copy: it is the `Context` in the runtime. Running the check alongside other tests would add their
allocations and copies: the test does not call `t.Parallel`.

## Guard the cost of a read on another fighter

`TestRedirectedRead_GeneralPath_CostsLessThanAHundredTimesTheFightersOwn`
(`evaluator/redirect_cost_test.go`) reads `p2, Ctrl`, a trigger that goes through
the general path (`enterRedirect`, a `Context` made from the copy), and `Ctrl` on
the fighter itself, in the same run: the best of nine rounds of 20,000 reads each.
It fails above 100 times. Measured on the machine of 2026-12-31: 143 to 234 ns
against 7 to 16 ns (9 to 23 times) in 20 runs on a calm machine, and 293 to 720 ns
against 15 to 17 ns (18 to 45 times) in 20 runs with sixteen busy loops beside it.
Slowed on purpose to 5.2 microseconds a read, it fails (346 times). It is not
built with the tag `comparereadings`, which makes every read dearer.

## What a read on another fighter's real Context costs

`go test ./evaluator -run '^$' -bench BenchmarkRead_OnAnotherFighter -benchtime 5000000x -count 5`
(`evaluator/read_cost_bench_test.go`, not run by `go test`) times the same trigger
three ways: on the reader, on another fighter through its copy (`p2, X`), and on the
real `Context` of that fighter, read with the reading state of the reader (`readState`
in `evaluator/reading.go`: who reads, whether the fighter read is out of its state, its
P2 for the expression, and the runner, a package variable `enterRedirect` sets and
`leaveRedirect` puts back, so that nothing is written on the fighter read). `Ctrl` goes through the general path of a redirection, `StateNo`
through the one that reads the field in the copy. Five runs, 2026-12-31, the machine
shared (load 5 to 7 of 8), ns a read, none allocates:

| Trigger | The reader itself | Another, through the copy | Another's real Context |
|---|---|---|---|
| `Ctrl` | 10.3 to 16.0 (median 12.6) | 137 to 182 (167) | 32 to 45 (39.6) |
| `StateNo` | 11.7 to 18.4 (17.5) | 20.9 to 27.7 (25.4) | 39.8 to 52.4 (45.3) |

The real `Context` is 4 times quicker than the copy for a trigger on the general
path, and slower than the copy for one that takes the fast path: about twice as slow
for `StateNo`, where the copy's read is a field in a struct and the real one first
sets and puts back the reading state (computing it, `readerScl`, `playerHitID` and
`readerIsIkemen`, is most of the 45 ns). These figures are those of the first measure,
when the marks were written on the `Context` read; the state kept beside the reading
replaces them since step 4, see the table below.

## Compare the readings through the copies with the fighters (until item 146)

Built with `-tags comparereadings`, two kinds of reading are read twice: through the
copies of the other fighters the reader holds, as the engine does, and on a scratch
copy of the reader in which each of them is the fighter as it stands at that instant
(`evaluator/compare_readings.go`, with the root package's `compare_readings.go`
telling where the fighters are: the hooks'
targets lent and helpers made, else the runtimes, the fighter of the turn's included). The kinds are every redirection
that only reads, and every trigger that reads another fighter with no redirection
(`readsOthers`: `P2StateNo`, `P2Life`, `P2StateType`, `P2MoveType`, `P2Name`,
`P3Name` to `P8Name`, `P2Dist`, `P2BodyDist`, `ParentDist`, `RootDist`, `ParentExist`,
`NumEnemy`, `NumTarget`, `NumHelper`, `NumPlayer`, `ID`, `LastPlayerID`, `Index`,
`GetHitVar`, `ExplodVar`, `HelperIndexExist`, `PlayerIDExist`, `PlayerNoExist`,
`PlayerIndexExist`, `ClsnOverlap`, `ProjClsnOverlap`; the redirection of such a trigger is
compared as a redirection). Only the outermost reading is compared: a trigger inside the
argument of another, or inside a redirection, is not. A trigger reading none
of the others is not compared unless `COMPARE_READINGS_OTHERS_EVERY=N` asks for one in
N of them, which finds the triggers the list forgets. `COMPARE_READINGS_EVERY=N` compares
one in N of the readings of triggers with no redirection (the redirections are all
compared) and is written in the first line of the table.

Without the tag the production code is unchanged: `compile` calls
`comparedTrigger` once per node when an expression is compiled (and `redirectTo` calls
`compared` once per redirection), and each returns what it is given. A difference is
gathered by trigger, redirections (`(none)` for a trigger alone), moment (whose turn,
whether the one read has acted, or itself, no such fighter, several fighters) and
cause, with its count, its first match and tick and the two values. A copy of a
fighter that is no more there stops the comparison of a redirection (cause: a copy has
no real fighter); a trigger is read all the same. The comparison goes away with item 146.

What it does not cover: a read made by the Go code of a controller or of the tick
rather than by a trigger, which no expression compares. They are `statemachine/maps.go:92-96`
(the maps of another fighter), `statemachine/statemachine.go:393` (P2 valid, the walk
in), `statemachine/statemachine.go:647-650` (the parent's variables), `statemachine/helper.go:31-58`
(the helpers listed), `statemachine/target.go:40-43`, `hits.go:298` (targets), `target.go:250-254`
(a fighter found by slot), `tick.go:3276` (`noautoturn` reads the P2), `evaluator/explod.go:91`
(an explod's position from the P2), `evaluator/varop.go:41-49` (a variable written in another, in the copies),
`evaluator/projectile.go:23-49` (the root's projectiles), and the `Opponent`s `tick.go`
hands to hit detection and to `tickFighter`.

```
go test -tags comparereadings ./samematch -run TestReadings -v -timeout 0
go test -tags comparereadings ./samematch -run TestReadings_ReferenceMatches -skip TestReadings_ReferenceMatches/simul-corpus -v -timeout 0   # one process of two
COMPARE_READINGS_FILE=/tmp/groups.txt go test -tags comparereadings ./internal/differential   # in game/native
```

`COMPARE_READINGS_FILE` is written at each difference and every 1,000 readings
compared: only the number of readings compared, in its first line, stops up to 1,000 short of the end.

## Compare two versions

A change of speed must leave every match the same. Build `matchcost` at the two
versions, write the digests of the same characters with each, and compare:

```
./matchcost-old -digests "$CHARS/Marvel/Thor/Thor.def" > old.txt
./matchcost-new -digests "$CHARS/Marvel/Thor/Thor.def" > new.txt
cmp old.txt new.txt
```

`go test ./samematch` does it for its nineteen matches against the digests of the
repo; this reaches the whole collection and the computer's play.

## Where the time goes

A character against itself, 1,200 ticks, the first 300 left out, ms of CPU a tick,
median of 5 alternated runs, the same engine without and with decision 062
(2026-12-25, Ryzen 7 3750H, Go 1.26.7, Node 22, a calm machine). On the same machine
under load every figure is two to three times higher, both alike.

| Character | WebAssembly without | with | | native without | with | |
|---|---|---|---|---|---|---|
| Kung Fu Man | 0.38 | 0.27 | 1.4x | 0.29 | 0.13 | 2.2x |
| Android 18 (C18) | 1.90 | 0.58 | 3.3x | 0.77 | 0.22 | 3.5x |
| Ash | 4.63 | 2.08 | 2.2x | 4.29 | 1.62 | 2.6x |
| Mai (XIII) test | 17.53 | 5.25 | 3.3x | 10.38 | 2.67 | 3.9x |
| Juli | 5.56 | 2.36 | 2.4x | 4.78 | 1.71 | 2.8x |

The rules added since 2.108.0 cost a part of it: before them the same five took 0.19,
0.56, 1.81, 4.32 and 2.16 ms in WebAssembly, on the same runs. The likely cause, not
profiled, is what another fighter reads (`evaluator.Opponent`): it grew, and it is copied
for each helper.

The Contexts are kept and reused, and an int of the Context is read by a switch
(decision 062). Against a version that hid the Contexts from the compiler and read the
ints by their offset, both with `unsafe`, the same runs gave -15 % to +11 % native and
+0 to +14 % in WebAssembly except Mai's -2 %, part of it
the noise of the machine. Contexts made anew at each tick cost Kung Fu Man 2.4 times the CPU cycles.

For a character with many helpers and explods (Ash), what is left is mostly not
its triggers: it is the copies of the helpers and of their snapshots that keep the
runtimes given to `Tick` as they were, the garbage collector behind them, and the
parameters of Explod and ModifyExplod, looked up by name each time they run.
