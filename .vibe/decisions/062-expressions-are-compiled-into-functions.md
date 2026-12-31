---
date: 2026-12-25
status: accepted
---
# An expression is compiled once into functions
**Context:** in the web game one tick cost 4 to 5 ms of CPU for Android 18 (C18) against herself and 11 ms for Ash against Ash, most of it in package `evaluator`. A frame has 16 ms for everything. Those figures are of a loaded machine; on a calm one the game holds 60 frames a second, so what is at stake is slower machines and heavier characters.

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
3. **Constants** are computed when the expression is compiled, except `**`: its result depends on the version of the character whose states the fighter runs, so it always reads the Context. A trigger line that is always true (`trigger1 = 1`) is left out of its group (`statemachine.compileLines`).
4. **An int of the Context** (`StateNo`, `Time`, `var(5)`...) is known by a number (`evaluator/field.go`), so `var(5) = 1` is one call and not three. In WebAssembly a call costs about 30 ns, what it does almost nothing.
5. **A redirection** reads the snapshot itself for those ints, `fvar(n)`, a state type and NumHelper; any other trigger still reads a Context filled from the snapshot. The functions that find the fighter return a pointer, not a copy of 1.5 KB.

Around the evaluator, for the same matches:

- The states of a turn run on the Context of the fighter's own runtime, never copied in and out (`statemachine.RunCompiledInPlace`). This replaces, for the engine, the two copies per run of decision 041; `RunCompiled`, `RunStateWith` and `ApplyController` keep them, and leave the caller's Context as it was when they fail.
- A command that has not begun costs one look at its first step; a tick on which no key has moved for a while skips the commands.
- The queues of Explod and ModifyExplod keep their arrays from tick to tick, and hold what is needed of the opponent (`Placement`), not its whole snapshot.

## Alternatives
Measured on `var(59) != 0 && roundstate = 2` in WebAssembly under Node, best of 40 runs: functions 198 ns, a tree walked by a switch on a number 183 ns, a stack machine as Ikemen GO's bytecode 205 to 245 ns, one function that reads and compares 83 ns. The form of the dispatch does not matter; the number of steps does. Functions need the least code and keep each trigger next to its Ikemen GO reference.

## Consequences
- The compiler cannot see what a function value does with its argument, so it puts on the heap every Context given to an expression, and with it what the same struct points to. Nothing hides them from it: the few that a tick needs are package variables, filled when needed and emptied when given back (`tickWork`, which holds the players' runtimes, and `commandCtx` in tick.go, `stepCtx` in zssexec, `evalCtx` for `Eval`), as `handlerCtx` and the Contexts of redirections already were. A new local Context, or a struct that holds one with other pointers, costs an allocation a tick and is safe: `go build -gcflags=-m . | grep 'moved to heap'` lists them, and the allocation tests of the root package and of `zssexec` fail.
- These variables keep the engine single-threaded: two matches ticked at the same time in two goroutines would write the same ones, as they already did the parse cache.
- A first version hid the Contexts from the compiler with `unsafe`, on conditions kept by hand. One was broken (a package variable pointed to a Context on a stack) and crashed the collector once in 15 minutes of comparison. A library that plays any community file does not rest on that, and keeping the Contexts costs little (`docs/tick-cost.md`).
- A new trigger is a case of `fighterTrigger` (or of `compileFighterCall` with arguments) that returns its function. One that may fail, draw or write must be `running`, not `reading`; `TestExpression_Reader_OnlyForWhatCannotFailDrawOrWrite` is where to add it.
- An int that `intField.onOpponent` reads must mean the same in `Opponent` and in `Context`: `TestRedirect_ReadFromTheSnapshot_IsTheSameAsThroughItsContext` reads both.
- `evaluator.ExplodSpawn.P2` is a `Placement`, no longer an `Opponent`.

## Proof
How and the figures of the cost: `docs/tick-cost.md`. In WebAssembly a tick costs 1.4 (Kung Fu Man) to 3.3 (Mai XIII) times less.

On 2.108.0, when it was written:

- `go test ./...`, the nineteen reference matches unchanged.
- 129 characters of the collection against themselves, played by the computer, 1,800 ticks each: the digest of the whole state is the same after every tick, before and after (a 130th, Etna, is refused at load by both).
- In WebAssembly, before against after: the same digests for 1,000 ticks of Kung Fu Man (`.cns` and `.zss`), C18, Ash, Mai (XIII) and Juli.
- The evaluator before and after side by side, outside the repo: the 349,133 distinct trigger and parameter texts of 466 characters, each parsed as a `.cns` and as a `.zss` and evaluated on 24 random Contexts, 13.76 million evaluations: the same value bit for bit, error text, random seed and variables.

Without `unsafe`, on 2.108.0 again: the nineteen matches unchanged, the same digests for 59 characters of 60 (Etna refused by both), and the two evaluators side by side on 595 characters, 350,491 texts, 13.8 million evaluations with `GOGC=5` (10,774 collections): 0 different; 1.2 million more under the race detector, which checks pointers too: 0 different, nothing reported.

Merged with the twentieth round of random inputs, against that round without this decision: the nineteen matches, 60 characters for 1,800 ticks and six team matches (Simul and Tag, 1,800 ticks or until they end) have the same digests; the two evaluators side by side, 13.8 million evaluations: 0 different.
