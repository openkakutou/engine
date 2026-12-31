# Ubiquitous Language

## Match state
The live state of a one-on-one match: the round number, the round timer, and both fighters' fighter state. It is pure data — no evaluation, execution, or simulation logic lives on it; every other `engine` package reads from and writes to it each simulation tick. Built through a validating constructor that requires exactly one fighter per side, rather than allowing a malformed match state (wrong fighter count, or two fighters on the same side) to exist.
A team match has its own state (`TeamState`) with the same round-level data over every player number, plus each side's team mode, standby fighters, leader and team power.
**Do not confuse with:** Fighter state (one fighter's own state, held inside a match state).
_Sources: `match/state.go`, `match/team.go`_

## Fighter state
One fighter's live state during a match: position, facing, velocity, current state number, health, and power/meter. Its state number references a state defined by the fighter's loaded character data (a `cns.StateDef.Number`), but this package does not resolve that reference itself — later packages (evaluator, state machine) do.
**Do not confuse with:** Match state (the two-fighter, round-level state a fighter state lives inside of).
_Sources: `match/state.go`_

## Side
Which of the two opposing teams a fighter fights for — `SideP1` or `SideP2`. A one-on-one match state holds exactly one fighter per side; a team match holds one to four fighters on the field per side (more in Turns, waiting their turn). Odd player numbers (P1, P3, ...) are side P1, even ones side P2. A fighter's side can change during the match (`ModifyPlayer`'s `teamside`), and its enemies are the fighters of the other side.
**Do not confuse with:** Player number (which fighter of the match, not which team).
_Sources: `match/state.go`, `match/team.go`, `teamside.go`_

## Facing
The horizontal direction a fighter currently faces — `FacingRight` or `FacingLeft`.
_Sources: `match/state.go`_

## Trigger
A MUGEN CNS expression — comparisons, boolean/arithmetic operators, and built-in names such as `Time`, `Ctrl`, or `Command` — checked against a fighter's live state to decide whether a state controller should act. `character/cns` stores triggers as unevaluated strings (`Controller.Triggers`); `engine/evaluator` is where a trigger string is parsed and evaluated to its actual bool/int/float result.
**Do not confuse with:** Command (one specific trigger, checking recognized input rather than fighter state).
_Sources: `evaluator/parser.go`, `evaluator/eval.go`_

## Redirection
A prefix that makes a trigger, or a `:=`, apply to another fighter than the one whose state runs: `p2,`, `root,`, `parent,`, `helper(id),`, `target(id),`, `enemy(n),`, `partner(n),`, `playerID(id),`... The fighter is read where it stands at that moment: one that already acted in the tick is seen after its turn, one still to act as the preparation of the tick left it. A redirection to a fighter that does not exist gives an undefined value.
**Do not confuse with:** `redirectid` (a parameter that makes a whole state controller act on another fighter).
_Sources: `evaluator/redirect.go`, `evaluator/reading.go`, `evaluator/team.go`_

## State controller
A single conditional action defined within one of a character's states (a `cns.Controller`, e.g. a state change or a variable assignment): while its state is active, its trigger is checked every simulation tick, and its effect is applied only when that trigger holds. `engine/statemachine` evaluates a state's controllers in the order the character file declares them, applying each one that triggers true and updating the fighter's live context as it goes, so a later controller in the same tick can observe an earlier one's effect. Once a controller changes the fighter's current state, no further controller in that state runs for the rest of that tick.
**Do not confuse with:** Trigger (the condition a state controller is gated on, not the action itself).
_Sources: `statemachine/statemachine.go`_

## Command (input)
A named input pattern (e.g. `"QCF_a"`) recognized when a fighter's raw per-tick input matches its `.cmd`-declared step sequence within a buffered time window; the `Command` trigger (`Command = "QCF_a"`) checks whether it is currently recognized via `Context.ActiveCommands`, which `input.Step` populates.
**Do not confuse with:** Trigger (the general expression category `Command` is one specific instance of).
_Sources: `evaluator/eval.go`, `evaluator/context.go`, `input/matcher.go`_

## Power / meter
A fighter's super gauge: a value that starts empty (0) at the beginning of a match and at every round reset, is raised or spent by a character's own states via a `PowerAdd` state controller, and is clamped between 0 and a maximum (MUGEN's own default cap of 3000) so it can never go negative or overflow. Unlike health, a fighter's starting power is never taken from what a caller supplies — it always starts empty, both at match start and at every round reset.
**Do not confuse with:** Health (a fighter's remaining life, which does carry the caller's supplied starting value across a round reset — power does not).
_Sources: `match/state.go`, `statemachine/statemachine.go`_

## Grounded
A fighter's state of resting on, or still falling toward, the stage's ground plane rather than being airborne: at or below ground level (`Position.Y <= 0`) and not moving upward (`Velocity.Y <= 0`). Gravity applies to a fighter only while it is not grounded, and landing — crossing back to the ground plane — zeroes its vertical velocity. A fighter given upward velocity while still at ground level is treated as airborne starting that same tick, not grounded.
**Do not confuse with:** Stage boundary (the horizontal range a fighter is clamped to, a separate constraint from the vertical ground plane).
_Sources: `physics/physics.go`_

## Sound event
One `PlaySnd` state controller execution recorded for a fighter on the tick it triggered: which sound was cued, addressed as a `(group, sample)` pair the same way a character's own decoded sound data is keyed. `engine` only reports that this happened — it never decodes or plays the actual audio, leaving that to whichever app consumes the match update. Unlike a fighter's other per-tick data (animation, position, power), a sound event is a discrete occurrence, not continuous state: it is reported once, on the tick it happened, and does not persist or reappear on a later tick.
**Do not confuse with:** Hit event (the result of a collision, detected independently of any state controller; a sound event is instead an explicit authoring choice in a character's own state data).
_Sources: `statemachine/statemachine.go`, `evaluator/context.go`_

## Hit box / hurt box
The two kinds of Clsn (collision) box a fighter's currently active animation frame can carry: a hit box (Clsn1) is a region that can land an attack on an opponent; a hurt box (Clsn2) is a region vulnerable to being hit. `engine/hitdetect` resolves a fighter's hit boxes against the other's hurt boxes each simulation tick to find overlaps.
**Do not confuse with:** Hit event (the *result* of a hit box overlapping a hurt box, not the boxes themselves).
_Sources: `hitdetect/hitdetect.go`_

## Hit event
One detected overlap between an attacker's hit box and a defender's hurt box for the current simulation tick: which fighter attacked, which fighter was hit, and which specific boxes overlapped. Reported by `engine/hitdetect`, consumed by `engine/combat` — detecting a hit and applying its effect (health loss, combo count) are deliberately separate concerns.
**Do not confuse with:** Hit box / hurt box (the geometry a hit event is computed from, not the event itself).
_Sources: `hitdetect/hitdetect.go`_

## Combo
A run of consecutive hits landed on the same defender close enough together in time (within the combo window) to count as one continuous sequence. Tracked as a running count that climbs while hits keep landing within the window and starts fresh at 1 the moment a hit lands after the window has lapsed.
**Do not confuse with:** Hit event (one landed hit; a combo is the running count of them).
_Sources: `combat/combat.go`_

## Round outcome
How a round ends: a knockout (one fighter's health reaches zero), a double knockout (both fighters reach zero health the same tick, awarding neither side a win), a timeout (the round timer expires, decided by whichever fighter has more health remaining), or a timeout draw (the round timer expires with both fighters at exactly equal health). In a team match a side is knocked out when all its fighters are (or one whose knockout alone loses the round), and a timeout compares the teams' life relative to their life max. A knockout is always decided before a timeout, so a fighter that runs out of health and out of time on the same tick is still reported as a knockout.
**Do not confuse with:** Match outcome (whether the whole best-of-N match, not just one round, has been won).
_Sources: `round/round.go`, `round/team.go`_

## Best-of-N match
A match played to a fixed, always-odd number of rounds, decided outright once either side has won more than half of them . Each round's own outcome is recorded into a running count of rounds won per side; a drawn round (a double knockout or a timeout draw) advances the round count without awarding either side a win, until the match has had the draws it allows: both sides win the next ones, so a match can end in a draw.
**Do not confuse with:** Round outcome (how one single round ends, the input a best-of-N match's own running tally is built from).
_Sources: `round/round.go`_

## Team mode
How a side's fighters take part in a match, as Ikemen GO defines it: Single (one fighter), Simul, Tag or Turns. Each side has its own mode and size, so a Single fighter can face a team. A Simul or Tag side of one fighter counts as Single, as the `TeamMode` trigger reads it.
_Sources: `match/team.go`, `evaluator/team.go`_

## Simul
A team mode where up to four fighters of a side are on the field together and all fight at once. The side loses the round when all of them are knocked out, unless one fighter's knockout alone is set to lose it.
**Do not confuse with:** Tag (one fighter fights while the others wait).
_Sources: `match/team.go`, `round/team.go`_

## Tag
A team mode where up to four fighters of a side are on the field but only one fights while the partners wait on standby. Fighters switch in and out through the `TagIn` and `TagOut` state controllers, driven by Ikemen GO's own tag script (`tag.zss`) and tag commands, which can also change the team's order and leader.
**Do not confuse with:** Simul (every fighter fights at once); Turns (the next fighter enters only after a knockout).
_Sources: `match/team.go`, `match/tag.go`, `tag.go`, `statemachine/tag.go`, `loader.go`_

## Turns
A team mode where a side's fighters fight one at a time, in order: the next one enters after the previous one is knocked out, and the side loses the match when it has no fighter left. A fighter that wins a round recovers part of its life, through Ikemen GO's own system script (`system.zss`).
**Do not confuse with:** Tag (fighters switch freely while all stay on the field).
_Sources: `match/team.go`, `team_runner.go`, `loader.go`_

## Player number (slot)
Which fighter of the match a fighter is: P1 to P8, Ikemen GO's player number. The engine's slot is the player number less one; odd player numbers are side P1, even ones side P2, and P3 is P1's first partner. Triggers and redirections such as `PlayerNo`, `player(n)` and `partner(n)` read it.
**Do not confuse with:** Side (the team a player number belongs to).
_Sources: `match/state.go`, `match/team.go`, `evaluator/team.go`_

## Standby
A Tag fighter waiting out of the fight: it still runs its states each tick, but it is nobody's enemy, cannot hit, be hit or be pushed, and its control reads false. Only `TagIn` and `TagOut` put a fighter on standby or bring it back; the `Standby` trigger reads it.
_Sources: `match/team.go`, `teamside.go`, `statemachine/tag.go`_

## Team power
The single power gauge a team shares when power sharing is on (Ikemen GO's default): every member adds to it and reads it, so a super paid by one fighter spends the whole side's gauge. With sharing off, each fighter keeps its own power.
**Do not confuse with:** Power / meter (one fighter's own gauge, which mirrors the team power under sharing).
_Sources: `match/team.go`, `tick.go`_

