---
status: in_progress
depends_on: [144]
---
# The copies of the fighters are replaced by a direct reading

## Description
In Ikemen GO v1.0.0 a character is a pointer: another reads it and changes it where it stands. Here each fighter holds copies of the others (`evaluator.Opponent`, 96 lines of fields, 3 KB each), which some forty places make or refresh. A field, or a moment of the tick, that one of them forgets is a defect. Known members of the family:

- fields a copy lost: `TestSnapshot_CarriesWhatTheTriggersOfAnotherFighterRead` was written after `root,NumTarget` and others read 0;
- moments: what `AngleDraw`, `Offset` and `Trans` left on a fighter whose turn is to come (v2.141.0); `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` exist only to correct copies;
- writes: a controller with a `redirectid` waits for the end of the turn (decision 075), a target is lent then given back (`lentTarget`), a variable written in another goes through `VarOps`.

After the comparison of item 144, in this order, each step leaving every match as it was (steps 1 to 3 done on 2026-12-31: the comparison then finds no difference in 11.8 million readings):

1. The fighter in its turn runs in place: `tickFighter` takes its runtime by pointer. The match handed to `Tick` still stays as it was: it is copied once, at the start.
2. What v1.0.0 does to everyone before anyone acts (`actionPrepare`) is done for real, on everyone: `prepared`, `givenFlags`, `flagsKept` and `showBeforeTurn` go.
3. The variables written in another fighter and the projectiles a helper throws for its root reach the real fighter at once, as in v1.0.0 (bc.go:2402-2405, char.go:7556-7568), and `VarOps` goes: the comparison of item 144 shows that a direct reading is wrong without it (decision 078).
4. The triggers read the real fighters, those that read a field straight in the copy still reading it straight: with the reader's marks they would cost twice as much (`docs/tick-cost.md`). The comparison built with `-tags comparereadings` must find no difference just before, and goes with the copies.
5. `Opponent`, `Snapshot` and `fillContext` go, with the tests that keep them aligned.

## Acceptance Criteria
- [ ] No reference match of `samematch` and no recorded match of the `game` repository changes, or the change is proven closer to v1.0.0
- [ ] `evaluator.Opponent` and `VarOps` no longer exist, nor the comparison of item 144
- [ ] A tick costs no more than before, by the check of item 144 and as `docs/tick-cost.md` says
- [ ] A new `Context` field is read on another fighter without any other line of code
