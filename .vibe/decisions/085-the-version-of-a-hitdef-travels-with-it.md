---
date: 2026-12-31
status: accepted
---
# The version of a HitDef travels with it, the command given to the computer is an index
**Context:** two answers were worked out too late or too early. The defaults of a `HitDef` that depend on the version (MUGEN or Ikemen GO) were filled as the hit lands, with what the attacker ran then. The command the computer is given was turned into a name as it was drawn.
**Decision:** the version is decided where the controller runs and travels with the `HitDef` (`Context.HitDefIkemen`) and with the projectile. Only the multiplier of the corner push is read when the push is applied. The command given stays the index drawn, and `CommandReads` finds its name in the list the trigger reads.
**Reason:** it is what Ikemen GO v1.0.0 does (`finalizeParams`, char.go:831-1010; `checkCornerPush`, 9718-9789; `cpucmd`, char.go:13250 and 13315; `OC_command`, bytecode.go:2194-2212). The same index names one command for a fighter in its own states, another in the states of a MUGEN character, another for its helper.
**Rejected alternatives:** a name for each list, worked out at the draw: wrong for a fighter thrown between the draw and the read.
**Known limit:** the commands really pressed are read by name in the fighter's own list, also in the states of another character, and a MUGEN character that reads the command of another one through a redirection does so by name too (item 157).
