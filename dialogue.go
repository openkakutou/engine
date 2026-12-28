package engine

import (
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// DialoguePlayers are the slots a character dialogue speaks of.
type DialoguePlayers struct {
	// Speaker is the slot whose lines are played, Enemy its first enemy, -1 without one: their portraits and
	// names stand on side 1 and 2 until a tag says otherwise (initDefaults, v1.0.0, motif.go:4272-4353).
	Speaker, Enemy int
}

// DialogueTag is a tag the dialogue came to, with the slot of the player its redirection names, -1 for none.
type DialogueTag struct {
	round.DialogueTag
	Slot int
}

// dialoguePlayer is a slot of the match as the dialogue sees it.
type dialoguePlayer struct {
	present, standby bool
	program          *FighterProgram
	runtime          *FighterRuntime
	state            *match.FighterState
}

// dialogueRun is the character dialogue of a round's start (motif.di): the lines a
// player's Dialogue controller set are played when the first round's intro has
// reached ctrl.time, the round held until it ends (motif.go:3333-3340, 4508-4532,
// 3157-3160, fightscreen.go:3615).
type dialogueRun struct {
	d       *round.Dialogue
	done    bool
	players DialoguePlayers
	// tags are those of the last tick, for the host.
	tags []DialogueTag
	// held is the keys each player held at the tick before: the dialogue reads a key
	// pressed this tick, not held. A copy of the values: a caller may reuse one map
	// for every tick (the game does).
	held [match.MaxPlayers]map[string]bool
}

// dialogueCancelKeys end the dialogue, dialogueSkipKey skips its line
// (motif.go:1286-1293, system.go:1404-1500: the first tick a button of any player
// is down).
var dialogueCancelKeys = []string{"b", "c", "x", "y", "z", "s"}

const dialogueSkipKey = "a"

// pressed reports a key down this tick that was not at the tick before.
func (r *dialogueRun) pressed(in []input.TickInput, keys ...string) bool {
	for slot, tick := range in {
		for _, key := range keys {
			if tick.Buttons[key] && !r.held[slot][key] {
				return true
			}
		}
	}
	return false
}

// hold is the clock's dialogue hold: on while the dialogue plays.
func (r *dialogueRun) hold(clock *round.Clock) { clock.HoldForDialogue(r.d.Active()) }

// after plays the dialogue's tick that follows the round's (uiAction: motif.step
// then motif.act, system.go:3037-3055) with the tick's inputs in, and starts it when
// the first round's intro is at ctrl.time and a player has lines.
func (r *dialogueRun) after(clock *round.Clock, timings round.Timings, roundNo int, in []input.TickInput, players []dialoguePlayer, seed *int32) {
	r.tags = r.tags[:0]
	if r.d.Active() {
		r.step(in, players)
	} else {
		r.start(roundNo == 1 && clock.AtCtrlTime(), timings.DialogueOrDefault(), players, seed)
	}
	r.keepHeld(in)
}

func (r *dialogueRun) keepHeld(in []input.TickInput) {
	for slot, tick := range in {
		if r.held[slot] == nil {
			r.held[slot] = map[string]bool{}
		}
		r.held[slot][dialogueSkipKey] = tick.Buttons[dialogueSkipKey]
		for _, key := range dialogueCancelKeys {
			r.held[slot][key] = tick.Buttons[key]
		}
	}
}

// step plays a tick of the dialogue and does what its tags ask.
func (r *dialogueRun) step(in []input.TickInput, players []dialoguePlayer) {
	r.d.Step(r.pressed(in, dialogueCancelKeys...), r.pressed(in, dialogueSkipKey))
	for _, tag := range r.d.AppliedTags() {
		slot := dialogueSlot(tag.Redirection, r.players.Speaker, players)
		r.tags = append(r.tags, DialogueTag{DialogueTag: tag, Slot: slot})
		if slot >= 0 {
			applyDialogueTag(tag, &players[slot])
		}
	}
	if r.d.Active() {
		return
	}
	for _, p := range players {
		p.runtime.Context.Dialogue, p.runtime.Context.DialogueForce, p.runtime.Context.DialogueHideBars = nil, false, false
	}
	r.d, r.done = nil, false
}

// start begins the dialogue: with the lines of the player that forces it, whenever that is and without a draw
// (dialogueForce, motif.go:3271-3276, 3337-3339, 4357-4372), otherwise at its normal time with those of a player
// drawn among the ones that have some (getDialogueLines, motif.go:4358-4380).
func (r *dialogueRun) start(normalTime bool, info round.DialogueInfo, players []dialoguePlayer, seed *int32) {
	forcing := -1
	for slot, p := range players {
		if p.present && p.runtime.Context.DialogueForce {
			forcing = slot
			break
		}
	}
	if r.done || (forcing < 0 && !normalTime) {
		return
	}
	var valid []int
	for slot, p := range players {
		if p.present && len(p.runtime.Context.Dialogue) > 0 && (forcing < 0 || slot == forcing) {
			valid = append(valid, slot)
		}
	}
	if len(valid) == 0 {
		return
	}
	r.done = true
	if info.Disabled {
		return
	}
	speaker := valid[0]
	if forcing < 0 {
		draw := evaluator.Context{RandSeed: *seed}
		speaker = valid[evaluator.RandomRange(&draw, 0, int32(len(valid)-1))]
		*seed = draw.RandSeed
	}
	r.players = DialoguePlayers{Speaker: speaker, Enemy: dialogueSlot("enemy", speaker, players)}
	r.d = round.NewDialogue(info, players[speaker].runtime.Context.Dialogue, func(kind, redirection string) string {
		slot := dialogueSlot(redirection, speaker, players)
		if slot < 0 {
			return ""
		}
		if kind == "displayname" {
			return players[slot].program.ShownName()
		}
		return players[slot].runtime.Context.Name
	})
}

// ShownName is the name shown of the character: its displayname, its name without one.
func (p *FighterProgram) ShownName() string {
	if p.DisplayName == "" {
		return p.Name
	}
	return p.DisplayName
}

// dialogueSlot is the slot of the player a tag's redirection names, seen from the speaker, -1 for none
// (dialogueRedirection, v1.0.0, motif.go:3992-4043).
func dialogueSlot(redirection string, speaker int, players []dialoguePlayer) int {
	word, value, _ := strings.Cut(redirection, "(")
	value = strings.TrimSpace(strings.TrimSuffix(value, ")"))
	number, _ := strconv.Atoi(value)
	switch strings.ToLower(strings.TrimSpace(word)) {
	case "self":
		return speaker
	case "playerno":
		if number >= 1 && number <= len(players) && players[number-1].present {
			return number - 1
		}
	case "partner":
		return dialoguePartner(number, speaker, players)
	case "partnername":
		for n := range players[speaker].runtime.Context.NumPartner() {
			slot := dialoguePartner(n, speaker, players)
			if slot >= 0 && strings.EqualFold(players[slot].runtime.Context.Name, value) {
				return slot
			}
		}
	case "enemy":
		if enemies := dialogueEnemies(speaker, players); number >= 0 && number < len(enemies) {
			return enemies[number]
		}
	case "enemyname":
		for _, slot := range dialogueEnemies(speaker, players) {
			if strings.EqualFold(players[slot].runtime.Context.Name, value) {
				return slot
			}
		}
	}
	return -1
}

// dialogueEnemies are the slots of the speaker's enemies, those on standby left out (isEnemyOf, v1.0.0,
// char.go:5178-5195).
func dialogueEnemies(speaker int, players []dialoguePlayer) []int {
	var enemies []int
	side := players[speaker].state.Side
	for slot, p := range players {
		if p.present && !p.standby && p.state.Side >= 0 && p.state.Side != side {
			enemies = append(enemies, slot)
		}
	}
	return enemies
}

// dialoguePartner is the n-th other member of the speaker's side (partner, v1.0.0, char.go:5056-5083).
func dialoguePartner(n, speaker int, players []dialoguePlayer) int {
	n = max(n, 0)
	member := n
	if n >= speaker>>1 {
		member++
	}
	slot := member<<1 + speaker&1
	if slot >= len(players) || !players[slot].present || players[slot].state.Side < 0 {
		return -1
	}
	return slot
}

// applyDialogueTag does to player p what a tag asks of it, after the tick, for the next one (applyToken, v1.0.0,
// motif.go:4676-4740). The portraits, the names and the sounds are the host's.
// shortcut: state -1, which takes a player out of the match, is not followed: no player is ever disabled here.
func applyDialogueTag(tag round.DialogueTag, p *dialoguePlayer) {
	ctx := &p.runtime.Context
	switch tag.Param {
	case "map":
		value, ok := tag.NumberAt(1)
		if !ok || tag.Values[0].IsNumber || tag.Values[0].Text == "" {
			return
		}
		name := tag.Values[0].Text
		if len(tag.Values) > 2 && tag.Values[2].Text == "add" {
			value += float32(ctx.MapValue(name).Float())
		}
		ctx.SetMap(name, evaluator.FloatValue(float64(value)))
		return
	case "anim":
		number, ok := tag.NumberAt(0)
		if !ok || number < 0 || !ctx.AnimDefined(int(number), false) {
			return
		}
		ctx.Anim, ctx.AnimFromOpponent, ctx.AnimElapsed = int(number), false, 0
	case "state":
		number, ok := tag.NumberAt(0)
		if !ok || !p.program.hasState(int(number)) {
			return
		}
		// The states it runs stay whose they are (changeState keeps the owner, char.go:6758), and so does its control.
		ctrl := ctx.Ctrl
		pendState(ctx, int(number))
		ctx.Ctrl = ctrl
	default:
		return
	}
	*p.state = ctx.FighterState
}

// hidesBars reports the lifebars hidden by a Dialogue controller's hidebars: one flag
// for the match, set by whichever player's controller wrote it and kept until the
// dialogue is cleared, and only when the motif's dialogue is enabled
// (sys.dialogueHideBars, bytecode.go:12814, motif.go:4432).
func (r *dialogueRun) hidesBars(timings round.Timings, players []dialoguePlayer) bool {
	if timings.DialogueOrDefault().Disabled {
		return false
	}
	for _, p := range players {
		if p.present && p.runtime.Context.DialogueHideBars {
			return true
		}
	}
	return false
}
