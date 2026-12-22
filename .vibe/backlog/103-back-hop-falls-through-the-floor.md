---
status: todo
depends_on: []
---
# A back hop can fall through the floor for ever

## Description
In a match of two computer players, a fighter that hops back (state 105) can go on falling below the floor until the round's time is over, without control: its position reaches y 20000 and more, its state's time several thousand ticks, and the round never ends (the winner's poses wait for it). `common1.cns` leaves state 105 on `Vel Y > 0` and `Pos Y >= 0`; the engine's own landing leaves state 105 out (`land`, `tick.go`).
Measured on 2026-12-22 with a throwaway test of the game (each character of the `ikemen-quick-versus` collection against Kung Fu Man, both played by the computer at level 8, seed 1234, 7200 ticks): with engine v2.84.2, 5 characters of 628 end there (both Cloud, SolBadguy, `Misc/Kung Fu Man`; two more in 131 and 133); with item 093, `Misc/Kung Fu Man`, Luffy and two NeoChunLi. The cause is not identified.
A second group stands still for the rest of the match in an opponent's custom state (802 to 853, 1415, 1532): Kira, Joker, Dee Jay, and with v2.84.2 also Ken, Pikachu, Kirby, Chopper, Robin, Shantotto. Item 093 freed most of them; the three left are to be looked at too.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The cause of the endless fall is found and fixed, with a test that fails without the fix
- [ ] None of the characters above is still in state 105 below the floor at the end of the same match
- [ ] Each of the three characters left in a custom state is explained: an engine defect, fixed or with its own item, or the character's own
