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

## Check what a tick asks of the allocator

`go test ./samematch` also plays the four matches of the repo that need no
collection (`kfm-mirror`, `kfm_zss-mirror`, `kfm-simul`, `kfm_zss-tag`) and counts,
after 100 ticks of warm-up, what the engine's `Step` asks for a tick: the bytes and
the allocations (`runtime.MemStats`: `TotalAlloc` and `Mallocs`). The figures are in
`samematch/testdata/cost.json`. A match that asks for more than 10 % above its bytes
or allocations fails, naming the match, the figure and the recorded one. Bytes and allocations do not move with the machine: twelve
runs (six with `GOMAXPROCS=2`) differed by one byte a tick.

```
go test ./samematch -run TestMatchCost                         # check
go test ./samematch -run TestMatchCost -update-samematch-cost  # record, when a change is meant
```

When the fighters stopped being copied for each other (backlog item 146), the check
lost its count of the copies (6, 7, 21 and 37 a tick) and the bytes went from 2,730,
3,172, 14,590 and 7,088 a tick to 2,695, 3,125, 14,462 and 7,083; the allocations
stayed 10, 22, 29 and 27. A fighter is never made at a tick: the runtimes are those of
`tickWork`, the links are pointers, and the lists of helpers they make are the only allocation
they add: a tick begins with the lists in `tickWork` (`helperLists`, nothing allocated), and
one list is made for each change of a player's helpers (a turn that made some, a drop of
those destroyed). Running the check alongside other tests would add their
allocations: the test does not call `t.Parallel`.

Since every player steps the commands of every other one (item 157, decision 086), the four
matches ask for 5,024, 28,486, 5,483 and 26,778 bytes, in 16, 68, 28 and 66 allocations: each
list keeps its own progress, copied when it changes, and the computer of these matches presses
keys all the time.

## Guard the cost of a read on another fighter

`TestRedirectedRead_GeneralPath_CostsLessThanAHundredTimesTheFightersOwn`
(`evaluator/redirect_cost_test.go`) reads `p2, Ctrl`, a trigger that goes through
the general path (`readRedirected`), and `Ctrl` on the fighter itself, in the same run:
the best of nine rounds of 20,000 reads each. It fails above 100 times. It checks that
`Ctrl` has no quick read on the fighter (`intField.onOpponent`), so that the read it times
is the general path. A read made slower on purpose than 100 times the fighter's own fails.

## What a read on another fighter costs

`go test ./evaluator -run '^$' -bench BenchmarkRead_OnAnotherFighter -benchtime 5000000x -count 5`
(`evaluator/read_cost_bench_test.go`, not run by `go test`) times the same trigger on
the reader and on another fighter (`p2, X`), which is read where it stands, with the
reading state of the reader (`readState` in `evaluator/reading.go`: who reads, whether the
fighter read is out of its state, its P2 for the expression, and the runner, a package
variable that `readRedirected` and `runRedirected` set and put back, so that nothing is written on the
fighter read). They put it back with no `defer`, which costs 1.5 to 2 ns more of the 26.5 of a read of `Ctrl` on another
fighter (median of six runs on a quiet machine; 24.9 before the reading was put back by a function,
about 28 with a `defer`, 32 with a generic one): a panic that a host recovers leaves the reading, which
`ResetReading` clears as the next tick begins. `Ctrl` goes through the general path of a redirection, `StateNo` through the one
that reads the field in the fighter. Five runs, 2026-12-31, the machine shared (load about 15 of 8),
ns a read, none allocates:

| Trigger | The reader itself | Another fighter |
|---|---|---|
| `Ctrl` | 20.2 to 26.8 (median 23.9) | 57.3 to 78.5 (63.9) |
| `StateNo` | 19.9 to 23.0 (20.9) | 36.9 to 45.9 (40.2) |

Before the change the read of another fighter went through a copy: 137 to 182 ns (median
167) for `Ctrl` and 21 to 28 (25) for `StateNo`, measured on a machine with a load of 5 to 7. The general
path is two to three times quicker now, the field read about 1.6 times slower, the fighter's own reads being
slower on this loaded machine as well (11 to 17 ns then).

## Compare the versions of a character's matches

`cmd/matchcost` on Kung Fu Man (`testdata/reference/chars/kfm/kfm.def`), Ash and Felicia, HEAD
and the change alternated, three runs each, on a machine with a load of about 15 of 8, ms of CPU a tick:

| Character | Before (3 runs) | After (3 runs) |
|---|---|---|
| Kung Fu Man | 0.243, 0.242, 0.260 | 0.188, 0.205, 0.131 |
| Ash | 2.26, 2.41, 2.37 | 1.33, 1.31, 1.02 |
| Felicia | 7.93, 9.62, 9.03 | 3.18, 3.05, 3.39 |

Their `-digests` of 1,800 ticks are the same (the links are skipped by the digest: a match handed back holds none).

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
profiled then, was what another fighter reads (`evaluator.Opponent`, a copy that grew and
was made for each helper, which backlog item 146 removed).

The Contexts are kept and reused, and an int of the Context is read by a switch
(decision 062). Against a version that hid the Contexts from the compiler and read the
ints by their offset, both with `unsafe`, the same runs gave -15 % to +11 % native and
+0 to +14 % in WebAssembly except Mai's -2 %, part of it
the noise of the machine. Contexts made anew at each tick cost Kung Fu Man 2.4 times the CPU cycles.

For a character with many helpers and explods (Ash), what is left is mostly not
its triggers: it is the helpers cloned to keep the
runtimes given to `Tick` as they were, the garbage collector behind them, and the
parameters of Explod and ModifyExplod, looked up by name each time they run.
