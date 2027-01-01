---
date: 2027-01-01
status: accepted
---
# An animation keeps whose it is

**Context:** backlog item 161. The engine kept one boolean, "the animation comes from an opponent", and looked for which one each time it read the animation: the nearest enemy of the moment. With two enemies or more, the animation shown changed when another came nearer. Ikemen GO v1.0.0 keeps two players with the animation, `animPN` and `spritePN` (char.go:4648-4740).

**Decision:** `Context.AnimSource` holds the two players' numbers, 0 for the fighter's own, and is written with the animation, by `Context.ChangeAnim` alone.

```mermaid
flowchart LR
  CA["ChangeAnim<br/>animplayerno, spriteplayerno, readplayerid"] --> S[Context.AnimSource]
  C2["ChangeAnim2<br/>owner of the custom state, own sprites"] --> S
  ST[a state entered, a turn] -->|own| S
  S --> K[Context.AnimCharacter:<br/>animations, constants, sprite file]
  K --> B[boxes and their scale]
  K --> T[triggers: AnimExist, SpriteVar...]
  S --> G[the game: whose frames,<br/>whose sprites]
```

- `AnimCharacter` is what the fighter reads of these players, found once, when the animation is set: characters do not change during a round.
- The frame last drawn (`Context.Drawn`) keeps its own source, as the animation may have changed since.
- The program of an opponent serves the states of a custom state only.

**Rejected alternative:** keeping the boolean and remembering the opponent beside it: it cannot say that the sprites are another player's than the animation's, which `spriteplayerno` allows.

**Known limits:** `DrawPal` reads the fighter's own sprite file whatever the source, where v1.0.0 takes the palette's place in the file shown, then looks for it in the fighter's own list (`shortcut:` in `evaluator/sprite.go`). `DrawScl` gives the ratio of the animation's owner, where v1.0.0 draws at the one of the sprites' owner (item 164).
