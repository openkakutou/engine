---
status: todo
---
# Release propagation to consumers

## Description
The module path half is done: roadmap decision `048` moved `go.mod` to `github.com/openkakutou/engine/v2` (engine v2.23.0), and `game/native/go.mod` pins a tag (`engine/v2 v2.77.15` on 2026-11-28). What is left is the documented propagation, as `character`, `sff` and `fnt` do (roadmap decisions `016` and `025`): add a "Release propagation" section to this repo's `CLAUDE.md`, marked `<!-- keep -->`, naming each consumer (`game/native/go.mod`, through its Docker scripts; `core.wasm` carries the engine to the web, so no separate web pin remains) and how to bump it, then run the consumer's tests, commit and push, or stop and flag on red.

## Acceptance Criteria
- [x] `go get github.com/openkakutou/engine/v2@vX.Y.Z` works for a tagged release
- [x] `game/native` depends on the engine through a tag, not a commit pseudo-version, with green tests and smoke run
- [ ] `CLAUDE.md` documents the propagation steps for every consumer, so the next release reaches `game` in the same session

## Notes
Raised while bumping `game` to engine v2.10.0 (2026-11-18). This is a breaking change for import paths only, so the release that carries it says so in its changelog.
