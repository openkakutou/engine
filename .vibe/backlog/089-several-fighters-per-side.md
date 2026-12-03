---
status: in_progress
depends_on: [035, 036]
---
# Several fighters per side: Simul, Turns and Tag

## Description
Roadmap decision `050`: team play needs a match with more than one fighter per side. Follow Ikemen GO at the reference commit (`src/` of `~/.cache/ikemen-go-ref`): team side and team mode per side, fighters entering in Turns after a KO with Ikemen GO's life and power carry-over, Tag switching, and what characters written for Ikemen GO use for it: the team triggers (`NumPartner`, `TeamMode`, `TeamSide`, `Partner` redirection and the like) and controllers (`TagIn`, `TagOut` and the like). List the exact set from Ikemen GO's source first and cite it by file:line.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO as the reference (roadmap decision `038`).

## Acceptance Criteria
- [ ] A 2v2 Simul match and a Tag match run with both teams' fighters stepping every tick
- [ ] Turns brings the next fighter in after a KO, with life and power carried as Ikemen GO does
- [ ] Every team trigger and controller Ikemen GO provides evaluates or runs, each with a test grounded in Ikemen GO's source
- [ ] The differential run (item 036) covers one Simul and one Tag sequence with no divergence

## Notes
Ratio is dropped (2026-12-03): Ikemen GO has no Ratio team mode at the reference commit (`src/system.go:208-216`), so there is nothing to verify it against (decision 037).

Ordered after roadmap decision `049`'s first four tiers. Consumers: `game` items 083-085.
