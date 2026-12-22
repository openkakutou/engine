---
date: 2026-12-22
status: accepted
---
# Controller handlers update the Context in place, on one shared copy

Replaces point 2 of decision 016 (handlers take and return a `Context` by value); its other points and the registry stand.

**Context:** A character can change state hundreds of times in one tick: Ikemen GO allows 2500 (`MaxLoop`, char.go:6803, 6986) and Felicia's search helper (state 66666 of the `ikemen-quick-versus` collection) reaches it every tick. Each change runs the new state. A `Context` is 6.9 kilobytes (three `Opponent` snapshots of 1.3 kilobytes among its fields) and a state run copied it many times: into `step`, into `stepState`'s working copy, out in `Result`, out in `stateStep`, back into the caller's `*ctx`, and, for every controller that applied, three times through the by-value handler. The profile of Felicia's match (about 90 ms per tick) put 53 % of the time in `followChanges`, mostly `memmove`.

**Decision:**
1. A state run updates the `Context` where it stands. `statemachine.RunStateWith` and `RunStateDuringHitPauseWith` are `StepStateWith` and `StepStateDuringHitPauseWith` on `*ctx`, returning `Effects`, the part of `Result` besides its `Context` (`Result` embeds it, its fields read as before). The root package's `FighterProgram.stepIn` runs a state this way and `followChanges` uses it for every run of the loop; `step` keeps the by-value shape for the callers that need the `Context` from before the run too.
2. A handler takes `*evaluator.Context`, updates it and must not keep the pointer: `ControllerHandler func(ctrl cns.Controller, ctx *evaluator.Context) error`.
3. The pointer a handler receives is always the address of one package variable, `handlerCtx`. This is what the second attempt of decision 016 got wrong: a pointer to the caller's `Context` flowing into the registry's indirect call makes that `Context` leak, one heap allocation per fighter and tick. A package variable is on the heap already. `runState` copies `*ctx` into `handlerCtx` once, runs every controller on it and copies it back once (two copies per state run instead of three per applied controller); `ApplyController` does the same around its one handler and still runs `ChangeState` on the caller's `Context`. Neither calls the other. When a run fails the caller's `*ctx` is left as it was.

**Reason:** The allocation tests that pinned decision 016 (`TestTick_TickConfigAddsNoAllocationBeyondInputRecognition`, the `.zss` and 2v2 ones) pass unchanged: no `Context` moved to the heap. `handlerCtx` is shared mutable state, unsynchronized like the parse caches for the same single-threaded reason; a handler that called `runState` or `ApplyController` would overwrite it, and none does. The exported `ControllerHandler` type changes shape: a handler registered from outside this module must be rewritten, and none exists in the workspace. What still costs most in such a tick is evaluating the triggers: every redirection (`Root,`, `Enemy(...),`) builds a full `Context` for the redirected fighter (`evaluator.redirectedTo`).
