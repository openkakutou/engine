# The home side: what to give in `TickConfig.HomeSide`

`IsHomeTeam` is true for the side `sys.home` names (`bytecode.go:3428-3429`). `TickConfig.HomeSide` is that number: 0
for P1's side, 1 for P2's. Characters read it, some to know that they are played by the computer: Haohmaru (CVS)
sets its AI flag on `IsHomeTeam && RoundState = 0 && Pos X > 0` (`cvshaohmaru.cns:12244-12246`), which only a P2 at
home satisfies. The zero value is P1, so **a host gives 1 in most modes**.

`sys.home` is 0 when Ikemen GO starts (`system.go:130`). Its menus call `main.f_default()` before every mode, whose
`setHomeTeam(2)` makes it 1 (`main.lua:2145`; the argument is the team's number, one more than the side), and some
modes then call `setHomeTeam(1)`:

| Mode | `HomeSide` | `main.lua` |
|---|---|---|
| arcade, team co-op, survival, survival co-op, time attack, bonus, free battle, random test, netplay team co-op and survival co-op, demo | 1 | 2145 |
| versus and challenger | 0 | 2703 |
| versus co-op | 0 | 2728 |
| training | 0 | 2668 |
| watch | 0 | 2753 |
| netplay versus | 0 | 2403 |
| a match from the command line (`-p1 -p2`) with `-loadmotif` | 1 | 1025-1027 |
| a match from the command line without it | 0 | 1025 |

The differential recordings are command line matches with `-loadmotif` (`differential/record/record.sh`): the
harness gives 1.
