---
status: in_progress
depends_on: []
---
# The differences with Ikemen GO that random inputs still show

## Description
The same random inputs are played in the real program and in the engine and compared frame by frame (decision 046). Seven of ten seeds of Kung Fu Man against himself are identical end to end, three are committed as traces. Left, with the recordings and `rec.sh` in ~/.cache/kakutou-fidelity/engine-seeds:
- seed 21, frame 1056: P2 at 45 against 46 while P1 is held at the screen's edge: the camera of the differential run eases faster in that tick;
- seed 31, frame 753: a jump attack after a hit pause, animation element 1 against 2;
- seed 33, frame 863: two attacking fighters at distance 32, which Ikemen GO pushes 7.5 apart each;
- Sagat (CVS2) against Kung Fu Man, frame 632: Kung Fu Man guards a projectile in Ikemen GO, the engine's does not reach him (1.6 units);
- not seen in a recording: an attacking helper acts before an idle player in Ikemen GO, after every player here.
- other characters against Kung Fu Man, first difference after decision 054 (about 1,310 frames each): Aino and Kira are identical end to end; Akane 1028 (`fvar(38)` of its AI reads P2's distance 151 against 150 while P2 is held at the screen's edge); Dark Phoenix 844 (in the KO slow motion); C18 903 and Aino 2 1078, both the corner push of the attacker (`checkCornerPush`, char.go:9982-10070, not simulated: the HitDef's `*.cornerpush.veloff` is read and unused); recordings in ~/.cache/kakutou-fidelity/engine-seeds/p117-full, scripts in p117;
- the computer's cheated command is drawn as Ikemen GO does but was not compared with the real program (two CPUs, draws per tick); not simulated: the commands' buffering during a Pause or SuperPause (`pausebuf`); a `RoundEnd` read through a redirection;
- in a team match whose intros are skipped, Ikemen GO waits for another button before the round call (its fight starts at tick 211, the engine's at 180 in the recorded match).
Kung Fu Man in ZSS has not been played this way.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each one is fixed, or its cause is named with its line in Ikemen GO
- [ ] Twenty seeds, a third of them with other characters of the collection, are recorded; how many are identical end to end is given
