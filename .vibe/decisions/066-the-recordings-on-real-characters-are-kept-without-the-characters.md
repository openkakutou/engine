---
date: 2026-12-27
status: accepted
---
# The recordings on real characters are kept in the repository, without the characters

**Context:** 121 matches had been recorded on Ikemen GO v1.0.0 to find what the engine did otherwise. 15 were in the repository; the others, on characters of the Product Owner's collection, sat in a temporary folder. The Product Owner wants them as reference matches: what the engine plays right today must not be lost (2026-12-27).

**Decision:**
- `testdata/collection` holds 107 of them (14 repeat another one), and one recorded to try the command below: our inputs, the numbers Ikemen GO printed, compressed (2.4 MB), the baseline, and a checksum of each character. None of the characters' files.
- `ikemen-trace check testdata/collection` plays them on a machine that has the collection. A match that cannot be played is counted apart, never with those kept. The 24 that need only the repository's characters are played by `go test`, so by CI.
- A character that is no longer the one recorded is said to have changed. It is not a regression, and the check still fails: the match has to be recorded again to be worth something.
- What the game does and the engine alone does not is written in `match.json`: the number drawn for the stage's music, the camera of the stage. The comparison is the same as for the committed matches, exact but for 0.001 on decimals.

**Reason:** the traces are what cost time and what a temporary folder can lose; the characters are not ours to publish, and are on the machine where the engine is worked on.

**Rejected alternatives:**
- *Commit the characters*: decision roadmap `044` covers the reference fixtures, not a player's collection.
- *One digest a match, as samematch*: small, but it does not say which field differs, nor by how much.
- *Play them all in `go test`*: about a minute and a half more on each run, for something most machines would skip.
- *Play several at once in one process*: the engine keeps working memory shared by all its matches (`readSpawn`), and panics.
