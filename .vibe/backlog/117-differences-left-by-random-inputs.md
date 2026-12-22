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
- other characters against Kung Fu Man, first difference after decision 049 (about 1,310 frames each): Akane 831, C18 803, Aino 629, Aino 2 628 (the draws of random numbers have drifted: the `random` of Explod, ModifyExplod and GameMakeAnim is not read), Kira 602, Dark Phoenix 335; recordings in ~/.cache/kakutou-fidelity/engine-seeds/p117-full, scripts in p117;
- in a team match whose intros are skipped, Ikemen GO waits for another button before the round call (its fight starts at tick 211, the engine's at 180 in the recorded match).
Kung Fu Man in ZSS has not been played this way.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each one is fixed, or its cause is named with its line in Ikemen GO
- [ ] Twenty seeds, a third of them with other characters of the collection, are recorded; how many are identical end to end is given
