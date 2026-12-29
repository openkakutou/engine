---
status: todo
depends_on: []
---
# How the sound of a move plays: volume, speed, loop, side

## Description
`PlaySnd` reports only which sound plays and on which channel (`statemachine.go`, `applyPlaySnd`, and `evaluator.SoundEvent`). Its other parameters are read by Ikemen GO v1.0.0 (`playSnd.Run`, bytecode.go:5103-5183; `playSound`, char.go:6398-6488) and ignored here, so a sound asked for quieter, slower, looping or on one side plays as it is in the file.

Files of the user's collection that write a line of that name, counted on 2026-12-29 (`.cns` and `.st` files; `volume` and `pan` can belong to another controller or to a section): `volume` 1136, `volumescale` 309, `loop` 280, `pan` 269, `freqmul` 158, `abspan` 84. `SndPan`, of item 135, moves a sound that already plays: 90 folders; it needs the side first.

What Ikemen GO v1.0.0 does, read in its source:
- **Volume:** 100, plus `volume` x 25/128, or `volumescale`; then the character's own `[Data] volume` for its sounds, 256/100 for the common ones. For a character without an Ikemen version, `loop` without `volumescale` puts it back to 100.
- **Speed:** `freqmul`, held to 0.01-5.
- **Loop:** `loop`, `loopcount`, `loopstart`, `loopend`, `startposition`.
- **Side:** `pan` from the place of the fighter on the screen, followed at each moment, `abspan` from the middle; the side's strength is the option `PanningRange`, 30 by default (sound.go:930-965). So a sound without `pan` also leans to the side of its fighter.
- **Stop:** `stopongethit` (on by itself on channel 0), `stoponchangestate`; `priority` between sounds of a channel.
- `ModifySnd` and `SndPan` change a sound that plays.

## Acceptance Criteria
- [x] The event carries each parameter as Ikemen GO v1.0.0 computes it, with a test for each
- [ ] The game plays them in both builds (native and web)
- [ ] `SndPan` moves the sound that plays on its channel
- [ ] A move of one of our characters (item 053) uses each, and the sound of its match is compared with the one Ikemen GO v1.0.0 puts out
