---
date: 2026-12-25
status: accepted
---
# An expression is compiled once into functions
**Context:** in the web game one tick cost 4 to 5 ms of CPU for Android 18 (C18) against herself and 11 ms for Ash against Ash, most of it in package `evaluator`. A frame has 16 ms for everything.

## What was measured
On the computer against itself (`cmd/matchcost`, `docs/tick-cost.md`), before the change:

- C18 runs 1,190 expressions a tick and goes through 7,980 nodes of their trees. One line is 16 % of them: `!NumPartner || NumPartner && (sysvar(4) != [8,9]) && (sysvar(4) != 12) && (StateNo != [1251109,1251114])`, about 20 nodes, decided by the first.
- A node cost about 350 ns in WebAssembly: the tree held values behind an interface, copied at each step, and each trigger, function and operator was found by comparing its name.
- Ash allocated 600 KB a tick, a third of it for the queue of its ModifyExplod: collecting them was a quarter of its tick, more than its triggers.

## Decision
`Parse` still builds the tree, which the load checks read. It then compiles it (`evaluator/compile.go`) into Go functions, one inside the other, and `Eval` and `EvalMut` call the outermost. There is no other evaluator.

```mermaid
flowchart TD
    text["text of a trigger<br/>statetype != A && var(3) = 1"] -->|"lex, parse (once, at load)"| tree["tree of nodes<br/>(ast.go)"]
    tree -->|"checks of the load"| refusal["what Ikemen GO refuses,<br/>unknown triggers"]
    tree -->|"compile (once): names, operators,<br/>constant indexes looked up,<br/>constants computed"| kind{"can it fail, draw a random<br/>number or assign?"}
    kind -->|no| read["read function<br/>Context → Value"]
    kind -->|yes| run["run function<br/>Context → Value, error"]
    read --> eval["EvalMut, every tick"]
    run --> eval
    eval --> value["Value"]
    kind -.->|"an operand of && or ||<br/>that only reads"| skip["skipped when the<br/>other one decides"]
    skip -.-> eval
```

1. **Two kinds of function.** A *read* function cannot fail, draws nothing and writes nothing. A *run* function may. Ikemen GO evaluates both operands of a CNS `&&` and `||` and the three arguments of `IfElse` (compiler.go:6042-6090, 1852-1886). Leaving out one that only reads cannot be told from evaluating it, so it is left out; one that runs is evaluated in its place, so Random draws, assignments and errors stay where they were.
2. **Errors stay at their place.** An unknown trigger, a wrong number of arguments or a string alone compiles into a function that fails: the run fails when it gets there, not at load.
3. **Constants** are computed when the expression is compiled. A trigger line that is always true (`trigger1 = 1`) is left out of its group (`statemachine.compileLines`).
4. **An int of the Context** (`StateNo`, `Time`, `var(5)`...) is known by its offset (`evaluator/field.go`), so `var(5) = 1` is one call and not three. In WebAssembly a call costs about 30 ns, what it does almost nothing.
5. **A redirection** reads the snapshot itself for those ints, `fvar(n)`, a state type and NumHelper; any other trigger still reads a Context filled from the snapshot. The functions that find the fighter return a pointer, not a copy of 1.5 KB.

Around the evaluator, for the same matches:

- The states of a turn run on one Context, `turnCtx`, never copied in and out (`statemachine.RunCompiledInPlace`). This replaces, for the engine, the two copies per run of decision 041; `RunCompiled`, `RunStateWith` and `ApplyController` keep them, and leave the caller's Context as it was when they fail.
- A command that has not begun costs one look at its first step; a tick on which no key has moved for a while skips the commands.
- The queues of Explod and ModifyExplod keep their arrays from tick to tick, and hold what is needed of the opponent (`Placement`), not its whole snapshot.

## Alternatives
Measured on `var(59) != 0 && roundstate = 2` in WebAssembly under Node, best of 40 runs: functions 198 ns, a tree walked by a switch on a number 183 ns, a stack machine as Ikemen GO's bytecode 205 to 245 ns, one function that reads and compares 83 ns. The form of the dispatch does not matter; the number of steps does. Functions need the least code and keep each trigger next to its Ikemen GO reference.

## Consequences
- The compiler cannot see what a function value does with its argument and would put every Context on the heap. `noEscape` hides it: a compiled function must only pass the Context down, never keep it, neither past its return nor in anything on the heap (a closure that is kept, a package variable).
- A new trigger is a case of `fighterTrigger` (or of `compileFighterCall` with arguments) that returns its function. One that may fail, draw or write must be `running`, not `reading`; `TestExpression_Reader_OnlyForWhatCannotFailDrawOrWrite` is where to add it.
- A field that `opponentFields` lists must mean the same in `Opponent` and in `Context`: `TestRedirect_ReadFromTheSnapshot_IsTheSameAsThroughItsContext` reads both.
- `evaluator.ExplodSpawn.P2` is a `Placement`, no longer an `Opponent`.

## Proof
See `docs/tick-cost.md` for how. RESULTS
