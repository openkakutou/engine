---
status: todo
depends_on: [145]
---
# The dizzy and guard points against a recorded match

## Description
The dizziness, the broken guard, their points and their controllers are done (decision 074), and recorded matches of the game show both on Ikemen GO v1.0.0 (`brakk-hugs`, `brakk-guard`). Those matches are played with the points off, which is Ikemen GO's default: a character makes the other dizzy itself.

What is left is a match recorded with the points on (`Config.Dizzy` and `Config.GuardBreak` of Ikemen GO), which checks what each hit and each guard takes. Until then the points follow the source alone.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A match recorded in the real program with both options on is the same tick for tick, dizzy and guard points included
