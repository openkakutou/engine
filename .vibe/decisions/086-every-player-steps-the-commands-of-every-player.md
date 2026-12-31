---
date: 2026-12-31
status: accepted
---
# Every player steps the commands of every player
**Context:** a player held by a MUGEN character runs its states, which name the commands of that character. The engine only stepped a fighter's own list, so a name it does not define never read true (known limit of decision 085).
**Decision:** each player, and each helper with `keyctrl`, steps the list of every player present with its own keys, from one input buffer (`FighterRuntime.OtherInputs`, `Context.OtherCommands`). `Context.CommandReads` is the one place that picks the list. A MUGEN reader looks the name up in the list of the owner of its states, and reads the command of that place in the list of the owner of the fighter's states. An Ikemen GO reader, and `recovery`, read the fighter's own list. Inside a `cond` read through a redirection, the reader is the fighter read.

```mermaid
flowchart LR
    K[keys of the held player] --> B[its input buffer]
    B --> O[its own list]
    B --> H[the list of the one that holds it]
    H --> M["command = hold_x in the holder's MUGEN states"]
    O --> R["recovery, or Ikemen GO states"]
```

**Reason:** it is what v1.0.0 does (char.go:12524-12535, 13306-13312; bytecode.go:2194-2212). A sequence begun before the throw, a buffered command and a charge must be there when the throw begins.
**Cost:** measured with both sides pressing keys all the time, a tick takes 0.03 ms more for Kung Fu Man (0.13 to 0.16), 0.07 for Ash (1.14 to 1.20) and 0.18 for Felicia (2.48 to 2.66). It asks for 5 KB instead of 2.7 in a duel of Kung Fu Man, and 27 KB instead of 7 with four fighters. The lists of a player that touches nothing allocate nothing.
**Rejected alternatives:** a list stepped only while its owner holds someone (it loses what was begun before); replaying the last keys at the throw (a cache to keep right); stepping only the lists of MUGEN characters (it saves nothing on usual characters, and one of an Ikemen GO character can be read through a redirection).
**Known limit:** `selfcommand` still reads the fighter's own list (item 151).
