---
status: in_progress
depends_on: []
---
# The differences with Ikemen GO that random inputs still show

## Description
The same random inputs are played in the real program and in the engine and compared frame by frame (decisions 046, 055, 057). 32 recordings: 25 identical end to end (15 seeds of Kung Fu Man against himself, two matches of two computers over 1500 frames, Aino, Akane, C18, Kira, Hiryu, Felicia, Morrigan, Rock Lee among them), 2 identical up to the end of the real program's dump (Aino 2, Dark Phoenix). Left:
- Sagat (CVS2), frame 901 of 1520: Kung Fu Man gets up one tick early; the real program draws one random number fewer at ticks 821 and 824;
- Baiken 640: the camera is 0.25 off for one tick, the engine's positions are not float32;
- Blanka 791: her HitOverride (stateno 4000) catches a hit the engine does not give it;
- Demitri 1000 and Sasuke 818: not looked into;
- not done: a computer's helper reads only the commands with a "/" (input.go:2593-2606); ExplodVar and ProjVar(pos x) and an explod's postype without the camera; the ID of the Target controllers; `Rules.AI` is AILevel > 0, not compared with `controller < 0` in every set-up; a match of four with a TargetState has no tick test;
- in a team match whose intros are skipped, Ikemen GO waits for another button before the round call (its fight starts at tick 211, the engine's at 180 in the recorded match).
Kung Fu Man in ZSS has not been played this way.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each one is fixed, or its cause is named with its line in Ikemen GO
- [x] Twenty seeds, a third of them with other characters of the collection, are recorded; how many are identical end to end is given
