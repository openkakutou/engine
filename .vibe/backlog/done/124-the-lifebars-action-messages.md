---
status: done
---
# The lifebar's action messages are reported

## Description
Ikemen GO shows "First attack", "Counter hit", "Just defended", "Danger" and others beside the lifebar: data/action.zss runs in the global state -4 and calls the `lifebarAction` controller (bytecode.go:13040-13070). The engine does not know the controller and does not load action.zss, so the game draws none (game item 158, seen on two films).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each message of Ikemen GO's stock action.zss is reported on the tick it appears there, with its side and what the controller gives, on the two filmed matches (Kira and Dark Phoenix against Kung Fu Man)
- [x] A character's or a content's own `lifebarAction` is reported the same way
- [x] The simulation of a match without a host that reads them is unchanged

## Result (2026-12-23)
v2.101.0, decision 058. The host loads the stock functions.zss and action.zss with its fighters (`LoadActionFighterProgramFS`) and reads the `LifebarAction` events. On the two films every message of the real program is reported, on the tick its pictures were fitted at (597 and 849). Not modelled: WinClutch, WinSpecial, WinHyper, Dizzy, GuardBreak, ConsecutiveWins; the loader does not combine with the Tag or Turns one.
