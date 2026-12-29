---
date: 2026-12-29
status: accepted
---
# The round is the core of the engine, the match a layer above it

**Context:** the Product Owner wants an engine that is very core, open for extension and closed to modification, and asked whether it should stop at one round. Read in the code on 2026-12-29, the rounds won and drawn of a match are counted three times: in `RoundRunner` (`wins`, `draws`, `MaxDraws`), in `TeamRunner` (the same fields again) and in `game` (`Match.Progress`, a `round.Progress` neither runner uses). The review of 2.126.0 found two of them apart: after Reset Positions in a second drawn round, the game counted 1-1 and the fighters read 0-0.

**Decision:** three layers, each knowing only the one under it.

```mermaid
flowchart TD
    game["game: modes, menus, runs of fights, points kept<br/>reads the mode's file"]
    matchlayer["match layer: RoundRunner, TeamRunner<br/>the next round, rounds won and drawn, what passes from a round to the next"]
    core["core: Tick, TickTeams<br/>one round: moves, hits, life, clock, KO"]
    game -->|"neutral settings (rounds to win, MaxDraws...)"| matchlayer
    matchlayer -->|"steps it, and gives the fighters what their triggers read of the match"| core
    matchlayer -->|"the state of the match, to read"| game
```

The diagram shows who gives what to whom: settings go down, the state of the match comes up.

- The core plays a round. It counts no round and holds no rule of the match: what the triggers read of it (`RoundNo`, `RoundsWon`, `MatchOver`, `DrawGame`...) is given to it.
- The match layer stays in this repository and holds the only count of the rounds won and drawn, on `round.Progress`, shared by the two runners. A host reads it and keeps none.
- No layer of the engine knows a game mode (`CLAUDE.md`, "No mode in the engine").

**Reason:** the scripts of the characters read the match, and what passes from a round to the next (power, some variables, the next Turns member and its life) is Ikemen GO's rule in every mode: left to the hosts, each would write it again, and the reference matches of several rounds, which run without the game, could not be played.

**Rejected alternatives:**
- An engine of one round only, the match in `game`: the reason above.
- Keeping the counts as they are: they already parted once, and only that case was corrected.
