---
status: todo
depends_on: []
---
# Dizzy: DizzySet, dizzy points and the state

## Description
The engine has no dizzy at all (found by item 096, decision 060): the `Dizzy` trigger reads false, and the controllers and parameters of Ikemen GO's dizzy are refused or ignored (`dizzy`, `dizzypoints`, `dizzypointsmax`, `DizzySet`). To follow Ikemen GO (commit 54d4148a):
- the flag `SCF_dizzy`, set by `DizzySet` (bytecode.go:12885-12900) and cleared by dizzy points running out or by the character's own states, read by `Dizzy` (bytecode.go:3727-3728);
- the dizzy points a hit adds (`hd.dizzypoints`, by default `lifetodizzypointsmul` times the damage, char.go:1020-1034, 11980-11985, none while dizzy or under `nodizzypointsdamage`), their maximum and recovery, and `TargetLifeAdd`'s `dizzy` parameter (char.go:8672, 8700);
- what reads the flag: `receivedDmg` and `receivedHits` are not reset on leaving the hit state while dizzy (char.go:12647-12679), the guard check (char.go:5752), and Ikemen GO's `data/dizzy.zss`.
Counted (round 12, read only, `~/workspace/ikemen-quick-versus/chars`, 473 characters; `~/retrogaming/Ikemen/Characters` holds archives and could not be read): 0 use `DizzySet`, `dizzypoints`, `dizzypointsmax` or `lifetodizzypointsmul`, and 0 use the `Dizzy` trigger. The word is in 150 characters' files, always as a character's name (Guilty Gear's Dizzy in `name = "Dizzy"` tests), a state label or an animation comment. So nothing in the collection needs it; it stays for a character that uses it.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `DizzySet`, the dizzy points and the `Dizzy` trigger follow Ikemen GO, each with a test citing its line
- [ ] A dizzy fighter keeps its received damage and hits through the recovery, pinned by an end-to-end scenario through `Tick`
- [ ] A recorded match in the real program shows a fighter becoming dizzy
