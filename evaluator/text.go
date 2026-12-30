package evaluator

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// TextMax is how many texts a fighter and its helpers may show (TextMax, v1.0.0, resources/defaultConfig.ini:119).
const TextMax = 128

// TextFont names a font of a text: number No of the character's own (Source ""), of the lifebar ("f") or of the
// screenpack ("m"). A negative No is Ikemen GO's debug font.
type TextFont struct {
	Source string
	No     int
}

// Text is a text a Text controller shows on the screen (TextSprite, Ikemen GO v1.0.0, font.go:759-1452). Its places,
// speeds and scale are in a space 320 wide as the screen, whatever the character's localcoord. Only the picture has it:
// no trigger reads one.
type Text struct {
	ID         int
	RemoveTime int
	LayerNo    int
	Font       TextFont
	Bank       int
	// Align is 1 for a text that starts at Pos, 0 for one centred on it, -1 for one that ends there.
	Align int
	// Spacing is what is added between the letters and between the lines, in the font's own pixels.
	Spacing [2]float64
	// Delay is the ticks between two letters that appear, 0 for all at once; Ticks is how long the text has been shown.
	Delay float64
	Ticks int
	// Text is written out: its tabs are four spaces, and "\n" ends a line.
	Text string
	// Template and Params are what Text was written from, for the ModifyText that changes one of them.
	Template string
	Params   []any
	Pos      [2]float64
	// Moved is how far the velocity took it from Pos.
	Moved, Vel, MaxDist, Friction, Accel [2]float64
	Angle, XAngle, YAngle                float64
	// Projection is 0 orthographic, 1 perspective, 2 perspective2.
	Projection  int
	FocalLength float64
	// Scale is that of the font's pixels. ScaleOver tells, for each axis, whose localcoord width it is still to be
	// divided by: that of the lifebar ("f") or of the screenpack ("m") the font was from, "" for none.
	Scale        [2]float64
	ScaleOver    [2]string
	Color        [4]int
	XShear       float64
	HideWithBars bool
	PalFX        PalFX
	// space is the ratio of the space its places are written in to the common one.
	space float64
	// ratio is what the next scale given is multiplied by, over whose width (TextSprite.scaleRatio).
	ratio     float64
	ratioOver string
}

// NewText is the text a Text controller starts from (loadDefaults, font.go:808-835), written in a space of ratio scl
// to the common one.
func NewText(scl float64) Text {
	t := Text{
		ID: -1, RemoveTime: 1, Font: TextFont{No: -1}, Align: 1, Friction: [2]float64{1, 1}, Scale: [2]float64{1, 1},
		Color: [4]int{255, 255, 255, 255}, PalFX: NewPalFX(0), space: scl, ratio: 1,
	}
	t.PalFX.Age = -1
	return t
}

// SetSpace has what is set from now on written in a space width wide (SetLocalcoordChar, font.go:868-889).
func (t *Text) SetSpace(width int) {
	if width > 0 {
		t.space = float64(float32(320) / float32(width))
	}
}

// Space is the ratio of the space it is written in to the common one.
func (t *Text) Space() float64 { return t.space }

// SetRatio has the scales given from now on fit the text's font in a space width wide, for a character whose own is own
// wide (scaleRatio, bytecode.go:13775-13780, 13878-13890).
func (t *Text) SetRatio(width, own float64) {
	t.ratio, t.ratioOver = 1, ""
	switch {
	case t.Font.No < 0:
	case t.Font.Source != "":
		t.ratio, t.ratioOver = width, t.Font.Source
	case own > 0:
		t.ratio = width / own
	}
}

// SetScale gives the scale of the axis, 0 across and 1 down.
func (t *Text) SetScale(axis int, scale float64) {
	t.Scale[axis] = scale * t.space * t.ratio
	t.ScaleOver[axis] = t.ratioOver
}

// textBreaks writes out the tabs and the line breaks of a text, before its letters are counted (TextSprite.draw,
// font.go:1393-1396).
var textBreaks = strings.NewReplacer("\t", "    ", `\n`, "\n")

// Format writes Text from its template and its params.
func (t *Text) Format() { t.format(t.Template) }

// FormatParams writes Text from its params alone, as one without a text is.
func (t *Text) FormatParams() { t.format("%v") }

func (t *Text) format(template string) {
	t.Text = textBreaks.Replace(FormatC(template, t.Params))
}

// textAtRest is the speed under which friction stops a text.
const textAtRest = 0.1

// step moves the text a tick (TextSprite.Update, font.go:1319-1370).
// shortcut: Ikemen GO compares the speed at rest in pixels of its own screen, 320 wide in 4:3 only; upgrade when a wide
// screen shows a text that stops at another tick.
func (t *Text) step() {
	t.Ticks++
	t.PalFX.Age++
	for i := range t.Moved {
		limit := t.MaxDist[i]
		moved := t.Moved[i] + t.Vel[i]
		if (limit > 0 && moved >= limit) || (limit < 0 && moved <= limit) {
			moved = limit
			t.Vel[i] = 0
		}
		t.Moved[i] = moved
		if limit != 0 && math.Abs(moved) >= math.Abs(limit) {
			t.Vel[i] = 0
			continue
		}
		t.Vel[i] = t.Vel[i]*t.Friction[i] + t.Accel[i]
		if math.Abs(t.Vel[i]) < textAtRest && math.Abs(t.Friction[i]) < 1 {
			t.Vel[i] = 0
		}
	}
	if t.RemoveTime > 0 {
		t.RemoveTime--
	}
}

// StepTexts ends the tick of texts (charTextsUpdate, v1.0.0, system.go:3139-3163): those whose time was over leave, the
// others move. The list handed in stays as it was.
func StepTexts(texts []Text) []Text {
	if len(texts) == 0 {
		return nil
	}
	var kept []Text
	for _, t := range texts {
		if t.RemoveTime == 0 {
			continue
		}
		t.step()
		kept = append(kept, t)
	}
	return kept
}

// Shown is how many bytes of Text show, one more each Delay (TextSprite.draw, font.go:1399-1409).
func (t *Text) Shown() int {
	if t.Delay <= 0 {
		return len(t.Text)
	}
	return min(max(int((float64(t.Ticks)+t.Delay)/t.Delay), 0), len(t.Text))
}

// EachText calls do with every text of the id, or of any for -1, or with the one at index among them, and tells whether
// there was one (getMultipleTexts, v1.0.0, char.go:7220-7251). The list is made anew: the tick before keeps its own.
func (c *Context) EachText(id, index int, do func(t *Text)) bool {
	c.Texts = slices.Clone(c.Texts)
	found := 0
	reached := false
	for i := range c.Texts {
		t := &c.Texts[i]
		if id != -1 && t.ID != id {
			continue
		}
		if index < 0 || found == index {
			do(t)
			reached = true
		}
		found++
	}
	return reached
}

// numText is how many texts of the id the fighter shows, or of any for -1 (numText, v1.0.0, char.go:5715-5725).
func (c *Context) numText(id int) int {
	count := 0
	for i := range c.Texts {
		if id == -1 || c.Texts[i].ID == id {
			count++
		}
	}
	return count
}

// AddText shows one more text, unless there are TextMax.
// shortcut: Ikemen GO counts those of the player and of its helpers together.
func (c *Context) AddText(t Text) {
	if c.TextsFull() {
		return
	}
	c.Texts = append(slices.Clone(c.Texts), t)
}

// TextsFull tells that no more text can be shown.
func (c *Context) TextsFull() bool { return len(c.Texts) >= TextMax }

// RemoveTexts takes away the texts of the id, or of any for a negative one, or the one at index among them (removeText,
// v1.0.0, char.go:7253-7281).
func (c *Context) RemoveTexts(id, index int) {
	found := 0
	c.Texts = slices.DeleteFunc(slices.Clone(c.Texts), func(t Text) bool {
		if id >= 0 && t.ID != id {
			return false
		}
		found++
		return index < 0 || found-1 == index
	})
}

// undefinedText writes an undefined value.
type undefinedText struct{}

func (undefinedText) Format(s fmt.State, _ rune) { fmt.Fprint(s, "(Undefined)") }

// Printed is the value as a text prints it: a whole number, one with decimals, or undefined (ToAny, v1.0.0,
// bytecode.go:1128-1136).
func (v Value) Printed() any {
	switch v.Kind {
	case KindUndefined:
		return undefinedText{}
	case KindFloat:
		return float32(v.Number)
	}
	return toInt32(v)
}

// FormatC writes values into a C format (OldSprintf, v1.0.0, common.go:700-753): %i and %u are %d, the lengths h, l and
// L are dropped, and the values past the last verb too. A missing one prints as Go prints it, as in Ikemen GO.
func FormatC(format string, values []any) string {
	var out strings.Builder
	verbs := 0
	for i := 0; i < len(format); i++ {
		out.WriteByte(format[i])
		if format[i] != '%' {
			continue
		}
		i++
		start := i
		for i < len(format) && strings.IndexByte(" 0-+#", format[i]) >= 0 {
			i++
		}
		i = afterDigits(format, i)
		if i < len(format) && format[i] == '.' {
			i = afterDigits(format, i+1)
		}
		out.WriteString(format[start:i])
		if i < len(format) && strings.IndexByte("hlL", format[i]) >= 0 {
			i++
		}
		if i >= len(format) {
			break
		}
		verb := format[i]
		if verb == '%' {
			out.WriteByte(verb)
			continue
		}
		verbs++
		if verb == 'i' || verb == 'u' {
			verb = 'd'
		}
		out.WriteByte(verb)
	}
	return fmt.Sprintf(out.String(), values[:min(len(values), verbs)]...)
}

// afterDigits is the index of the first byte of s from i that is not a digit.
func afterDigits(s string, i int) int {
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}
