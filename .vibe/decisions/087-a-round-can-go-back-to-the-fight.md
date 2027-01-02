---
date: 2027-01-01
status: accepted
---
# A round can go back to the fight, and a fighter can have no enemy
**Context:** a fighter made neutral left the other one without an enemy, and `Tick` stopped with an error. The match `probe-side`, recorded on v1.0.0 (game repository), showed that more was missing: a side with only neutral fighters loses the round, and the round goes on when one comes back in time.
**Decision:**
- A fighter with no enemy has no P2 (`Context.P2` nil, `P2Slot` -1). Its triggers read nobody; it turns to the last P2 it had (`Context.P2Backup`). `Context.P2Last` is gone. A change of teamside chooses the P2 of the fighter that acts again at once.
- Until `over.hittime` has passed the decision of a round is taken again at each step. When neither a KO nor the time holds any more, the round goes back to RoundState 2. `roundRecord` keeps the last finish, the winner and the kind of each side's win until the next round, so `Win` or `WinPerfect` can be true during the fight.
- `tag.zss` is loaded for every fighter in every mode. Its `[StateDef -4]` keeps a fighter with no P2 from turning during the fight.

```mermaid
stateDiagram-v2
    Fight: RoundState 2, the fight
    Decided: RoundState 3, the decision is taken again at each step
    Closed: RoundState 3 then 4, nothing changes any more
    [*] --> Fight
    Fight --> Decided: a side has nobody alive, or no time left
    Decided --> Fight: neither holds any more
    Decided --> Closed: over.hittime has passed
    Closed --> [*]
```

**Reason:** it is what v1.0.0 does (system.go:3326-3332, 3488-3625; char.go:5136, 6534-6545; defaultConfig.ini:18), and the 534 frames of `probe-side` are the same.
**Rejected alternatives:** two conditions in the engine on the turn, which matched the recording but came from no rule: the cause was `tag.zss`, not loaded. Keeping the last enemy as the P2, which triggers would read.
**Checked with:** the 628 control fights, where none ends another way; one score changes, Ryo Saeba, whose bomb hits him first: nobody has the first attack then, as in v1.0.0 (char.go:12368-12371, bytecode.go:3321).
**Known limits:** the last P2 is forgotten between rounds, where v1.0.0 keeps it. In a tick of several frames that goes back to the fight, the time is stepped before the fighters act, not after. `demo.zss`, `training.zss` and, in a match of two, `system.zss` are still not loaded.

**Amendment (2027-01-01):** a host can now load `training.zss`: `LoadModeFighterProgramFS` takes the names of the common states files of its mode after `tag.zss`, and `TickConfig.GameMode` gives the name the file reads. The known limit "`training.zss` ... not loaded" is true of the engine's own loaders only.
