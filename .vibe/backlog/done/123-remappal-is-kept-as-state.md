---
status: done
---
# RemapPal is kept as state

## Description
`RemapPal` is only an event (`statemachine/events.go`), with nothing that says which remaps are in force at a tick; the game draws no fighter with one. 123 of the 473 character folders of the real collection write it: Dark Phoenix stays green instead of red (game item 156).
Ikemen GO keeps a table in the character's PalFX (`remapPal`, `forceRemapPal`, char.go:9606-9740; `remapPal.Run`, bytecode.go:12060; `loadPalettes`, char.go:4744-4914; `getPalfx` for the helpers that share it; `Explod` and `Helper` remappal; the reset at a new round, system.go:2572).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] A host reads, for a fighter and a helper, the remaps in force at the tick, in palette numbers, in the order and with the clearing rules of Ikemen GO (source -1, dest -1, both, an invalid number)
- [x] redirectid, a helper that shares its parent's colours, an explod made while a remap is in force, a new round: each as in Ikemen GO, each with a test citing its line
- [x] What depends on the sheet (a palette that does not exist, another colour count) is left to the host and written in the docs

## Result (2026-12-23)
v2.98.0, decision 056, docs/palremap.md for the hosts. The 628 matches of the collection play exactly as with v2.97.0. The first version evaluated a RemapPal twice and moved the random sequence of one match (Saibamen draws its colour): the 628 matches showed it. Same round: the parameters of an event controller are evaluated in the order of their names, no longer in a map's. Not done: ModifyExplod's and a projectile's remappal, a redirectid that names a helper, the DrawPal triggers.
