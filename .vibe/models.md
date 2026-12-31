# Data models

## FighterState
| Field | Type | Notes |
|---|---|---|
| Side | `Side` (int enum) | Which match slot (`SideP1`/`SideP2`) this fighter occupies; zero value is `SideP1` |
| Position | `Position` | 2D stage coordinates; zero value is the origin |
| Facing | `Facing` (int enum) | `FacingRight` (zero value) or `FacingLeft` |
| Velocity | `Velocity` | Per-axis movement rate, applied to `Position` by later physics |
| StateNo | `int` | References a loaded character's `cns.StateDef.Number`; not resolved by this package |
| Health | `int` | Remaining health points |
| Power | `int` | Power/meter (super gauge) value; always forced to 0 by `NewMatchState`, regardless of the value supplied — see that constructor |
Defined in: `match/state.go`

## MatchState
| Field | Type | Notes |
|---|---|---|
| Round | `int` | Current round number; 0 in the zero value |
| RoundTimer | `int` | Remaining round time, in simulation ticks |
| Fighters | `[2]FighterState` | Indexed by `Side`; use `Fighter(side)` for side-keyed access rather than indexing directly |
Built via: `NewMatchState(round, roundTimer int, fighters ...FighterState) (*MatchState, error)` — requires exactly one `FighterState` per `Side`, returns a descriptive error otherwise (wrong count, or two fighters sharing the same `Side`); also forces each built fighter's `Power` to 0 regardless of the supplied value (unlike `Health`, passed through unchanged). See `.vibe/decisions/015`.
Defined in: `match/state.go`

## Position / Velocity
| Field | Type | Notes |
|---|---|---|
| X | `float64` | |
| Y | `float64` | |
Both are plain value types with a valid, usable zero value (`{0, 0}`).
Defined in: `match/state.go`

## Context
| Field | Type | Notes |
|---|---|---|
| FighterState (embedded) | `match.FighterState` | Gives access to `StateNo` and the other item-001 fields |
| Time | `int` | Ticks elapsed since entering the current `StateNo`; populated by future state-machine execution (item 003) |
| Ctrl | `bool` | Whether the fighter currently has control |
| Anim | `int` | Current animation number |
| AnimTime | `int` | Ticks elapsed since `Anim` started playing |
| Vars | `[60]int` | MUGEN general-purpose variable slots, indexed by `var(n)`; unset index reads as 0 |
| SysVars | `[5]int` | MUGEN system variable slots, indexed by `sysvar(n)`; unset index reads as 0 |
| ActiveCommands | `map[string]bool` | Command names currently recognized, checked by the `Command` trigger; populated from `input.Step`'s return value; a nil map reads every command as inactive |
| Players | `[]*Context` | Team match: a link to the `Context` of every player, indexed by slot (nil for an empty one), set by the engine as a tick begins and cut from what it hands back; read by team triggers and `partner`/`enemy`/`player` redirections (item 089) |
| Team | `TeamInfo` | The fighter's place in its team: slot, effective mode, size, member number, leader, team options read by `GameOption` |
| TagOps | `[]TagOp` | TagIn/TagOut that ran this tick, applied by the root package to the `TeamState` |
Zero value is valid and usable (reads as a fighter that just entered state 0 with no input). See `.vibe/decisions/002` for why this is a separate type from `match.FighterState`.
Defined in: `evaluator/context.go`

## Value / Kind
| Field | Type | Notes |
|---|---|---|
| Kind | `Kind` (int enum: `KindBool`, `KindInt`, `KindFloat`) | What produced the value — a comparison/logical op, an int literal/arithmetic, or a float literal/arithmetic |
| Number | `float64` | The value itself; a bool is stored as 1 or 0 |
`Bool()`, `Float()`, `Int()` expose `Number` as the type a caller needs, matching MUGEN's loose typing (`true` = `1`, `3` = `3.0`).
Defined in: `evaluator/eval.go`

## Result
| Field | Type | Notes |
|---|---|---|
| Context | `evaluator.Context` | The fighter's context after applying every controller that triggered true during one `Step` call |
| Applied | `[]int` | Declared-order indices, into the current state's `Controllers` slice, of every controller whose trigger conditions evaluated true this call — present even if the controller's type has no implemented effect |
Returned by: `Step(ctx evaluator.Context, states map[int]cns.StateDef) (Result, error)`
Defined in: `statemachine/statemachine.go`

## zssexec.Result
| Field | Type | Notes |
|---|---|---|
| Context | `evaluator.Context` | The fighter's context after running the current Statedef's `.zss` script body for one `Step` call |
Unlike `statemachine.Result`, there is no `Applied` field: a `.zss` body is imperative control flow (`if`/`call`/controller statements), not a flat, independently-triggered controller list, so there is no equivalent per-controller "did its trigger hold" list to report.
Returned by: `Step(ctx evaluator.Context, prog CompiledScript) (Result, error)`
Defined in: `zssexec/zssexec.go`

## zssexec.CompiledScript
| Field | Type | Notes |
|---|---|---|
| statedefs (unexported) | `map[int]zss.Block` | Keyed by Statedef state number |
| functions (unexported) | `map[string]zss.Block` | Keyed by Function name |
Built via: `Compile(script zss.Script) CompiledScript` — precomputes both indices once, first-occurrence-wins on a duplicate state number/function name. See `.vibe/decisions/013`.
Defined in: `zssexec/zssexec.go`

## TickInput
| Field | Type | Notes |
|---|---|---|
| Up, Down, Left, Right | `bool` | Raw held directions for this tick — not facing-relative; `input.Step` resolves them against `match.Facing` internally |
| Buttons | `map[string]bool` | Currently-held button names (e.g. `"a"`); a nil map reads every button as not held |
Zero value (nothing held) is valid and usable.
Defined in: `input/matcher.go`

## DamageParams
| Field | Type | Notes |
|---|---|---|
| Damage | `string` | Raw, unevaluated `HitDef` "damage" parameter; empty when it was missing from the controller |
Passed to `ApplyHits` instead of the full `character/cns.Controller` a `HitDef` is parsed into -- the caller extracts it.
Defined in: `combat/combat.go`

## ComboState
| Field | Type | Notes |
|---|---|---|
| Count | `int` | Consecutive hits landed within `comboWindow` of each other so far |
| LastHitTick | `int` | The simulation tick the most recent hit landed on |
| Active | `bool` | Whether Count/LastHitTick are meaningful yet; false on the zero value and after `ResetCombo()` |
Threaded by the caller across ticks, one instance per defender, the same way `input.State` is threaded through `input.Step`.
Defined in: `combat/combat.go`

## HitResult
| Field | Type | Notes |
|---|---|---|
| Hit | `bool` | Whether any event matched the attacking side this call |
| Defender | `match.Side` | Only meaningful when Hit is true |
| Damage | `int` | The amount actually subtracted (post-`DefaultDamage`-fallback) |
| HealthBefore / HealthAfter | `int` | Defender's health before/after this hit; HealthAfter is floored at 0 |
| ComboCount | `int` | The defender's combo count after this hit |
Returned by: `combat.ApplyHits(state, events, attacker, hitDef DamageParams, combo, tick, comboWindow)` — a zero `HitResult` when no event matched the attacking side.
Defined in: `combat/combat.go`

## HitEvent
| Field | Type | Notes |
|---|---|---|
| Attacker | `match.Side` | Which fighter's Clsn1 (hit) box overlapped |
| Defender | `match.Side` | Which fighter's Clsn2 (hurt) box overlapped |
| AttackerBox | `air.ClsnBox` | The original local box, not the transformed world-space one compared |
| DefenderBox | `air.ClsnBox` | Same as above, for the defender's box |
Returned by: `hitdetect.Detect(state *match.MatchState, frames [2]air.Frame) []HitEvent` — one per overlapping box pair found, across both attack directions.
Defined in: `hitdetect/hitdetect.go`

## FighterProgram
| Field | Type | Notes |
|---|---|---|
| States | `map[int]cns.StateDef` | Keyed by state number; read-only, loaded once per fighter |
| Animations | `[]air.Animation` | |
| Commands | `cmd.CommandFile` | |
| animIndex (unexported) | `map[int]air.Animation` | Precomputed by `NewFighterProgram`; `findAnimation` falls back to scanning `Animations` when nil (a raw struct literal or JSON-decoded value) |
Built via: `NewFighterProgram(states map[int]cns.StateDef, animations []air.Animation, commands cmd.CommandFile) FighterProgram` — precomputes the animation index once, first-occurrence-wins on a duplicate `Number`. See `.vibe/decisions/013`.
Defined in: `tick.go` (root package)

## FighterRuntime
| Field | Type | Notes |
|---|---|---|
| Context | `evaluator.Context` | |
| Input | `input.State` | |
| Combo | `combat.ComboState` | |
Built via: `NewFighterRuntime(fighter match.FighterState, states map[int]cns.StateDef) (FighterRuntime, error)` — Time/AnimTime start at 0, Anim/Ctrl take the entered state's own declared values.
Defined in: `tick.go` (root package)

## TickConfig
| Field | Type | Notes |
|---|---|---|
| Bounds | `*stage.StageBoundaries` | Current stage's horizontal boundaries |
| Gravity | `float64` | Simulation constant, caller-supplied |
| Tick | `int` | Current simulation tick number, advanced by 1 each call |
| ComboWindow | `int` | Simulation constant, caller-supplied |
Passed by value to `Tick`, not by pointer -- see the type's own doc comment (allocation discipline, `.vibe/decisions/009-011`).
Defined in: `tick.go` (root package)

## TickResult
| Field | Type | Notes |
|---|---|---|
| State | `match.MatchState` | |
| Fighters | `[2]FighterRuntime` | Indexed by `match.Side` |
| Round | `round.RoundResult` | `Outcome: OutcomeNone` when the round is still in progress |
Returned by: `Tick(state match.MatchState, programs [2]FighterProgram, runtimes [2]FighterRuntime, inputs [2]input.TickInput, cfg TickConfig) (TickResult, error)`
Defined in: `tick.go` (root package)

## round.RoundResult
| Field | Type | Notes |
|---|---|---|
| Outcome | `round.Outcome` (int enum: `OutcomeNone`, `OutcomeKO`, `OutcomeDoubleKO`, `OutcomeTimeout`, `OutcomeTimeoutDraw`) | |
| Winner | `match.Side` | Only meaningful for `OutcomeKO`/`OutcomeTimeout` |
Returned by: `round.CheckOutcome(state *match.MatchState) RoundResult`
Defined in: `round/round.go`

## round.Progress
| Field | Type | Notes |
|---|---|---|
| BestOf | `int` | Always a positive odd number |
| Wins | `[2]int` | Indexed by `match.Side` |
| RoundsPlayed | `int` | Includes drawn rounds |
| Draws | `int` | Drawn rounds won by neither side |
| MaxDraws | `int` | Those the match allows, 1 by default, any if negative |
Built via: `round.NewProgress(bestOf int) (Progress, error)`. `RoundsToWin()` is `BestOf/2 + 1`; `RecordRoundResult(result RoundResult) Progress` advances it; `MatchOutcome() (decided bool, winner match.Side)` reports whether either side has won outright, `NoWinner` when both have.
Defined in: `round/round.go`

## match.TeamState
| Field | Type | Notes |
|---|---|---|
| Round, RoundTimer | `int` | As `MatchState` |
| Teams | `[2]Team` | Each side's `Team{Mode TeamMode, Size int}`; `TeamMode` is `TeamSingle`, `TeamSimul`, `TeamTurns` or `TeamTag` |
| Fighters | `[MaxPlayers]FighterState` | One per slot; slot i is player i+1, side i&1, member i>>1 (decision 037) |
| Present, Standby, LoseOnKO | `uint8` | Bitmasks by slot: holds a fighter; waits out of the fight (Tag); its KO alone loses the round |
| Leader | `[2]int` | Member leading each side; moved by a Tag leader change |
| MemberNo | `[MaxPlayers]int` | Each slot's place in its team; moved by a Tag order change |
| TeamPower | `[2]int` | A side's shared power under `Options.PowerShare`, mirrored into members' `Power` |
| Options | `TeamOptions` | `LifeShare`, `PowerShare`, `SingleVsTeamLife`, `TurnsRecoveryBase`, `TurnsRecoveryBonus`; `DefaultTeamOptions()` is Ikemen GO's |
| LifeMax | `[MaxPlayers]int` | Each slot's life max, set by `StartLife` |
| RandSeed, PauseTime, SuperTime, SuperDarken, SuperBrightness | | Match-wide, as `MatchState` |
Built by `NewTeamState(round, roundTimer, teams, fighters...)`, which validates modes and sizes and forces power to 0.
Defined in: `match/team.go`

## TeamMatch / TeamTickResult
| Field | Type | Notes |
|---|---|---|
| State | `match.TeamState` | Updated in place by `TickTeams` |
| Programs, Runtimes | `[MaxPlayers]FighterProgram`, `[MaxPlayers]FighterRuntime` | Indexed by slot |
| TeamTickResult.Round | `round.RoundResult` | `round.CheckTeamOutcome` during the fight |
| TeamTickResult.Sounds, Warnings | `[MaxPlayers][]...` | Per slot |
Defined in: `team.go` (root package)

## TeamSetup / TeamMember
| Field | Type | Notes |
|---|---|---|
| Team | `match.Team` | The side's mode and size |
| Members | `[]TeamMember` | On the field at the start, in member order |
| Queue | `[]TeamMember` | Turns only: the next members, in order; `Size` is 1 + its length |
| TeamMember.Program, Start, LoseOnKO | `FighterProgram`, `match.FighterState`, `bool` | `Start.Health` is the character's life the options derive the life max from |
Input of `NewTeamRunner`. Defined in: `team_runner.go` (root package)

## evaluator.TagOp
| Field | Type | Notes |
|---|---|---|
| In | `bool` | TagIn; false is TagOut |
| Target | `int` | Slot acted on (redirectid), the running fighter's own by default |
| State, Ctrl | `int` | State and control given to a target other than the running fighter; -1 when not given |
| Member, Leader, HasMember, HasLeader | `int`, `bool` | Team order swap and new leader |
| Standby | `int` | 1 standby, 0 back in, -1 unchanged |
| Partner, PartnerState, PartnerCtrl | `int` | `partnerTag` target and what it gets; -1 for none |
Defined in: `evaluator/context.go`

