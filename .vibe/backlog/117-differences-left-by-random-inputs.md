---
status: in_progress
depends_on: []
---
# The differences with Ikemen GO that random inputs still show

## Description
The same random inputs are played in the real program and in the engine and compared frame by frame (decision 046). Seven of ten seeds of Kung Fu Man against himself are identical end to end, three are committed as traces. Left, with the recordings and `rec.sh` in ~/.cache/kakutou-fidelity/engine-seeds:
- seeds 21, 31 and 33: identical end to end now (recordings in ~/.cache/kakutou-fidelity/engine-seeds), as are seeds 22 to 23 and 34 to 36 and `m-kfmr`; decision 055;
- Sagat (CVS2) against Kung Fu Man, frame 632: Kung Fu Man guards a projectile in Ikemen GO, the engine's does not reach him by 1.64 units (its Clsn1's left edge 131.94 against the 130.3 of his highest hurt boxes); the real program's projectile position is not read, not found (decision 055);
- not seen in a recording: an attacking helper acts before an idle player in Ikemen GO, after every player here.
- other characters against Kung Fu Man (about 1,310 frames each): Aino, Kira, C18 (corner push, decision 055), Akane (`Width` push box, decision 055) and Aino 2 (corner push, power after the round end) are identical end to end; Dark Phoenix is identical over the 985 frames the real program dumped (life window, power and over_ko of the round end, decision 055);
- the computer's cheated command is drawn as Ikemen GO does but was not compared with the real program (two CPUs, draws per tick); not simulated: the commands' buffering during a Pause or SuperPause (`pausebuf`, needs `endcmdbuftime`); a `RoundEnd` read through a redirection; two computers of the real program not recorded, its AI's keys not being given to the engine (decision 055);
- in a team match whose intros are skipped, Ikemen GO waits for another button before the round call (its fight starts at tick 211, the engine's at 180 in the recorded match).
Kung Fu Man in ZSS has not been played this way.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each one is fixed, or its cause is named with its line in Ikemen GO
- [ ] Twenty seeds, a third of them with other characters of the collection, are recorded; how many are identical end to end is given
