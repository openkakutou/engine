---
status: done
---
# TargetState and the Last Refused States

## Description
Three places still choose or refuse a state otherwise than Ikemen GO v1.0.0 (read in the source, not recorded):
- `TargetState` always sends the target into the attacker's own states; v1.0.0 uses the character whose state runs the controller, and the fighter's own only in -2 and -4 (char.go:8516-8521). `target.go`, `sendTarget`.
- A guard whose state 150, 152 or 154 is missing is not entered; v1.0.0 enters it empty (char.go:12585-12593). `get_hit.go:70`.
- A fighter in 5110 without a state 5120 stays there; v1.0.0 changes all the same (char.go:12021). `fighter_turn.go:48`.

## Acceptance Criteria
- [x] A match recorded on Ikemen GO v1.0.0 shows each of the three, and the engine plays the same

## Notes
- Found by the reviews of item 167, which enters the missing states of `p1stateno` and `p2stateno`.
- Done on 2027-01-01: the game's `probe-target`, 1,234 ticks, the same on each. The reviews added six cases to it: a negative state over several files, one whose first part changes the state and continues, a number written twice in one file, a get-up and a landing in another's states, a guard that kills.
