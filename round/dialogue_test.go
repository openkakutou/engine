package round

import "testing"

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
	if got := ticksOf(NewDialogue(info, []string{"<p1>ab"}, false, nil)); got != 11 {
		t.Errorf("active for %d ticks, want 11", got)
	}
}

// A <wait=3> after the first character of a side 2 line (delay 1) holds the typing
// three ticks (motif.go:4697-4703, 4548-4568): start 1, typing "a" at tick 1 where
// the wait starts, the wait ticks 2-4, "b" typed at 5, switch 2 at 6, the end count
// at 7, and 8 finishes (end 1).
func TestDialogue_AWaitTagHoldsTheTyping(t *testing.T) {
	info := DialogueInfo{StartTime: 1, EndTime: 1, SwitchTime: 2, SkipTime: 1000, TextDelay: [2]int{2, 1}}
	if got := ticksOf(NewDialogue(info, []string{"<p2>a<wait=3>b"}, false, nil)); got != 8 {
		t.Errorf("active for %d ticks, want 8", got)
	}
}

// The cancel keys end it at once, the skip key (after SkipTime) types the line
// whole and then goes on to the next one.
func TestDialogue_CancelEndsItAndSkipTypesTheLineAndThenSwitches(t *testing.T) {
	info := DialogueInfo{StartTime: 1, EndTime: 1, SwitchTime: 1000, SkipTime: 2, TextDelay: [2]int{50, 50}}
	d := NewDialogue(info, []string{"<p1>a long line of text", "<p2>b"}, false, nil)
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

func TestParseDialogueLine_SideTextAndWaitOffsets(t *testing.T) {
	l := parseDialogueLine(`<p2><p2face = self, 9000, 1>Hi<wait=30> you <wait=5>`)
	if l.side != 2 || l.text != "Hi you" {
		t.Errorf("side %d text %q, want 2 and %q", l.side, l.text, "Hi you")
	}
	if len(l.waits) != 2 || l.waits[2][0] != 30 || l.waits[7][0] != 5 {
		t.Errorf("waits %v, want 30 at 2 and 5 at 7", l.waits)
	}
}
