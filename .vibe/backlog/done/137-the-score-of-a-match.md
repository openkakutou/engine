---
status: done
depends_on: []
---
# The score of a match

## Description
`ScoreAdd` is the next controller by use (item 135: 12 folders of the user's collections name it). It is worth nothing alone: the engine parses `score` of a HitDef and the triggers `Score` and `ScoreTotal` without a score behind them, and the game's lifebar draws `[Score]` (`lifebar/view`, `State.Scores`) from numbers nobody fills. Read in Ikemen GO v1.0.0:

- each side has the points of the round (`scorePoints`), put back to 0 when a round starts (`system.go:2469`); those of each round played are kept when it ends (`system.go:4364`); `ScoreTotal` adds a start value, the rounds played and, until the match is over, the round's (`char.go:8902-8915`);
- `ScoreAdd` adds to the side of the one it names, nothing for 0, a stage's character or under `AssertSpecial noscore` (`char.go:8895`), and takes `redirectid` (`bytecode.go:12847`);
- a hit, one of a ReversalDef too, gives `score`'s first value to the attacker, also read by `GetHitVar(score)`, and the second to a player who is hit; a guard gives nothing (`char.go:11448-11465`);
- `TargetScoreAdd` adds to the side of each target that is a player (`char.go:8503-8512`);
- the bonuses (first attack, counter, damage, combo, time and life) are in `data/score.zss`, loaded for every match (`States` of `config.ini`) and on as shipped (`Default.Enable.Score = 1`, `data/common.const:11`): the game's `common/` has the constant and not the file.

## Acceptance Criteria
- [x] `ScoreAdd`, `TargetScoreAdd`, `score` of a HitDef, `GetHitVar(score)`, `Score`, `ScoreTotal` and `noscore` follow the rules above, each with a test citing its line
- [x] The score is in the match's state, so a match played again gives the same
- [x] One of our characters has moves that give points (`kfm-drill10`), and a match recorded on Ikemen GO v1.0.0 compares the score of both sides at each tick
- [x] `score.zss` runs as shipped, and its bonuses are in the recorded comparison
- [x] The game gives the score to the lifebar (`game`'s item 197)
