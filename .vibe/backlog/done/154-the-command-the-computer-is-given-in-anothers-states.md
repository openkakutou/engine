---
status: done
depends_on: [149]
---
# The Command the Computer Is Given, Beyond Its Own List

## Description
Three differences with v1.0.0 in which command the computer is given, older than item 149:
1. A name of `data/common.cmd` that the character does not have is drawn (`cheatNames`) and then always thrown away: `cheatKept` looks for its steps in the character's own commands (`firstCommandNamed`). In v1.0.0 the common commands are part of the character's list (compiler.go:8189), so a drawn one of several steps or keys reads true.
2. The draw is among the commands of the owner of the states the player runs (`root.cmd[root.ss.sb.playerNo]`, char.go:13249), here among the fighter's own.
3. v1.0.0 keeps an index, not a name (`cpucmd`), and a MUGEN character that reads the command of another one looks for the name in its own list (`OC_command`, bytecode.go:2194-2212, but for `recovery`): it reads the command at the same place of the other's list. Here the name is compared. The recognized commands have the same difference.

`cheatNames` also builds its list again at each draw that gives a command, though it never changes in a match.

## Acceptance Criteria
- [x] A computer whose character has no `recovery` command of its own can be given the one of `data/common.cmd`, with a `Tick` test that fails before
- [x] A computer in its opponent's states is given a command of the opponent's list, with a `Tick` test that fails before
- [x] `enemynear, command = "x"` read by a MUGEN character follows v1.0.0's place in the list, for a recognized command and a given one, or a decision says why not
- [x] The names are listed once, when the program of the fighter is built
- [x] The number and the order of the draws do not change

## Notes
Found by the review of items 149 and 150 on 2026-12-31 and read in the source; not seen in a match.
- Done on 2026-12-31 (decision 085). The commands of the `data/common.cmd` that comes with v1.0.0 are blank or of a single key: a player is never given one of them, only a helper; the test of the first criterion uses a `common.cmd` of its own. The third criterion is answered by the known limit of decision 085 and goes on in item 157.
- Of the 628 fights, 6 end otherwise (Supergirl, Steel, Ruby, Elsa, Lee Rekka, Blanka Groove K) and Catherine's differs on the way: in each, at the first tick that differs, Kung Fu Man or its opponent is in the other's states and the index drawn is, or is no longer, that of `recovery`.
