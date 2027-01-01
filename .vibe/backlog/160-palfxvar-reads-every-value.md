---
status: todo
---
# PalFXVar Reads Every Value of a Colour Effect

## Description
Ikemen GO v1.0.0 knows 32 arguments for `PalFXVar` (compiler.go:3077-3147): time, add, mul, color, hue, invertall and invertblend of the fighter, and the same for the background (`bg.`) and everything (`all.`). The engine reads only `bg.time`; the others are an unknown trigger.

## Acceptance Criteria
- [ ] Each argument reads the value v1.0.0 reads, after the sine and the interpolation of `PalFX.refresh` (image.go:280-318)
- [ ] An `AllPalFX` is kept by the match, as `BGPalFX` is

## Notes
None.
