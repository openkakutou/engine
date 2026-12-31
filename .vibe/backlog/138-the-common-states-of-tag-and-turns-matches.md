---
status: todo
depends_on: [145]
---
# The points and the action messages in Tag and Turns matches

## Description
Ikemen GO v1.0.0 loads the same common states for every match (`defaultConfig.ini`, `[Common] States`: functions, action, demo, dizzy, guardbreak, score, system, tag, training). The engine has one loader for each: `LoadActionFighterProgram` (functions, action, score), `LoadTagFighterProgram` (tag) and `LoadTurnsFighterProgram` (system). So a match with a Tag or a Turns side gives none of the points of `score.zss` (first attack, counters, damage, combos, wins) and shows none of the messages of `action.zss`. The points of a character's own `ScoreAdd` and HitDefs do count there.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified on Ikemen GO v1.0.0 (roadmap decisions 038 and 056).

## Acceptance Criteria
- [ ] A Tag and a Turns match give the points and the messages Ikemen GO v1.0.0 gives, each checked against a match recorded on it
