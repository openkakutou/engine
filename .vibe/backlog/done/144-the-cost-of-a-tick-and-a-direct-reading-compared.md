---
status: done
depends_on: []
---
# The cost of a tick is checked, and a direct reading is compared with the copies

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

## What this item does
The first of three: this one changes no match and no reading. Then 146 replaces the copies, and 147 makes the writes at once (decisions 077 and 078; approach chosen with an architecture consultation, approved by the Product Owner on 2026-12-31).

1. **An automated check of what a tick costs**, by counts that do not depend on the machine: bytes and allocations asked for per tick on the matches of the repository that always run, and bytes copied by the copies of the fighters. Tried on Kung Fu Man against himself, 900 ticks: 14,814 to 14,889 bytes a tick over eight runs.
2. **A comparison in the tests**: every redirected trigger is read both ways, through the copy and on the real fighter, and each difference is reported with the trigger, the reader, the one read and the tick. The reader's marks (`ReaderScl`, `ReaderHitID`, `ReaderIsIkemen`, `OutOfState`, the P2) go in a stack beside `redirectContexts`: a reading never writes in the fighter it reads. The fighters are found by slot and serial at each reading, never kept from one turn to the next.

Every kind of difference is explained: a value the copy corrects on purpose (`showBeforeTurn`), an old defect, or a reason to stop. If one is a reason to stop, or if the direct reading is slower, 146 is not started and the reason is written.

## Acceptance Criteria
- [x] A tick that asks for clearly more memory, or copies more, than the recorded figures fails the tests; shown by slowing it on purpose once
- [x] The comparison runs on the reference matches and on the recorded matches of the `game` repository, and every kind of difference is listed with its cause
- [x] No match changes, and the comparison costs nothing outside the tests
- [x] The verdict, go on or stop, is written with its figures
