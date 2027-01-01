# The same match, tick for tick

Backlog item 110. The differential (`docs/differential.md`) compares the engine
with Ikemen GO on Kung Fu Man. This check compares the engine with itself, on
real characters: a refactor must leave every match the same, tick for tick.

```
Specs() ──► samematch.Run ──► engine.RoundRunner / TeamRunner, seeded inputs
                                   │ after every tick
                                   ▼
                      Digest(runner): every field, by reflection ──► 32 bits
                                   │
samematch/testdata/reference.json ◄┘  compared; the first differing tick is named
```

- `go test ./samematch` plays 19 matches of 600 ticks: the 14 characters of
  `~/workspace/ikemen-quick-versus/chars` that items 108 and 109 were proven
  on, a corpus Simul match, and four matches of the repo's own characters (`kfm` and `kfm_zss`: mirror, Simul, Tag) that
  always run (the only `.zss` characters are `kfm_zss`: the corpus's one other,
  Akiha, is refused at load). Each match's `Brings` says what it covers. A corpus match is
  skipped with a message when its characters are absent, and all of them with
  `-short`. The inputs are seeded (an xorshift generator, no CPU), the engine
  alone plays: no `game`.
- A changed match fails with the character, the tick, and the command below.
- It also plays the four of them that need no collection to check what a tick asks for:
  memory and allocations (`docs/tick-cost.md`).
- The reference holds 32 bits per tick in hex (about 5 KB a match). Updating it
  is explicit, like the differential's baseline, and writes only the matches
  the run played:

  ```
  go test ./samematch -run TestSameMatch -update-samematch
  ```

- The digest reads the whole of the runner, so a field added to `Context`,
  `FighterRuntime` or the like is in it without anyone adding it. What it leaves
  out is the `skips` list of `samematch/hash.go`, a reason each: the loaded
  programs, the constants, the animation tables, the `EndsMatch` function. A
  value it cannot read (a function, a channel) stops it, naming the type. The
  parameters of the controller events are hashed as a set: the engine builds
  them from a map, so their order changes between runs and nothing reads it.
- Two runs, and two machines (amd64), give the same digests: maps are read in
  the order of their digests, floats by their bits, nothing by address.

The same digests compare two versions of the engine on any character of the
collection, both sides played by the computer: `cmd/matchcost -digests`
(`docs/tick-cost.md`).

## The links between the fighters

`Context.P2`, `Parent`, `Root`, `Helpers` and `Players` point to the fighters of the match: they are skipped (`skips` in `samematch/hash.go`), as are `TickStart`, `StateOwnerCharacter` (the constants and versions of the state owner) and `AnimCharacter` (the animations, constants and sprite file of the players `AnimSource` names), which come from the fighters and their programs. A tick hands none of the links back, so they are nil in every match the digest reads. `TestRedirection_ReadsTheSameAsTheFighterItself` (`evaluator/redirection_test.go`) shows that a field of the `Context` is read on another fighter with no other line of code.
