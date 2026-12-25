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

TABLE
