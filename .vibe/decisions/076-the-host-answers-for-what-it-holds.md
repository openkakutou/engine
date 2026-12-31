---
date: 2026-12-31
status: accepted
---
# The host answers for what it holds

**Context:** the last triggers of Ikemen GO v1.0.0 the engine did not know read things it knows nothing of: the music, the sounds that play, the lifebar's times, the demo, the sprites and their palettes, the shake and the zoom of the screen. An unknown trigger stops the match. The engine must not learn what a menu or a lifebar is (decision 073).

**Decision:** the engine knows the names and asks the host, by three neutral ways.

```mermaid
flowchart LR
  C[Character's code] -->|"BGMVar, SoundVar,<br/>GameVar, FightScreenVar…"| H["MatchInfo.Host<br/>(HostReads: a trigger, a variable, a value)"]
  C -->|"SpriteVar, DrawPal"| S["FighterProgram.Sheet<br/>(SpriteSheet: the sprite file)"]
  C -->|"EnvShakeVar, ZoomVar"| Z["MatchInfo.Shake, MatchInfo.Zoom<br/>(numbers the controllers write at once)"]
  H --> G[game]
  S --> G
  Z --> G
```

The diagram shows who asks whom: the engine never imports the game, which fills the interfaces it chooses to.

- A host that gives nothing answers 0 and empty texts: a character that asks plays on.
- The shake and the zoom are shared numbers and not questions, since `EnvShake` and `Zoom` change what the next controller reads in the same tick, and the host runs them after it.

**Reason:** the match `probe-triggers` of the `game` repository, recorded on Ikemen GO v1.0.0, is identical tick by tick (1,307 ticks, about 170 values read).

**Rejected alternatives:**
- A field of `MatchInfo` for each value: the engine would carry the vocabulary of the menus and of the lifebar in its types, and the host would fill all of it every tick for triggers almost nobody writes.
