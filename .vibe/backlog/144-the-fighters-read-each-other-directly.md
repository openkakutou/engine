---
status: in_progress
depends_on: []
---
# The fighters read each other directly, not through copies

## Description
In Ikemen GO v1.0.0 a character is a pointer: another reads it and changes it where it stands. Here each fighter holds copies of the others (`evaluator.Opponent`, 96 lines of fields, 3 KB each), which some forty places make or refresh. A field, or a moment of the tick, that one of them forgets is a defect. Known members of the family:

- fields a copy lost: `TestSnapshot_CarriesWhatTheTriggersOfAnotherFighterRead` was written after `root,NumTarget` and others read 0;
- moments: what `AngleDraw`, `Offset` and `Trans` left on a fighter whose turn is to come (v2.141.0); `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` exist only to correct copies;
- writes: a controller with a `redirectid` waits for the end of the turn (decision 075), a target is lent then given back (`lentTarget`), a variable written in another goes through `VarOps`.

```mermaid
flowchart LR
  subgraph today
    A[fighter in its turn<br/>a copy itself] --> O[Opponent copies]
    O -. made and refreshed in ~40 places .- R[the real fighters]
  end
  subgraph after
    B[fighter in its turn<br/>in place] --> L[list of the fighters of the match]
    L --> R2[the real fighters]
  end
```

The diagram shows what goes away: the copies, and the fighter in its turn being itself a copy given back at the end.

**Tried on 2026-12-31** (a throwaway benchmark of the evaluator, `StateNo = 20` read on another fighter): 180 ns through `fillContext`, 10 ns on the real `Context` with the reader's marks (`ReaderScl`, `OutOfState`) set for the time of the reading; making one copy takes 264 ns. It shows that the compiled expressions can run on the real fighter. It says nothing yet of the whole tick.

## Stages
Each is released alone, and leaves every match as it was.

1. The fighter in its turn runs in place: `tickFighter` takes its runtime by pointer, and gives nothing back. The match handed to `Tick` still stays as it was: it is copied once, at the start.
2. A list of the characters of the match, by slot and serial, that a redirection reads. `enterRedirect` sets the reader's marks on the real one and takes them back.
3. What v1.0.0 does to everyone before anyone acts (`actionPrepare`) is done for real, on everyone: `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` go.
4. The writes are made at once: `lentTarget`, `VarOps`, `AssertOps` and `RedirectedOps` go, and decision 075 is replaced.
5. `Opponent`, `Snapshot` and `fillContext` go, with the tests that keep them aligned.

Stage 2 decides: if the matches change for a reason that is not an old defect, or if a tick is slower (`docs/tick-cost.md`), stop and write why.

## Acceptance Criteria
- [ ] No reference match of `samematch` and no recorded match of the `game` repository changes, or the change is proven closer to v1.0.0
- [ ] `evaluator.Opponent` no longer exists
- [ ] A tick costs no more than before, measured as `docs/tick-cost.md` says
- [ ] A new `Context` field is read on another fighter without any other line of code
