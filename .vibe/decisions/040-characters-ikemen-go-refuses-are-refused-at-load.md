---
date: 2026-12-22
status: accepted
---
# A character Ikemen GO refuses is refused when it loads

**Context:** Ikemen GO compiles every expression of a character when it loads it and refuses the character on the first one it cannot compile. The engine evaluates expressions as they come, so such a character loaded, then stopped the match with an error at the first tick that reached the expression.

**Decision:** Every loader checks the triggers and the `.zss` expressions and returns "Ikemen GO refuses this character: ..." with the state and the expression. It refuses only for causes confirmed by running the Ikemen GO nightly on 2026-12-22: a closing bracket too many, a name with bytes outside ASCII where no name is expected, a call to a function Ikemen GO does not have, an empty trigger. An expression this engine merely fails to parse is not a refusal. `LoadFighterProgramUnrefused` keeps the content readable for the conformance report.

**Reason:** Refusing a character Ikemen GO plays is worse than accepting one it refuses. Reading the source alone gave wrong answers here: of the three characters first thought to be refused, the real program plays two, because the faulty lines sit under headers it skips (character v0.31.0).

**Known limits:** Ikemen GO ignores the error of a trigger read before a lower-numbered one, and the library does not keep the order of the lines, so a faulty `trigger2` or later is dropped instead of refusing the character. Controller parameters are not checked: Etna, which Ikemen GO refuses for `etna_common.cns` line 527, plays here.

**Rejected alternatives:** Refusing whatever this engine cannot parse: seven forms Ikemen GO plays would have been refused, full-width spaces and non-ASCII map names among them.
