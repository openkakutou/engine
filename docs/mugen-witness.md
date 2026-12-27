# MUGEN 1.1 as a second witness

Ikemen GO v1.0.0 is the reference (`docs/differential.md`). The drill matches are also played in MUGEN 1.1 beta 1, to know what each of their rules is:
one that both programs have, or one of Ikemen GO alone (roadmap decision `057`). Nothing here changes what the engine does: a difference is listed, and the Product Owner decides.

## Playing a match in MUGEN

```
docker build -t mugen-wine differential/witness
python3 differential/witness/witness.py play -m <MUGEN folder> -w /tmp/witness testdata/differential/drill-trades
```

prints, for each scene and fighter, the values the two programs give, as `value@tick`. It needs Docker, Python and a copy of
MUGEN 1.1 beta 1, which is only read and never comes into the repository. The state of every tick is in `<work>/<match>/mugen.jsonl`, with the names of `ikemen.jsonl`;
`compare` prints the comparison again, `--shot <tick>` keeps a picture, `--seed` takes another seed (MUGEN draws some results).

```mermaid
flowchart LR
  match["match.json, inputs.txt<br/>and our characters"] --> copy["copies of the characters:<br/>actions triggered by the time,<br/>numbers noted in variables"]
  copy --> mugen["MUGEN 1.1 in Wine,<br/>every tick drawn"]
  mugen -->|"debug text read<br/>from the screen"| lines["one line a tick"]
  lines --> twice{"two runs alike<br/>on every tick?"}
  twice -->|no| mugen
  twice -->|yes| trace["mugen.jsonl"]
  trace --> compare["compared with ikemen.jsonl"]
  compare --> verdict["mugen.json, beside the match"]
```

The diagram shows why a run can be trusted: nothing depends on a key pressed at the right time but walking, jumping and guarding, and a state counts only when two runs give it.

- **Actions.** `inputs.txt` says who enters which state in which tick: the copy has a `ChangeState` for each, triggered by the time. Directions
  held are real keys, sent at 20 ticks a second.
- **Numbers.** Each fighter notes its state in variables at the start of its turn, which is the state the tick before ended in. A helper that no pause stops prints the notes with
  `DisplayToClipboard`; `player.py` reads them from Xvfb's screen file. A fighter held by a pause notes nothing, and is read directly.
- **Every tick is drawn.** MUGEN leaves drawings out when the machine is late: Ctrl-F turns that off, and a tick that is missing makes the match played again.
- **Lining up.** MUGEN gives control 49 ticks after its `RoundState` 2 begins, Ikemen GO v1.0.0 at once. Ticks count from the `RoundState` 2 of each; the actions come later.

What is left out of every comparison, because it is one tick wide and always the same:

- the power of a hit is there in the tick of the hit in MUGEN, in the next one in Ikemen GO, which says so (`char.go:12160`, "In Mugen these happen instantly instead of in the next frame. This way is more consistent with damage, however");
- the end of a hit, a tick later in Ikemen GO (see the first line of the table).

`AnimElemNo` is not compared, nor are helpers, projectiles, explods and sounds: they are seen by what they do to the fighters.

## The verdicts

They are written beside each match, in `mugen.json`; `witness.py table testdata/differential/drill-*` puts them here. Lines are those of v1.0.0's `src`; "later" is the development version 54d4148a or the nightly named.

<!-- verdicts -->
<!-- /verdicts -->
