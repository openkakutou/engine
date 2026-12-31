---
status: todo
depends_on: [144]
---
# The copies of the fighters are replaced by a direct reading

## Description
In Ikemen GO v1.0.0 a character is a pointer: another reads it and changes it where it stands. Here each fighter holds copies of the others (`evaluator.Opponent`, 96 lines of fields, 3 KB each), which some forty places make or refresh. A field, or a moment of the tick, that one of them forgets is a defect. Known members of the family:

- fields a copy lost: `TestSnapshot_CarriesWhatTheTriggersOfAnotherFighterRead` was written after `root,NumTarget` and others read 0;
- moments: what `AngleDraw`, `Offset` and `Trans` left on a fighter whose turn is to come (v2.141.0); `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` exist only to correct copies;
- writes: a controller with a `redirectid` waits for the end of the turn (decision 075), a target is lent then given back (`lentTarget`), a variable written in another goes through `VarOps`.

After the comparison of item 144, in this order, each step leaving every match as it was:

1. The fighter in its turn runs in place: `tickFighter` takes its runtime by pointer. The match handed to `Tick` still stays as it was: it is copied once, at the start.
2. What v1.0.0 does to everyone before anyone acts (`actionPrepare`) is done for real, on everyone: `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` go.
3. The redirections read the real fighters.
4. `Opponent`, `Snapshot` and `fillContext` go, with the tests that keep them aligned.

## Acceptance Criteria
- [ ] No reference match of `samematch` and no recorded match of the `game` repository changes, or the change is proven closer to v1.0.0
- [ ] `evaluator.Opponent` no longer exists
- [ ] A tick costs no more than before, by the check of item 144 and as `docs/tick-cost.md` says
- [ ] A new `Context` field is read on another fighter without any other line of code
