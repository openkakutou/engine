package round

import (
	"regexp"
	"slices"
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

// DialogueTag is a tag of a line: <param=redirection,value,...>, with the side of a param
// written p1name or p2face (parseTag, v1.0.0, motif.go:4045-4104).
type DialogueTag struct {
	// Param is in lower case, without its side; Side is -1 when it has none.
	Param string
	Side  int
	// Redirection is what stands before the values, "" when the first one is a whole number.
	Redirection string
	Values      []DialogueValue
}

// DialogueValue is a value of a tag: a number, or a text when it is not one.
type DialogueValue struct {
	Number   float32
	Text     string
	IsNumber bool
}

// NumberAt is the number that stands at place i, false when there is none.
func (t DialogueTag) NumberAt(i int) (float32, bool) {
	if i >= len(t.Values) {
		return 0, false
	}
	return t.Values[i].Number, t.Values[i].IsNumber
}

// dialogueLine is a line as Ikemen GO parses it (parseLine, v1.0.0, motif.go:4106-4145):
// the side talking, the text with its tags taken out and the tags at the offsets
// of the characters they follow.
type dialogueLine struct {
	side  int
	text  string
	tags  map[int][]DialogueTag
	typed int
}

// shownText is what a side's text holds: its line and how much of it is typed.
type shownText struct {
	line  string
	typed int
}

// Dialogue is the character dialogue the fight screen plays before the first
// round's fight call (MotifDialogue, motif.go:4114-4140, 4894-5124): it counts
// ticks, types each line with its side's delay, waits where a <wait=N> tag says,
// switches line SwitchTime ticks after one is typed, and ends EndTime ticks after
// the last. The round is held while it is Active. What it shows is the game's to
// draw: Started, Text, ActiveSide, TalkingSide and, for the portraits, the names and
// the sounds, the tags of AppliedTags.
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

	shown       [2]shownText
	activeSide  int
	talkingSide int
	moved       bool
	applied     []DialogueTag
}

var (
	tagPattern     = regexp.MustCompile(`<([^>]+)>`)
	sidedParam     = regexp.MustCompile(`(?i)^p(\d+)([a-z]+)$`)
	wholeNumber    = regexp.MustCompile(`^[+-]?\d+$`)
	sideTag        = regexp.MustCompile(`(?i)^p(\d+)$`)
	nameTagPattern = regexp.MustCompile(`(?i)<(displayname|name)=([^>]+)>`)
)

// NewDialogue starts a dialogue of lines (the texts of the controller, tags
// included). resolveName gives the name a <name=...> or <displayname=...> tag stands
// for (its redirection, like "self" or "enemy"); "" when there is none, as Ikemen
// GO takes an unresolved one (preprocessNames, motif.go:4331-4354).
func NewDialogue(info DialogueInfo, lines []string, resolveName func(kind, redirection string) string) *Dialogue {
	d := &Dialogue{info: info, active: true}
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

// Started reports the portraits, the names and the texts shown: before, the boxes stand alone
// (MotifDialogue.draw, v1.0.0, motif.go:4960-4969).
func (d *Dialogue) Started() bool { return len(d.lines) > 0 && d.counter >= d.info.StartTime }

// Text is what side (1 or 2) shows: its line and how many of its characters are typed. A line stays
// while the other side talks. A backslash and an n in it are a new line.
func (d *Dialogue) Text(side int) (line string, typed int) {
	return d.shown[side-1].line, d.shown[side-1].typed
}

// ActiveSide is the side of the line being played, which may be neither 1 nor 2; 0 before the first.
func (d *Dialogue) ActiveSide() int { return d.activeSide }

// TalkingSide is the side whose line is being typed, 0 while none is (motif.go:4860-4870).
func (d *Dialogue) TalkingSide() int { return d.talkingSide }

// Moved reports that the last Step played a tick of a line, where the portraits step: not before the start, on the
// tick that goes to the next line, nor after the last (MotifDialogue.step, v1.0.0, motif.go:4747-4928).
func (d *Dialogue) Moved() bool { return d.moved }

// AppliedTags is the tags the last Step came to, in the order they act. The slice is the dialogue's,
// valid until the next Step.
func (d *Dialogue) AppliedTags() []DialogueTag { return d.applied }

// parseDialogueLine is parseLine: <pN> gives the side, every other tag stands at the offset of the
// character it comes before.
func parseDialogueLine(line string) dialogueLine {
	out := dialogueLine{side: 1, tags: map[int][]DialogueTag{}}
	var text strings.Builder
	offset, pos := 0, 0
	for _, loc := range tagPattern.FindAllStringIndex(line, -1) {
		if loc[0] > pos {
			sub := line[pos:loc[0]]
			text.WriteString(sub)
			offset += utf8.RuneCountInString(sub)
		}
		content := strings.TrimSpace(line[loc[0]+1 : loc[1]-1])
		if m := sideTag.FindStringSubmatch(content); m != nil {
			out.side, _ = strconv.Atoi(m[1])
		} else if tag, ok := parseDialogueTag(content); ok {
			out.tags[offset] = append(out.tags[offset], tag)
		}
		pos = loc[1]
	}
	if pos < len(line) {
		text.WriteString(line[pos:])
	}
	out.text = strings.TrimSpace(text.String())
	return out
}

// parseDialogueTag is parseTag (v1.0.0, motif.go:4045-4104) for a tag that is not a side: none without an "=".
func parseDialogueTag(content string) (DialogueTag, bool) {
	name, rest, found := strings.Cut(content, "=")
	if !found {
		return DialogueTag{}, false
	}
	name = strings.TrimSpace(name)
	tag := DialogueTag{Param: strings.ToLower(name), Side: -1}
	if m := sidedParam.FindStringSubmatch(name); m != nil {
		tag.Side, _ = strconv.Atoi(m[1])
		tag.Param = strings.ToLower(m[2])
	}
	values := strings.Split(rest, ",")
	if head := strings.TrimSpace(values[0]); !wholeNumber.MatchString(head) {
		tag.Redirection = head
		values = values[1:]
	}
	for _, raw := range values {
		tag.Values = append(tag.Values, parseDialogueValue(strings.TrimSpace(raw)))
	}
	return tag, true
}

func parseDialogueValue(raw string) DialogueValue {
	number, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return DialogueValue{Text: raw}
	}
	return DialogueValue{Number: float32(number), IsNumber: true}
}

// Step plays one tick of the dialogue (MotifDialogue.step). cancel is a button of
// the cancel keys (b, c, x, y, z, s) pressed this tick by any player, which ends
// it; skip the skip key (a), which types the line at once or, typed, goes on to
// the next, once SkipTime has passed.
func (d *Dialogue) Step(cancel, skip bool) {
	d.applied, d.moved = d.applied[:0], false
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
	d.activeSide = line.side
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
	d.applyTags(line)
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
	d.moved = true
	d.talkingSide = 0
	if line.side == 1 || line.side == 2 {
		d.shown[line.side-1] = shownText{line: line.text, typed: typed}
		if d.wait == 0 && !d.rendered {
			d.talkingSide = line.side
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

// applyTags takes the tags of the characters typed, each once: those of one offset from the last to the first
// (applyTokens, v1.0.0, motif.go:4427-4449). A wait and a clear act here, all of them are left in applied.
func (d *Dialogue) applyTags(line *dialogueLine) {
	typed := min(line.typed, utf8.RuneCountInString(line.text))
	for i := 0; i <= typed; i++ {
		for _, tag := range slices.Backward(line.tags[i]) {
			d.applyTag(line, tag)
		}
		delete(line.tags, i)
	}
}

func (d *Dialogue) applyTag(line *dialogueLine, tag DialogueTag) {
	switch tag.Param {
	case "clear":
		line.text = ""
	case "wait":
		if frames, ok := tag.NumberAt(0); ok {
			d.wait = int(frames)
		}
	}
	d.applied = append(d.applied, tag)
}

// advance is advanceLine (v1.0.0, motif.go:4931-4958): the text of a side goes when its own next line comes.
func (d *Dialogue) advance() {
	side := d.lines[d.textNum].side
	d.textNum++
	hasNext := d.textNum < len(d.lines)
	if hasNext && d.lines[d.textNum].side == side && (side == 1 || side == 2) {
		d.shown[side-1] = shownText{}
	}
	d.rendered, d.switchCnt, d.wait, d.delay = false, 0, 0, 0
}
