---
status: in_progress
depends_on: [110]
---
# A character is compiled once, when it loads

## Description
The engine looks up controllers, parameters and expressions by their text at every tick, and each handler decides how to read its parameters, which statemachine/inspect.go repeats for the conformance report (c2e84f1 fixed one gap between them). What Ikemen GO refuses is a separate pass that only sees triggers (decision 040), so Etna plays here. Ikemen GO compiles everything at load. The aim is correctness; no speed gain is claimed.
In steps, each leaving every match the same (item 110): first the controller, its persistence and its triggers resolved at load; then the parameters, one family of controllers at a time, read by one table the match and the conformance report share. Takes over the trigger half of item 012.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] No controller or expression is looked up by its text during a match
- [ ] How a parameter is read is written once
- [ ] A character whose parameter Ikemen GO cannot compile is refused at load (Etna, `etna_common.cns` line 527)
- [ ] Every match of item 110 is the same, or its change is confirmed against Ikemen GO
