package statemachine

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	RegisterController("Text", applyText)
	RegisterController("ModifyText", applyModifyText)
	RegisterController("RemoveText", applyRemoveText)
}

// textProjections are the names projection takes (paramProjection, compiler.go:6349-6367).
var textProjections = map[string]int{"orthographic": 0, "perspective": 1, "perspective2": 2}

// applyText is text.Run (v1.0.0, bytecode.go:13622-13794): one more text on the screen, of the debug font unless font
// names one, for removetime (1) ticks.
func applyText(ctrl cns.Controller, ctx *evaluator.Context) error {
	// Without room for it the parameters are not evaluated.
	if namesAnother(ctrl, ctx) || ctx.TextsFull() {
		return nil
	}
	t := evaluator.NewText(float64(ctx.Consts.RawLocalScl()))
	width, _ := ctx.Consts.Localcoord()
	id, written, err := evalOptional(ctrl, "id", ctx)
	if err != nil {
		return err
	}
	if written {
		t.ID = int(id)
	}
	w := textWriter{ctrl: ctrl, ctx: ctx, width: float64(width), own: float64(width), making: true, scale: [2]float64{1, 1}}
	if err := w.read(); err != nil {
		return err
	}
	w.apply(&t)
	t.SetRatio(w.width, w.own)
	for axis, scale := range w.scale {
		t.SetScale(axis, scale)
	}
	if t.Text == "" {
		t.FormatParams()
	}
	ctx.AddText(t)
	return nil
}

// applyModifyText is modifyText.Run (v1.0.0, bytecode.go:13803-14050): the fighter's texts of the id, all without one,
// or the one at index among them, take the parameters it writes.
func applyModifyText(ctrl cns.Controller, ctx *evaluator.Context) error {
	if namesAnother(ctrl, ctx) {
		return nil
	}
	id, index, err := textsNamed(ctrl, ctx)
	if err != nil {
		return err
	}
	// Without a text of it the parameters are not evaluated.
	if !ctx.EachText(id, index, func(*evaluator.Text) {}) {
		ctx.Warnings = append(ctx.Warnings, fmt.Sprintf("found no texts with ID %d and index %d", id, index))
		return nil
	}
	width, _ := ctx.Consts.Localcoord()
	w := textWriter{ctrl: ctrl, ctx: ctx, width: float64(width), own: float64(width)}
	if err := w.read(); err != nil {
		return err
	}
	ctx.EachText(id, index, w.apply)
	return nil
}

// applyRemoveText is removeText.Run (v1.0.0, bytecode.go:14052-14078).
func applyRemoveText(ctrl cns.Controller, ctx *evaluator.Context) error {
	if namesAnother(ctrl, ctx) {
		return nil
	}
	id, index, err := textsNamed(ctrl, ctx)
	if err != nil {
		return err
	}
	ctx.RemoveTexts(id, index)
	return nil
}

// textsNamed is the id and the index of the texts a controller is for, -1 for all.
func textsNamed(ctrl cns.Controller, ctx *evaluator.Context) (id, index int, err error) {
	id, index = -1, -1
	v, written, err := evalOptional(ctrl, "id", ctx)
	if err != nil {
		return id, index, err
	}
	if written {
		id = int(v)
	}
	v, written, err = evalOptional(ctrl, "index", ctx)
	if err != nil {
		return id, index, err
	}
	if written {
		index = int(v)
	}
	return id, index, nil
}

// namesAnother tells that redirectid gives the text to another fighter, and reports it.
// shortcut: such a text is not shown; upgrade when a character writes one (none of the collection does).
func namesAnother(ctrl cns.Controller, ctx *evaluator.Context) bool {
	if _, written := ctrl.Parameters["redirectid"]; !written {
		return false
	}
	reportUnsupported(ctx, strings.ToLower(ctrl.Type)+":redirectid")
	return true
}

// textWriter evaluates the parameters of a Text or a ModifyText once, in the order Ikemen GO reads them (textSub, v1.0.0,
// compiler_functions.go:5714-5862), then writes them into each text.
type textWriter struct {
	ctrl cns.Controller
	ctx  *evaluator.Context
	// making is a Text's: its scale is written last, with the font and the localcoord it ends with.
	making bool
	// width is that of the space the scale is written in: own, the character's, or the localcoord a Text writes.
	width, own float64
	scale      [2]float64
	steps      []func(t *evaluator.Text)
}

func (w *textWriter) apply(t *evaluator.Text) {
	for _, step := range w.steps {
		step(t)
	}
}

func (w *textWriter) then(step func(t *evaluator.Text)) {
	w.steps = append(w.steps, step)
}

// values are those of the parameter key, up to most, nil when it is not written.
func (w *textWriter) values(key string, most int) ([]evaluator.Value, error) {
	raw, written := w.ctrl.Parameters[key]
	if !written {
		return nil, nil
	}
	var values []evaluator.Value
	for i, part := range evaluator.SplitList(raw) {
		if i >= most || part == "" {
			break
		}
		v, err := evalPart(w.ctrl, key, part, w.ctx)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}

// whole has set take the whole number of the parameter key when it is written.
func (w *textWriter) whole(key string, set func(t *evaluator.Text, v int)) error {
	values, err := w.values(key, 1)
	if err != nil || len(values) == 0 {
		return err
	}
	w.then(func(t *evaluator.Text) { set(t, values[0].Int()) })
	return nil
}

// decimal has the parameter key written where field tells.
func (w *textWriter) decimal(key string, field func(t *evaluator.Text) *float64) error {
	values, err := w.values(key, 1)
	if err != nil || len(values) == 0 {
		return err
	}
	w.then(func(t *evaluator.Text) { *field(t) = values[0].Float() })
	return nil
}

// pair has the one or two numbers of the parameter key written where field tells, brought to the common space when
// spaced; a second one that is not written stays as it was.
func (w *textWriter) pair(key string, spaced bool, field func(t *evaluator.Text) *[2]float64) error {
	values, err := w.values(key, 2)
	if err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	w.then(func(t *evaluator.Text) {
		ratio := 1.0
		if spaced {
			ratio = t.Space()
		}
		for i, v := range values {
			field(t)[i] = v.Float() * ratio
		}
	})
	return nil
}

// read evaluates the parameters.
func (w *textWriter) read() error {
	reads := []func() error{
		func() error { return w.whole("removetime", func(t *evaluator.Text, v int) { t.RemoveTime = v }) },
		func() error { return w.whole("layerno", func(t *evaluator.Text, v int) { t.LayerNo = v }) },
		w.readParams, w.readText, w.readFont, w.readLocalcoord,
		func() error { return w.whole("bank", func(t *evaluator.Text, v int) { t.Bank = v }) },
		func() error { return w.whole("align", func(t *evaluator.Text, v int) { t.Align = v }) },
		func() error {
			return w.pair("textspacing", false, func(t *evaluator.Text) *[2]float64 { return &t.Spacing })
		},
		func() error { return w.decimal("textdelay", func(t *evaluator.Text) *float64 { return &t.Delay }) },
		func() error { return w.pair("pos", true, func(t *evaluator.Text) *[2]float64 { return &t.Pos }) },
		func() error { return w.pair("velocity", true, func(t *evaluator.Text) *[2]float64 { return &t.Vel }) },
		func() error {
			return w.pair("maxdist", true, func(t *evaluator.Text) *[2]float64 { return &t.MaxDist })
		},
		w.readFriction,
		func() error { return w.pair("accel", true, func(t *evaluator.Text) *[2]float64 { return &t.Accel }) },
		w.readScale,
		func() error { return w.decimal("angle", func(t *evaluator.Text) *float64 { return &t.Angle }) },
		func() error { return w.decimal("xangle", func(t *evaluator.Text) *float64 { return &t.XAngle }) },
		func() error { return w.decimal("yangle", func(t *evaluator.Text) *float64 { return &t.YAngle }) },
		w.readPalFX, w.readColor,
		func() error { return w.decimal("xshear", func(t *evaluator.Text) *float64 { return &t.XShear }) },
		w.readProjection,
		func() error {
			return w.decimal("focallength", func(t *evaluator.Text) *float64 { return &t.FocalLength })
		},
		func() error {
			return w.whole("hidewithbars", func(t *evaluator.Text, v int) { t.HideWithBars = v != 0 })
		},
	}
	for _, read := range reads {
		if err := read(); err != nil {
			return err
		}
	}
	return nil
}

// textParamsMax is how many params a text takes (compiler_functions.go:5729).
const textParamsMax = 100

func (w *textWriter) readParams() error {
	values, err := w.values("params", textParamsMax)
	if err != nil || values == nil {
		return err
	}
	params := make([]any, len(values))
	for i, v := range values {
		params[i] = v.Printed()
	}
	w.then(func(t *evaluator.Text) {
		t.Params = params
		if t.Template != "" {
			t.Format()
		}
	})
	return nil
}

func (w *textWriter) readText() error {
	raw, written := w.ctrl.Parameters["text"]
	if !written {
		return nil
	}
	// The character library takes the quotes off in a .cns and leaves them in a .zss.
	if !strings.HasPrefix(raw, `"`) || !strings.HasSuffix(raw, `"`) {
		raw = `"` + raw + `"`
	}
	// The compiler reads it as Go reads a quoted text: one it cannot read is empty (compiler_functions.go:5736-5751).
	template, err := strconv.Unquote(raw)
	if err != nil {
		template = ""
	}
	w.then(func(t *evaluator.Text) {
		t.Template = template
		t.Format()
	})
	return nil
}

// readFont reads the font: a number, after F for one of the lifebar's or M for one of the screenpack's.
// shortcut: a ModifyText that names a font nobody has gives it, where Ikemen GO keeps the one there was.
func (w *textWriter) readFont() error {
	raw, written := w.ctrl.Parameters["font"]
	if !written {
		return nil
	}
	raw = strings.ToLower(strings.TrimSpace(raw))
	var source string
	if len(raw) > 1 && (raw[0] == 'f' || raw[0] == 'm') && !isLetter(raw[1]) {
		source, raw = raw[:1], raw[1:]
	}
	v, err := evalPart(w.ctrl, "font", raw, w.ctx)
	if err != nil {
		return err
	}
	font := evaluator.TextFont{Source: source, No: v.Int()}
	w.then(func(t *evaluator.Text) {
		if font.No < 0 {
			return
		}
		t.Font = font
		if !w.making {
			// The scale there was stays, the next one given takes the ratio.
			t.SetRatio(w.own, w.own)
		}
	})
	return nil
}

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' }

func (w *textWriter) readLocalcoord() error {
	values, err := w.values("localcoord", 2)
	if err != nil || len(values) == 0 {
		return err
	}
	width := values[0].Int()
	if w.making {
		w.width = float64(width)
	}
	w.then(func(t *evaluator.Text) { t.SetSpace(width) })
	return nil
}

func (w *textWriter) readFriction() error {
	values, err := w.values("friction", 2)
	if err != nil || len(values) == 0 {
		return err
	}
	w.then(func(t *evaluator.Text) {
		// A ModifyText with one number gives 0 for the other (bytecode.go:13949-13958).
		if !w.making {
			t.Friction[1] = 0
		}
		for i, v := range values {
			t.Friction[i] = v.Float()
		}
	})
	return nil
}

func (w *textWriter) readScale() error {
	values, err := w.values("scale", 2)
	if err != nil || len(values) == 0 {
		return err
	}
	if w.making {
		for i, v := range values {
			w.scale[i] = v.Float()
		}
		return nil
	}
	w.then(func(t *evaluator.Text) {
		for axis, v := range values {
			t.SetScale(axis, v.Float())
		}
	})
	return nil
}

func (w *textWriter) readPalFX() error {
	ops, err := palFXOps(w.ctrl, w.ctx, "palfx.")
	if err != nil {
		return err
	}
	w.then(func(t *evaluator.Text) {
		running := t.PalFX.Active()
		for _, op := range ops {
			evaluator.ApplyPalFXOp(&t.PalFX, op)
			if op.Key == "time" {
				renewPalFX(&t.PalFX, running)
			}
		}
	})
	return nil
}

// renewPalFX has p last its Time from now: one that is running goes on where its sines are, as only the time is written
// (palFX.runSub, bytecode.go; PalFX.step, image.go:287-348), another starts.
// shortcut: the sines follow the age of the effect. In Ikemen GO they go on where an effect that ended left them, and
// start at 0 when they are added to one that runs; upgrade when a text pulses that way.
func renewPalFX(p *evaluator.PalFX, running bool) {
	switch {
	case !running:
		p.Age = -1
	case p.Time > 0:
		p.Time += p.Age + 1
	}
}

func (w *textWriter) readColor() error {
	values, err := w.values("color", 4)
	if err != nil || len(values) == 0 {
		return err
	}
	color := [4]int{255, 255, 255, 255}
	for i, v := range values {
		color[i] = v.Int()
	}
	w.then(func(t *evaluator.Text) { t.Color = color })
	return nil
}

func (w *textWriter) readProjection() error {
	raw, written := w.ctrl.Parameters["projection"]
	if !written {
		return nil
	}
	projection, known := textProjections[strings.ToLower(strings.TrimSpace(raw))]
	if known {
		w.then(func(t *evaluator.Text) { t.Projection = projection })
	}
	return nil
}
