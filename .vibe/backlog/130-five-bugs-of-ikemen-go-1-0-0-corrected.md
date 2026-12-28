---
status: in_progress
depends_on: []
---
# Five bugs of Ikemen GO v1.0.0 corrected, the matches recorded on it still checked

## Description
Roadmap decision `058` (Product Owner, 2026-12-28): the five bugs found with MUGEN 1.1 (`docs/mugen-witness.md`, verdict "a bug of v1.0.0") are corrected now, and the departure from v1.0.0 is written down.
🔒 MUST: no other rule changes.

## Acceptance Criteria
- [ ] Without asking for anything, the engine plays the five corrected rules
- [ ] A host can ask for v1.0.0's five rules; every match recorded on v1.0.0 is checked that way and stays identical
- [ ] Each corrected rule has a match checked against a recording of the nightly 4aa65050, named as such
- [ ] The departures are listed in one place of the documentation, with their source lines
