---
status: done
depends_on: []
---
# The tags of a dialogue

## Description
The engine played a character's `Dialogue` for its length only: `<map=…>`, `<state=…>` and `<anim=…>` did nothing, `<displayname=…>` and `<name=…>` were dropped from the text, and a host could not tell what to show. Sonic and Aggar of the user's SEGA vs CAPCOM collection use `map`, `wait`, `p1name` and `displayname`.
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056): `motif.go:3942-4990`.

## Acceptance Criteria
- [x] The tags act on the tick v1.0.0 makes them act: `drill-dialogue` (900 ticks) and `drill-dialogue-skip` (760) are identical
- [x] A host reads the texts, who talks, the players spoken of and the tags reached
- [x] Every recorded match stays as it was
