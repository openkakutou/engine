---
date: 2026-12-01
status: accepted
---
# Ikemen GO reference traces come from a replay file and its debug dump

**Context:** Backlog item 036 compares the engine with Ikemen GO frame by frame. It first had to show that Ikemen GO can be driven by recorded inputs with a fixed random seed, and that its state can be read every frame.

**Decision:**
- **Driving Ikemen GO:** an unmodified Ikemen GO nightly is driven by a `.replay` file the engine's own tooling writes. The file holds a sync marker with the seed, then the inputs of every controller for each frame. A module in `external/mods` opens the file with `enterReplay`, and the quick match runs with `-loadmotif` so that the module loads first.
- **Reading its state:** `-debugdump` calls the module's `__ikemen_debug_dump` after every match frame and prints one JSON line per frame. The traces are recorded locally in Docker, under Xvfb with software OpenGL, and committed.
- **Comparing in CI:** CI replays the same input script through the engine, using the round clock the way a match does, and compares each frame with the trace. A match fails when its count of frames identical to Ikemen GO drops below the figure recorded for it.

**Reason:**
- Both mechanisms ship with Ikemen GO: the replay reader is in netplay.go, and the debug dump in system.go, inside runMatch.
- A spike gave byte-identical traces over two runs, so no patch to Ikemen GO is needed.
- CI needs no Ikemen GO, no GPU and no Docker.

**Rejected alternatives:**
- *Pressing keys with xdotool in real time*: this is not frame-exact.
- *Patching Ikemen GO to read inputs and dump state*: the reference would then no longer be the released build.
- *Hand-checked reference traces*: this was the fallback in case the replay approach proved infeasible, and it is not needed.
- *Running Ikemen GO in CI*: it needs a display and a long download on every run, and the comparison would change whenever nightly moves.
