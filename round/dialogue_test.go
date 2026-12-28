package round

import (
	"reflect"
	"testing"
)

// ticksOf plays d with no key pressed and returns the ticks it stays active.
func ticksOf(d *Dialogue) int {
	n := 0
	for d.Active() && n < 10000 {
		d.Step(false, false)
		n++
	}
	return n
}

// Counted by hand along MotifDialogue.step (motif.go:4894-5124): start 3, end 2,
// switch 4, one line "ab" typed every 2 ticks. Ticks 1-2 count to start time, tick 3
// types "a", 4 waits, 5 types "b" and starts the switch count, 5-8 reach 4 and go
// to the next (none), 9 sets the end count, 10 and 11 count it down.
func TestDialogue_ALineLastsItsTypingThenSwitchTimeThenEndTime(t *testing.T) {
	info := DialogueInfo{StartTime: 3, EndTime: 2, SwitchTime: 4, SkipTime: 1000, TextDelay: [2]int{2, 2}}
	if got := ticksOf(NewDialogue(info, []string{"<p1>ab"}, nil)); got != 11 {
		t.Errorf("active for %d ticks, want 11", got)
	}
}

// A <wait=3> after the first character of a side 2 line (delay 1) holds the typing
// three ticks (motif.go:4697-4703, 4548-4568): start 1, typing "a" at tick 1 where
// the wait starts, the wait ticks 2-4, "b" typed at 5, switch 2 at 6, the end count
// at 7, and 8 finishes (end 1).
func TestDialogue_AWaitTagHoldsTheTyping(t *testing.T) {
	info := DialogueInfo{StartTime: 1, EndTime: 1, SwitchTime: 2, SkipTime: 1000, TextDelay: [2]int{2, 1}}
	if got := ticksOf(NewDialogue(info, []string{"<p2>a<wait=3>b"}, nil)); got != 8 {
		t.Errorf("active for %d ticks, want 8", got)
	}
}

// The cancel keys end it at once, the skip key (after SkipTime) types the line
// whole and then goes on to the next one.
func TestDialogue_CancelEndsItAndSkipTypesTheLineAndThenSwitches(t *testing.T) {
	info := DialogueInfo{StartTime: 1, EndTime: 1, SwitchTime: 1000, SkipTime: 2, TextDelay: [2]int{50, 50}}
	d := NewDialogue(info, []string{"<p1>a long line of text", "<p2>b"}, nil)
	d.Step(false, true) // before skip time: no effect, types the first character
	if d.lines[0].typed != 1 {
		t.Fatalf("typed %d at tick 1, want 1", d.lines[0].typed)
	}
	d.Step(false, false)
	d.Step(false, true) // skip time passed: the line is typed whole
	if d.lines[0].typed != len(d.lines[0].text) {
		t.Errorf("typed %d after the skip, want the whole line", d.lines[0].typed)
	}
	d.Step(false, true) // typed: on to the next line
	if d.textNum != 1 {
		t.Errorf("line %d after the second skip, want 1", d.textNum)
	}
	d.Step(true, false)
	if d.Active() {
		t.Error("still active after a cancel key")
	}
}

func TestParseDialogueLine_KeepsTheSideTheTextAndTheTagsWhereTheyStand(t *testing.T) {
	l := parseDialogueLine(`<p2><p2face = self, 9000, 1>Hi<wait=30> you <map=enemy(0),Talk,1.5,add>`)
	if l.side != 2 || l.text != "Hi you" {
		t.Errorf("side %d text %q, want 2 and %q", l.side, l.text, "Hi you")
	}
	want := map[int][]DialogueTag{
		0: {{Param: "face", Side: 2, Redirection: "self", Values: []DialogueValue{{Number: 9000, IsNumber: true}, {Number: 1, IsNumber: true}}}},
		2: {{Param: "wait", Side: -1, Values: []DialogueValue{{Number: 30, IsNumber: true}}}},
		7: {{Param: "map", Side: -1, Redirection: "enemy(0)", Values: []DialogueValue{{Text: "Talk"}, {Number: 1.5, IsNumber: true}, {Text: "add"}}}},
	}
	if !reflect.DeepEqual(l.tags, want) {
		t.Errorf("tags %+v, want %+v", l.tags, want)
	}
}

// parseTag takes a first value that is not a whole number as the redirection (v1.0.0, motif.go:4080-4085).
func TestParseDialogueTag_ATimeThatIsNotWholeIsNoValue(t *testing.T) {
	tag, ok := parseDialogueTag("wait=1.5")
	if !ok || tag.Redirection != "1.5" || len(tag.Values) != 0 {
		t.Errorf("got %+v, %v, want the redirection 1.5 and no value", tag, ok)
	}
	if _, ok := parseDialogueTag("clear"); ok {
		t.Error("a tag without = was kept")
	}
}

func TestDialogue_ShowsNothingBeforeItsStartThenTheTypedPartOfEachSide(t *testing.T) {
	info := DialogueInfo{StartTime: 2, EndTime: 5, SwitchTime: 1, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	d := NewDialogue(info, []string{"<p1><p1name=self>abc", "<p2>de", "<p2>f"}, nil)
	d.Step(false, false)
	if d.Started() || len(d.AppliedTags()) != 0 {
		t.Error("shown before its start time")
	}
	d.Step(false, false)
	line, typed := d.Text(1)
	if !d.Started() || line != "abc" || typed != 1 || d.TalkingSide() != 1 || d.ActiveSide() != 1 {
		t.Errorf("started %v, %q typed %d, talking %d, active %d; want abc typed 1 by side 1", d.Started(), line, typed, d.TalkingSide(), d.ActiveSide())
	}
	if tags := d.AppliedTags(); len(tags) != 1 || tags[0].Param != "name" || tags[0].Side != 1 {
		t.Errorf("tags %+v, want the name of side 1", tags)
	}
	d.Step(false, false)
	if len(d.AppliedTags()) != 0 {
		t.Error("a tag acted twice")
	}
	d.Step(false, false) // "abc" is typed and its switch time passed
	d.Step(false, false)
	if _, typed := d.Text(1); typed == 0 {
		t.Error("the text of side 1 went while side 2 talks")
	}
	if line, typed := d.Text(2); line != "de" || typed != 1 || d.TalkingSide() != 2 {
		t.Errorf("side 2 shows %q typed %d, want de typed 1", line, typed)
	}
	d.Step(false, false) // typed whole: on to the next line of the same side
	if line, _ := d.Text(2); line != "" {
		t.Errorf("side 2 still shows %q when its own next line comes", line)
	}
}

func TestDialogue_AClearedLineIsTypedAtOnce(t *testing.T) {
	info := DialogueInfo{StartTime: 1, EndTime: 1, SwitchTime: 10, SkipTime: 1000, TextDelay: [2]int{1, 1}}
	d := NewDialogue(info, []string{"<p1>a<clear=1>bcdef"}, nil)
	d.Step(false, false)
	if line, typed := d.Text(1); line != "" || typed != 0 || d.TalkingSide() != 0 {
		t.Errorf("shows %q typed %d, talking %d; want nothing", line, typed, d.TalkingSide())
	}
}
