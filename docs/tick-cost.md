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
