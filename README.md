# engine

A Go library implementing the combat simulation for OpenKakutou fighting games — state execution, physics, hit detection, damage, and round flow — built as part of the [OpenKakutou](https://github.com/openkakutou) project — an open-source alternative to Fighter Factory Studio / Ikemen GO.

<!-- vibe:begin:features -->
This project is early-stage. Available now:

- Match/combat state model — each fighter's position, facing, movement, and current state, plus the round number and round timer, as the live state a match is played out on
- Trigger/expression evaluator for MUGEN CNS syntax — comparisons, boolean/arithmetic operators, and built-in triggers (`Time`, `Ctrl`, `Anim`, `Command`, `var()`, `sysvar()`, `IfElse`, and more to come) evaluated against a fighter's live state, with a clear error instead of a wrong or default result for malformed or unsupported expressions
- State machine execution — drives a fighter through its character's defined states each simulation tick: checks every condition attached to the current state in order, applies the state changes and variable updates for whichever ones are met, and reports a clear error if a state change targets a state that doesn't exist
- Input reading and command matching — recognizes a character's special-move motions (e.g. quarter-circle-forward + punch) from raw per-tick input, within the timing window the character's own command file declares, correctly rejecting a close-but-incomplete motion and forgetting one started too long ago; a recognized motion becomes available to the combat-logic conditions that check for it
- Physics and movement — advances a fighter one simulation tick at a time: gravity pulls it down while airborne, it lands cleanly back on the ground with its fall stopped, and it can never be pushed outside the current stage's boundaries even by a single fast-moving tick
- `.zss` script execution — runs Ikemen GO's Lua-like state scripts the same way classic state definitions are driven: conditions are checked, variables and state changes are applied, and a script can call another one as a helper, all producing the same real results a classic combat-logic file would for the same behavior; an unsupported script construct reports a clear error instead of silently doing nothing
- Hit detection — resolves each fighter's currently active hit boxes against the other's vulnerable boxes every simulation tick, correctly positioned and mirrored for whichever way each fighter is facing; a frame with no collision boxes at all (like most idle frames) simply produces no hits
- Damage, health, and combos — a landed hit subtracts its declared damage from the defender's health, never below zero even on an overkill hit, and builds a combo counter that keeps climbing while hits keep landing close together, resetting once too much time passes between them; a hit with a missing or unreadable damage amount still lands safely instead of crashing the match
- Power/meter — each fighter's super gauge starts empty at the beginning of a match and keeps its value from one round to the next (Ikemen GO resets it in round 1 only), is raised or spent as a character's own states declare it, and never goes below zero or above its cap
- Sound triggers — a character's own states can cue a sound effect (e.g. on an attack's swing or a footstep); `engine` reports exactly which sound was cued and for which fighter on the tick it happened, leaving decoding and actually playing the audio to the game
- Attacks, guards and effects as Ikemen GO plays them — guarding, throws, reversals, hit overrides, pauses and super pauses, helpers that run the character's own states, projectiles that hit and trade with each other, and visual effects (explods, palette effects, after-images, screen shakes) reported for the game to draw
- A character's own AI — a character that ships its own computer-controlled play (in its command or script files) plays on its own when the game gives it an AI level
- Team matches — Simul and Tag teams of up to four fighters a side, and Turns teams where the next fighter comes in after a knockout; a side loses when all its fighters are down, and a timeout compares the teams' remaining life. Teammates share their power, do not push or hit each other unless the move says so, and Tag partners switch in and out as in Ikemen GO
- Round/match flow — plays a round's intro, fight, end and win poses with Ikemen GO's timings, decides how a round ends (a knockout, both fighters knocked out at once, or the round timer running out with the healthier fighter winning), resets the fighters to a fresh start for the next round, and tracks who has won how many rounds across a full best-of-N match
- Checked against Ikemen GO — real matches recorded in Ikemen GO (one-on-one, Simul and Tag) are replayed through the engine and compared frame by frame, and a game running its own match can write its fighters' state in Ikemen GO's trace format to compare it the same way
- WebAssembly build — a game running in a browser can load the engine as a compiled module, start a match from two loaded characters, advance it tick by tick, reset between rounds, and release a finished match's memory when it's done, all without needing a Go toolchain of its own; every match update also reports each fighter's current animation number and how long it's been playing, so the game knows exactly which sprite frame to show, plus any sounds triggered that tick, so the game knows when to cue playback. Every tagged release publishes a ready-to-use build of this module, so a game can download it directly instead of compiling it

**Scope boundary:** `engine` is combat simulation only — the simulation that runs while the characters fight, one on one or in teams. It does not cover menus, character selection, or overall game flow; those are the responsibility of the `game` app, which consume `engine` rather than the other way around. See `github.com/openkakutou/roadmap`'s `.vibe/decisions/004` and `.vibe/decisions/008`.
<!-- vibe:end:features -->

<!-- vibe:begin:install -->
Requires [Go](https://go.dev/) 1.26 or later.

```sh
go get github.com/openkakutou/engine/v2
```

Verify the install by importing the module in a Go file and running `go build`:

```go
import "github.com/openkakutou/engine/v2"
```

To update to the latest version:

```sh
go get -u github.com/openkakutou/engine/v2
```
<!-- vibe:end:install -->

<!-- vibe:begin:docs-index -->
- [docs/architecture.md](docs/architecture.md) — how the engine's packages fit together, how a tick runs, and how team matches share the one-on-one core
- [docs/conformance.md](docs/conformance.md) — the tool that runs real characters through the engine and reports what it does not support yet
- [docs/differential.md](docs/differential.md) — how matches recorded in Ikemen GO are replayed through the engine and compared frame by frame, team matches included
- [docs/departures.md](docs/departures.md) — the five bugs of Ikemen GO v1.0.0 that the engine corrects, and how to play them to check a recording
- [docs/wasm.md](docs/wasm.md) — the WebAssembly module's JavaScript API, how to build it locally, and the release pipeline that publishes it
- [docs/samematch.md](docs/samematch.md) — how every tick of 19 matches is compared with its recorded state, so that a change of the engine shows
- [docs/tick-cost.md](docs/tick-cost.md) — what a tick costs in time and memory, and the checks that fail when it asks for more
<!-- vibe:end:docs-index -->

<!-- vibe:begin:usage -->
Build a match's live state from the `match` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
)

func main() {
	p1 := match.FighterState{Side: match.SideP1, Position: match.Position{X: -50}, Facing: match.FacingRight, Health: 1000}
	p2 := match.FighterState{Side: match.SideP2, Position: match.Position{X: 50}, Facing: match.FacingLeft, Health: 1000}

	ms, err := match.NewMatchState(1, 5940, p1, p2)
	if err != nil {
		panic(err)
	}

	fmt.Println(ms.Fighter(match.SideP1).Health) // 1000
}
```

Parse and evaluate a MUGEN CNS trigger expression from the `evaluator` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
)

func main() {
	ctx := evaluator.Context{
		Ctrl:           true,
		ActiveCommands: map[string]bool{"holdback": true},
	}

	result, err := evaluator.Evaluate(`Command = "holdback" && Ctrl`, ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Bool()) // true
}
```

Drive a fighter's current state forward one simulation tick with the `statemachine` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/statemachine"
)

func main() {
	states := map[int]cns.StateDef{
		0: {
			Number: 0,
			Controllers: []cns.Controller{
				{
					Type:       "ChangeState",
					Triggers:   []string{`Command = "holdfwd"`},
					Parameters: map[string]string{"value": "20"},
				},
			},
		},
		20: {Number: 20},
	}

	ctx := evaluator.Context{
		FighterState:   match.FighterState{StateNo: 0},
		ActiveCommands: map[string]bool{"holdfwd": true},
	}

	result, err := statemachine.Step(ctx, states)
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Context.StateNo) // 20
}
```

Recognize a character's command-file motions from raw per-tick input with the `input` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func main() {
	commands := cmd.CommandFile{
		Defaults: cmd.CommandDefaults{Time: 15, BufferTime: 1},
		Commands: []cmd.Command{{Name: "QCF_a", Input: "~D, DF, F, a"}},
	}

	var state input.State
	var active map[string]bool
	ticks := []input.TickInput{
		{Down: true},
		{Down: true, Right: true},
		{Right: true},
		{Buttons: map[string]bool{"a": true}},
	}
	for i, tick := range ticks {
		state, active = input.Step(state, i, match.FacingRight, tick, commands)
	}

	fmt.Println(active["QCF_a"]) // true
}
```

`active` is directly assignable to `evaluator.Context.ActiveCommands`, so a state's `Command = "QCF_a"` trigger resolves correctly on the same tick.

Advance a fighter one simulation tick of physics with the `physics` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/physics"
	"github.com/openkakutou/stage"
)

func main() {
	fighter := match.FighterState{
		Position: match.Position{X: 0, Y: 0},
		Velocity: match.Velocity{X: 0, Y: 2},
	}
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	next, err := physics.Step(fighter, bounds, 0.5)
	if err != nil {
		panic(err)
	}

	fmt.Println(next.Position.Y) // 1.5 — one tick into the jump
}
```

Run a character's Ikemen GO `.zss` state script with the `zssexec` package:

```go
package main

import (
	"fmt"
	"strings"

	"github.com/openkakutou/character/zss"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/zssexec"
)

func main() {
	script, err := zss.Parse(strings.NewReader(`[Statedef 0]
if Command = "holdfwd" {
	changeState{value: 20;}
}

[Statedef 20]`))
	if err != nil {
		panic(err)
	}

	ctx := evaluator.Context{
		FighterState:   match.FighterState{StateNo: 0},
		ActiveCommands: map[string]bool{"holdfwd": true},
	}

	result, err := zssexec.Step(ctx, script)
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Context.StateNo) // 20
}
```

Advance a full simulation tick for both fighters and check the round outcome with the root package and the `round` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

func main() {
	states := map[int]cns.StateDef{0: {Number: 0}}
	prog := engine.FighterProgram{States: states}

	p1 := match.FighterState{Side: match.SideP1, Health: 1}
	p2 := match.FighterState{Side: match.SideP2, Health: 1000}
	p1Runtime, _ := prog.NewRuntime(p1)
	p2Runtime, _ := prog.NewRuntime(p2)

	state, _ := match.NewMatchState(1, 5940, p1, p2)
	bounds := &stage.StageBoundaries{Left: -100, Right: 100}

	result, err := engine.Tick(
		*state,
		[2]engine.FighterProgram{prog, prog},
		[2]engine.FighterRuntime{p1Runtime, p2Runtime},
		[2]input.TickInput{},
		engine.TickConfig{Bounds: bounds, Tick: 1, ComboWindow: 60},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Round.Outcome == round.OutcomeNone) // true — 1 health, but nothing hit it yet
}
```

Track match-level progress across a best-of-N with the `round` package:

```go
package main

import (
	"fmt"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

func main() {
	progress, err := round.NewProgress(3)
	if err != nil {
		panic(err)
	}

	progress = progress.RecordRoundResult(round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1})
	progress = progress.RecordRoundResult(round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1})

	decided, winner := progress.MatchOutcome()
	fmt.Println(decided, winner == match.SideP1) // true true — 2 round wins decide a best-of-3
}
```

Play a team match — here a 2-on-2 Simul — with `match.NewTeamState` and the root package's `TickTeams` (`TeamRunner` plays whole rounds the way `RoundRunner` does for one on one):

```go
package main

import (
	"fmt"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/stage"
)

func main() {
	prog := engine.FighterProgram{States: map[int]cns.StateDef{0: {Number: 0}}}
	simul := match.Team{Mode: match.TeamSimul, Size: 2}

	// Fighters are listed member by member: P1, P2, then P3 (P1's partner), P4 (P2's).
	fighters := []match.FighterState{
		{Side: match.SideP1, Position: match.Position{X: -50}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 50}, Facing: match.FacingLeft, Health: 1000},
		{Side: match.SideP1, Position: match.Position{X: -80}, Facing: match.FacingRight, Health: 1000},
		{Side: match.SideP2, Position: match.Position{X: 80}, Facing: match.FacingLeft, Health: 1000},
	}
	state, err := match.NewTeamState(1, 5940, [2]match.Team{simul, simul}, fighters...)
	if err != nil {
		panic(err)
	}

	m := &engine.TeamMatch{State: *state}
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if !m.State.IsPresent(slot) {
			continue
		}
		rt, err := prog.NewRuntime(m.State.Fighters[slot])
		if err != nil {
			panic(err)
		}
		m.Programs[slot], m.Runtimes[slot] = prog, rt
	}

	bounds := &stage.StageBoundaries{Left: -100, Right: 100}
	result, err := engine.TickTeams(m, &[match.MaxPlayers]input.TickInput{}, engine.TickConfig{Bounds: bounds, Tick: 1, ComboWindow: 60})
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Round.Outcome == round.OutcomeNone) // true — every fighter is still standing
}
```

A member of a Tag team is loaded with `LoadTagFighterProgram`, which adds Ikemen GO's `tag.zss` switching states and its common tag commands and constants. Every fighter of a match with a Turns side, member or opponent, is loaded with `LoadTurnsFighterProgram`, which adds Ikemen GO's `system.zss` (the life a member recovers after winning a round). Both add `dizzy.zss` and `guardbreak.zss`, which end a dizziness and a broken guard. `tag.zss` is loaded for the other fighters too, by `LoadTurnsFighterProgram` and `LoadActionFighterProgram`, as Ikemen GO does: a part of it acts in every mode.

A game running in a browser drives a match through the WASM build instead — see `cmd/wasm/main.go` for the full contract; the shape is:

```js
const created = OpenKakutouEngine.newMatch(JSON.stringify({ programs, starting, roundTimer, bestOf, bounds, comboWindow, randSeed }));
// randSeed (optional, default 0) seeds the match's Random sequence: same seed + same inputs = same match.
const { matchId } = JSON.parse(created.data);

const advanced = OpenKakutouEngine.tick(JSON.stringify({ matchId, inputs: [p1Input, p2Input] }));
const { state, round, matchOver, matchWinner, animations, sounds } = JSON.parse(advanced.data);
// matchWinner — 0 or 1 once matchOver, -1 when the match ends in a draw
// animations[0]/animations[1] — each fighter's current animation number (animNo) and
// how many ticks it's been playing (animTime), enough to resolve the right sprite frame
// sounds[0]/sounds[1] — each fighter's sound events triggered this tick, as
// { group, sample } pairs (an empty array when none triggered) — cue playback for
// each one; a tick you don't read loses its sound events for good, unlike animations

// Once the match is over (or the player leaves), release its memory:
OpenKakutouEngine.closeMatch(JSON.stringify({ matchId }));
```

That compiled module doesn't need to be built locally — every tagged release publishes a ready-to-use `engine.wasm` + `wasm_exec.js` pair as GitHub Release assets. See [docs/wasm.md](docs/wasm.md) for the full JS API contract, how to build the module locally, and the release pipeline that publishes it.
<!-- vibe:end:usage -->
