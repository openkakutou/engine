package round

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DialogueInfo is a motif's [Dialogue Info] (Ikemen GO DialogueInfoProperties,
// motif.go:1279-1293, commit 54d4148a): the times the dialogue counts in and the
// typing delay of each side's text.
type DialogueInfo struct {
	// Disabled is enabled = 0, which makes the dialogue controller do nothing
	// (bytecode.go:12806, motif.go:4509).
	Disabled bool
	// StartTime is the ticks before the first line, EndTime those after the last,
	// SwitchTime those a line stays once typed, SkipTime those before the skip key
	// counts.
	StartTime, EndTime, SwitchTime, SkipTime int
	// TextDelay is each side's ticks per typed character.
	TextDelay [2]int
}

// DefaultDialogueInfo is the [Dialogue Info] of the nightly's data/ikemen1/system.def
// (the recorded build's motif: enabled 1, starttime 30, endtime 60, switchtime 30,
// skiptime 30, textdelay 3 for both).
var DefaultDialogueInfo = DialogueInfo{StartTime: 30, EndTime: 60, SwitchTime: 30, SkipTime: 30, TextDelay: [2]int{3, 3}}

// dialogueLine is a line as Ikemen GO parses it (parseLine, motif.go:4283-4322):
// the side talking, the text with its tags taken out and the waits at the offsets
// of the characters they follow.
type dialogueLine struct {
	side  int
	text  string
	waits map[int][]int
	typed int
}

// Dialogue is the character dialogue the fight screen plays before the first
// round's fight call (MotifDialogue, motif.go:4114-4140, 4894-5124): it counts
// ticks, types each line with its side's delay, waits where a <wait=N> tag says,
// switches line SwitchTime ticks after one is typed, and ends EndTime ticks after
// the last. The round is held while it is Active. Its portraits and text are the
// game's to draw; only what decides its length is here.
type Dialogue struct {
	info      DialogueInfo
	lines     []dialogueLine
	active    bool
	counter   int
	textNum   int
	rendered  bool
	delay     int
	wait      int
	switchCnt int
	endCnt    int
	// HideBars is the controller's hidebars, which hides the lifebars while it plays.
	HideBars bool
}

var (
	tagPattern     = regexp.MustCompile(`<([^>]+)>`)
	sideTag        = regexp.MustCompile(`(?i)^p(\d+)$`)
	nameTagPattern = regexp.MustCompile(`(?i)<(displayname|name)=([^>]+)>`)
)

// NewDialogue starts a dialogue of lines (the texts of the controller, tags
// included). resolveName gives the name a <name=...> or <displayname=...> tag stands
// for (its redirection, like "self" or "enemy"); "" when there is none, as Ikemen
// GO takes an unresolved one (preprocessNames, motif.go:4331-4354).
func NewDialogue(info DialogueInfo, lines []string, hideBars bool, resolveName func(kind, redirection string) string) *Dialogue {
	d := &Dialogue{info: info, active: true, HideBars: hideBars}
	for _, line := range lines {
		if resolveName != nil {
			line = nameTagPattern.ReplaceAllStringFunc(line, func(tag string) string {
				m := nameTagPattern.FindStringSubmatch(tag)
				return resolveName(strings.ToLower(m[1]), strings.TrimSpace(m[2]))
			})
		}
		d.lines = append(d.lines, parseDialogueLine(line))
	}
	return d
}

// Active reports the dialogue playing.
func (d *Dialogue) Active() bool { return d != nil && d.active }

// parseDialogueLine is parseLine: <pN> gives the side, <wait=N> a wait at the offset
// it stands at, every other tag (portraits, names, clear) none that the length reads.
func parseDialogueLine(line string) dialogueLine {
	out := dialogueLine{side: 1, waits: map[int][]int{}}
	var text strings.Builder
	offset, pos := 0, 0
	for _, loc := range tagPattern.FindAllStringIndex(line, -1) {
		if loc[0] > pos {
			sub := line[pos:loc[0]]
			text.WriteString(sub)
			offset += utf8.RuneCountInString(sub)
		}
		tag := strings.TrimSpace(line[loc[0]+1 : loc[1]-1])
		if m := sideTag.FindStringSubmatch(tag); m != nil {
			side, _ := strconv.Atoi(m[1])
			out.side = side
		} else if eq := strings.Index(tag, "="); eq >= 0 {
			name := strings.ToLower(strings.TrimSpace(tag[:eq]))
			if name == "wait" {
				value := strings.TrimSpace(strings.SplitN(tag[eq+1:], ",", 2)[0])
				if frames, err := strconv.ParseFloat(value, 32); err == nil {
					out.waits[offset] = append(out.waits[offset], int(float32(frames)))
				}
			}
		}
		pos = loc[1]
	}
	if pos < len(line) {
		text.WriteString(line[pos:])
	}
	out.text = strings.TrimSpace(text.String())
	return out
}

// Step plays one tick of the dialogue (MotifDialogue.step). cancel is a button of
// the cancel keys (b, c, x, y, z, s) pressed this tick by any player, which ends
// it; skip the skip key (a), which types the line at once or, typed, goes on to
// the next, once SkipTime has passed.
func (d *Dialogue) Step(cancel, skip bool) {
	if !d.active {
		return
	}
	if len(d.lines) == 0 || cancel {
		d.active = false
		return
	}
	if d.counter < d.info.StartTime {
		d.counter++
		if d.counter < d.info.StartTime {
			return
		}
	}
	if d.textNum >= len(d.lines) {
		if d.endCnt == 0 {
			d.endCnt = d.info.EndTime
		} else {
			d.endCnt--
			if d.endCnt <= 0 {
				d.active = false
				return
			}
		}
		d.counter++
		return
	}
	line := &d.lines[d.textNum]
	prevRendered := d.rendered
	if d.counter >= d.info.SkipTime && skip {
		if !d.rendered {
			line.typed = utf8.RuneCountInString(line.text)
			d.rendered = true
			d.switchCnt = 0
			d.wait = 0
		} else {
			d.advance()
			return
		}
	}
	delay := 1
	if line.side == 1 || line.side == 2 {
		delay = d.info.TextDelay[line.side-1]
	}
	if d.wait > 0 {
		d.wait--
	} else if !d.rendered {
		d.typeStep(line, delay)
	}
	d.applyWaits(line)
	runes := utf8.RuneCountInString(line.text)
	typed := min(line.typed, runes)
	if typed >= runes && !prevRendered {
		d.rendered = true
		d.switchCnt = 0
	}
	if d.rendered && d.wait <= 0 {
		d.switchCnt++
		if d.switchCnt >= d.info.SwitchTime {
			d.advance()
			return
		}
	}
	d.counter++
}

// typeStep is StepTypewriter (font.go:1381-1422).
func (d *Dialogue) typeStep(line *dialogueLine, delay int) {
	if line.text == "" {
		line.typed, d.rendered, d.delay = 0, true, 0
		return
	}
	total := utf8.RuneCountInString(line.text)
	if delay <= 0 {
		line.typed, d.delay, d.rendered = total, 0, true
		return
	}
	line.typed = min(line.typed, total)
	if d.rendered {
		return
	}
	if d.delay <= 0 {
		line.typed++
		d.delay = delay - 1
	} else {
		d.delay--
	}
	if line.typed >= total {
		line.typed, d.rendered = total, true
	}
}

// applyWaits starts the waits of the characters typed (applyTokens, motif.go:4548-4568):
// the first tag of an offset wins, each is used once.
func (d *Dialogue) applyWaits(line *dialogueLine) {
	typed := min(line.typed, utf8.RuneCountInString(line.text))
	for i := 0; i <= typed; i++ {
		waits := line.waits[i]
		for idx := len(waits) - 1; idx >= 0; idx-- {
			d.wait = waits[idx]
		}
		delete(line.waits, i)
	}
}

// advance is advanceLine (motif.go:5083-5113).
func (d *Dialogue) advance() {
	d.textNum++
	d.rendered, d.switchCnt, d.wait, d.delay = false, 0, 0, 0
}
