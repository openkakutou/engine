---
status: done
depends_on: [147]
---
# When noaicheat and a pause hold back the command the computer is given

## Description
In Ikemen GO v1.0.0 the command the computer is given (`cpucmd`) is set in `commandUpdate`, for one a pause holds too (char.go:13296-13315), and `noaicheat` is read when the `command` trigger is (`Char.command`, char.go:5344-5376): after `actionPrepare` has cleared the flags, so only one asserted earlier in the same tick counts. Here the command is written in the active ones as the commands are stepped (`stepCommands`, `stepHelperCommands`, tick.go), so the `noaicheat` of the tick before decides, and a held helper is given none. Read in the source on 2026-12-31, not seen in a match.

## Acceptance Criteria
- [x] A `noaicheat` asserted before the trigger in the same tick stops the command; one asserted in the tick before alone does not
- [x] A helper held by a pause has the command for the others that read it
- [x] Every match that changes is proven closer to v1.0.0

## Notes
Found while explaining the fight of Kyo XIII, the only one of the 628 that item 146 changed.
- Done on 2026-12-31 (decision 082). The 628 fights are the same, and so is every recorded match. What the review found besides is item 154.
