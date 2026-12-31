//go:build comparereadings

package evaluator

// This comparison goes away with backlog item 146, which replaces the copies of the fighters.
//
// A redirection that only reads, and a trigger that reads another fighter, is read twice: through
// the copies the reader holds of the other fighters, as the engine does, and on a scratch copy of
// the reader in which each of those copies is the fighter as it stands at that instant (Real). A
// difference is gathered in a group, which names what was read, how, and when in the tick.

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const (
	// CauseDiffers is a group of readings whose two values differ.
	CauseDiffers = "the direct reading differs"
	// CauseGone is a group of readings that hold a copy of a fighter that is no longer there.
	CauseGone = "a copy has no real fighter"
)

// RealFighters is what the engine gives the comparison, set by its root package.
type RealFighters struct {
	// Opponent is the fighter of that slot and helper serial (0 for the player) as it stands now,
	// every copy it holds being a fresh one; false when there is none.
	Opponent func(slot, serial int) (Opponent, bool)
	// Moment says when in the tick a reader reads: target is the fighter read when reads is
	// ReadsTarget, nil otherwise.
	Moment func(reader *Context, target *Opponent, reads Read) string
}

// Read says which fighter a reading reads.
type Read int

const (
	// ReadsTarget is one fighter, other than the reader.
	ReadsTarget Read = iota
	// ReadsItself is the reader: a redirection that names it.
	ReadsItself
	// ReadsNone is a redirection that names a fighter that is not there.
	ReadsNone
	// ReadsSeveral is a trigger that reads the fighters of the match, not one of them.
	ReadsSeveral
)

// NoRedirection is the redirection of a reading made by a trigger alone.
const NoRedirection = "(none)"

// Real is what the comparison reads the fighters from: nothing is compared without it.
var Real RealFighters

// CurrentMatch names the match being played in the groups; when empty, matches are numbered as
// the game time goes back.
var CurrentMatch string

// ReadingKey is what a group of readings has in common.
type ReadingKey struct {
	// Trigger is the trigger read, Redirection the redirections it is read through ("p2>root").
	Trigger, Redirection, Moment, Cause string
}

// ReadingGroup is the readings of one key.
type ReadingGroup struct {
	ReadingKey
	Count      int
	FirstMatch string
	FirstTick  int
	// Copy and Direct are the two values of the first reading (both the copy's for copies gone).
	Copy, Direct Value
	// Fields counts, for a group of differences, the fields of the fighter read that differ between
	// its copy and the fighter, and for one of copies gone, the fighters that are.
	Fields map[string]int
}

var (
	groups   = map[ReadingKey]*ReadingGroup{}
	comparer struct {
		compared   int
		lastTick   int
		matchCount int
	}
)

// flushEvery is how many readings are compared between two writings of the file named by
// COMPARE_READINGS_FILE.
const flushEvery = 1000

// ResetReadings forgets every group.
func ResetReadings() {
	groups = map[ReadingKey]*ReadingGroup{}
	comparer.compared, comparer.lastTick, comparer.matchCount = 0, 0, 0
}

// ReadingGroups are the groups, the largest first.
func ReadingGroups() []ReadingGroup {
	out := make([]ReadingGroup, 0, len(groups))
	for _, g := range groups {
		out = append(out, *g)
	}
	slices.SortFunc(out, func(a, b ReadingGroup) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return strings.Compare(fmt.Sprint(a.ReadingKey), fmt.Sprint(b.ReadingKey))
	})
	return out
}

// WriteReadings writes the groups as a table, the largest first.
func WriteReadings(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "readings compared: %d (triggers with no redirection: one in %d, the others: one in %d, 0 for none), groups: %d\n",
		comparer.compared, listedReadings.every, otherReadings.every, len(groups)); err != nil {
		return err
	}
	for _, g := range ReadingGroups() {
		_, err := fmt.Fprintf(w, "%9d  %-28s %-14s %-40s %s\n          first: %s tick %d, copy %v, direct %v; fields: %s\n",
			g.Count, g.Trigger, g.Redirection, g.Moment, g.Cause, g.FirstMatch, g.FirstTick, g.Copy, g.Direct, fieldsText(g.Fields))
		if err != nil {
			return err
		}
	}
	return nil
}

func fieldsText(fields map[string]int) string {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(cmp.Compare(fields[b], fields[a]), strings.Compare(a, b)) })
	for i, name := range names {
		names[i] = fmt.Sprintf("%s x%d", name, fields[name])
	}
	return strings.Join(names, ", ")
}

// flush writes the groups to the file the environment names, if it does: a run of many matches has
// no end the comparison hears of, so it is written at each difference and every flushEvery readings.
func flush() {
	path := os.Getenv("COMPARE_READINGS_FILE")
	if path == "" {
		return
	}
	file, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "comparereadings:", err)
		return
	}
	defer file.Close()
	if err := WriteReadings(file); err != nil {
		fmt.Fprintln(os.Stderr, "comparereadings:", err)
	}
}

// comparing is set while the second reading runs, which makes none; nested counts the compared
// readings in progress, inside which no other is compared: only the outermost is.
var (
	comparing bool
	nested    int
)

// sampler lets one reading in every of those it is asked about be compared; none when every is 0.
type sampler struct{ every, asked int }

func (s *sampler) due() bool {
	if s.every == 0 {
		return false
	}
	s.asked++
	return s.asked%s.every == 0
}

// The readings of triggers with no redirection are compared one in every N of the triggers that
// read another fighter (readsOthers), set by COMPARE_READINGS_EVERY (default 1), and one in every N
// of the other triggers, set by COMPARE_READINGS_OTHERS_EVERY (default none): a run with the second
// finds the triggers readsOthers forgets.
var (
	listedReadings = sampler{every: everyOf("COMPARE_READINGS_EVERY", 1)}
	otherReadings  = sampler{every: everyOf("COMPARE_READINGS_OTHERS_EVERY", 0)}
)

func everyOf(variable string, byDefault int) int {
	n, err := strconv.Atoi(os.Getenv(variable))
	if err != nil || n < 0 {
		return byDefault
	}
	return n
}

// readsOthers are the triggers that read a fighter other than the reader from the copies the
// reader holds (Context.P2, Players, Helpers, Root, Parent, Targets), directly or through
// hasP2, numEnemy, presentSlots, rootAt, charOf, helperOfID, descendant, OfID, idOfRef.
var readsOthers = map[string]bool{
	"p2stateno": true, "p2life": true, "p2statetype": true, "p2movetype": true, "p2name": true,
	"p3name": true, "p4name": true, "p5name": true, "p6name": true, "p7name": true, "p8name": true,
	"p2dist": true, "p2bodydist": true, "parentdist": true, "rootdist": true, "parentexist": true,
	"numenemy": true, "numtarget": true, "numhelper": true, "numplayer": true,
	"id": true, "lastplayerid": true, "index": true, "gethitvar": true, "explodvar": true,
	"helperindexexist": true, "playeridexist": true, "playernoexist": true, "playerindexexist": true,
	"clsnoverlap": true, "projclsnoverlap": true,
}

// compareOutermost reads, and when the reading is the outermost and is asked for, reads it again where
// fighter says the fighters stand and gathers the difference. It is a readFunc as read is.
func compareOutermost(key ReadingKey, due func() bool, fighter func(*Context) (*Opponent, Read), read readFunc) readFunc {
	return func(ctx *Context) Value {
		if nested > 0 || comparing || redirectDepth > 0 || Real.Opponent == nil || !due() {
			return read(ctx)
		}
		nested++
		v := read(ctx)
		nested--
		compareReading(ctx, read, v, key, fighter)
		return v
	}
}

// compared is read, which reads through a redirection n, with a second reading when it is the
// outermost one.
func compared(n redirectNode, index code, read readFunc) readFunc {
	redirection, trigger := describeReading(n)
	key := ReadingKey{Trigger: trigger, Redirection: redirection}
	fighter := func(ctx *Context) (*Opponent, Read) {
		target, self := redirectTarget(n, index.read(ctx).Int(), ctx)
		return fighterRead(target, self)
	}
	return compareOutermost(key, func() bool { return true }, fighter, read)
}

// comparedTrigger is the code c of node n, whose read is compared when n is a trigger.
func comparedTrigger(n node, c code) code {
	name := triggerOf(n)
	if name == "" || c.read == nil || c.constant {
		return c
	}
	_, trigger := describeReading(n)
	key := ReadingKey{Trigger: trigger, Redirection: NoRedirection}
	sample := &otherReadings
	if readsOthers[name] {
		sample = &listedReadings
	}
	c.read = compareOutermost(key, sample.due, triggerFighter(name), c.read)
	return c
}

// triggerOf is the trigger a node reads, without its axis: "" for a node that is not one. A
// comparison of a type or a name is read whole, as the trigger.
func triggerOf(n node) string {
	switch t := n.(type) {
	case identifierNode:
		return t.name
	case callNode:
		return t.name
	case componentNode:
		return t.name
	case binaryNode:
		if trigger, _, isType := typeComparison(t); isType {
			return trigger
		}
		if name, _, redirect, isName := nameComparison(t); isName && redirect == nil && (t.op == "=" || t.op == "!=") {
			return name
		}
	}
	return ""
}

// triggerFighter is the fighter a trigger reads, when it reads one; else several.
func triggerFighter(name string) func(*Context) (*Opponent, Read) {
	var of func(*Context) *Opponent
	switch name {
	case "p2stateno", "p2life", "p2statetype", "p2movetype", "p2name", "p2dist", "p2bodydist":
		of = func(ctx *Context) *Opponent {
			if !ctx.hasP2() {
				return nil
			}
			return &ctx.P2
		}
	case "parentdist":
		of = func(ctx *Context) *Opponent { return ifValid(&ctx.Parent) }
	case "rootdist":
		of = func(ctx *Context) *Opponent { return ifValid(&ctx.Root) }
	default:
		return func(*Context) (*Opponent, Read) { return nil, ReadsSeveral }
	}
	return func(ctx *Context) (*Opponent, Read) { return fighterRead(of(ctx), false) }
}

// fighterRead is the fighter target, as a copy, with what it is of the reader.
func fighterRead(target *Opponent, self bool) (*Opponent, Read) {
	switch {
	case self:
		return nil, ReadsItself
	case target == nil:
		return nil, ReadsNone
	}
	held := *target
	return &held, ReadsTarget
}

// describeReading is the redirections n goes through and the trigger it reads at the end.
func describeReading(n node) (redirection, trigger string) {
	var kinds []string
	for {
		r, ok := n.(redirectNode)
		if !ok {
			break
		}
		kinds = append(kinds, r.kind)
		n = r.inner
	}
	switch t := n.(type) {
	case identifierNode:
		trigger = t.name
	case callNode:
		trigger = t.name
	case componentNode:
		trigger = fmt.Sprintf("%s %c", t.name, t.axis)
	default:
		trigger = triggerOf(n)
		if trigger == "" {
			trigger = fmt.Sprintf("%T", n)
		}
	}
	return strings.Join(kinds, ">"), trigger
}

func compareReading(ctx *Context, read readFunc, copied Value, key ReadingKey, fighter func(*Context) (*Opponent, Read)) {
	comparing = true
	defer func() {
		comparing = false
		clear(asked)
	}()
	comparer.compared++
	followMatches(ctx)
	if comparer.compared%flushEvery == 0 {
		defer flush()
	}
	target, reads := fighter(ctx)
	key.Moment = Real.Moment(ctx, target, reads)
	scratch := *ctx
	gone := useRealFighters(&scratch, ctx)
	if len(gone) > 0 && key.Redirection != NoRedirection {
		key.Cause = CauseGone
		record(ctx, key, copied, copied, gone)
		return
	}
	runner := redirectRunner
	direct := read(&scratch)
	redirectRunner = runner
	if sameValue(copied, direct) {
		return
	}
	key.Cause = CauseDiffers
	var fields []string
	if target != nil {
		if real, ok := realOnce(target.Team.Slot, target.HelperSerial); ok {
			fields = differingFields(reflect.ValueOf(*target), reflect.ValueOf(real), "")
		}
	}
	record(ctx, key, copied, direct, fields)
}

func sameValue(a, b Value) bool {
	return a == b || (a.Kind == b.Kind && math.IsNaN(a.Number) && math.IsNaN(b.Number))
}

// useRealFighters puts in scratch, a copy of ctx, the fighters as they stand in place of every copy
// ctx holds of another, and names the copies that have no fighter any more.
func useRealFighters(scratch, ctx *Context) (gone []string) {
	swap := func(o *Opponent, slot, serial int) {
		if !o.Valid {
			return
		}
		if real, ok := realOnce(slot, serial); ok {
			*o = real
			return
		}
		gone = append(gone, nameOf(slot, serial))
	}
	swap(&scratch.P2, ctx.P2.Team.Slot, ctx.P2.HelperSerial)
	scratch.Players = slices.Clone(ctx.Players)
	for slot := range scratch.Players {
		swap(&scratch.Players[slot], slot, 0)
	}
	swap(&scratch.Root, ctx.Root.Team.Slot, 0)
	swap(&scratch.Parent, ctx.Parent.Team.Slot, ctx.Parent.HelperSerial)
	player, ok := realOnce(ctx.Team.Slot, 0)
	if ok {
		scratch.Helpers = player.Helpers
	}
	for _, h := range ctx.Helpers {
		listed := slices.ContainsFunc(player.Helpers, func(real Opponent) bool { return real.HelperSerial == h.HelperSerial })
		if !listed {
			gone = append(gone, nameOf(ctx.Team.Slot, h.HelperSerial))
		}
	}
	return gone
}

// realOnce is Real.Opponent, asked once of each fighter for a reading: nothing moves meanwhile.
func realOnce(slot, serial int) (Opponent, bool) {
	key := fighter{slot, serial}
	if found, ok := asked[key]; ok {
		return found.Opponent, found.ok
	}
	o, ok := Real.Opponent(slot, serial)
	asked[key] = answer{o, ok}
	return o, ok
}

type (
	fighter struct{ slot, serial int }
	answer  struct {
		Opponent
		ok bool
	}
)

// asked is what Real.Opponent said in the reading being compared.
var asked = map[fighter]answer{}

func nameOf(slot, serial int) string {
	if serial == 0 {
		return fmt.Sprintf("player of slot %d", slot)
	}
	return fmt.Sprintf("helper %d of slot %d", serial, slot)
}

// differingFields are the names of the fields of two Opponents that differ, the embedded structs
// opened.
func differingFields(a, b reflect.Value, prefix string) []string {
	var names []string
	for i := range a.NumField() {
		field := a.Type().Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			names = append(names, differingFields(a.Field(i), b.Field(i), prefix+field.Name+".")...)
			continue
		}
		if !reflect.DeepEqual(a.Field(i).Interface(), b.Field(i).Interface()) {
			names = append(names, prefix+field.Name)
		}
	}
	return names
}

// record counts a reading in the group of key.
func record(ctx *Context, key ReadingKey, copied, direct Value, fields []string) {
	defer flush()
	g := groups[key]
	if g == nil {
		g = &ReadingGroup{ReadingKey: key, FirstMatch: matchName(), FirstTick: ctx.GameTime, Copy: copied, Direct: direct, Fields: map[string]int{}}
		groups[key] = g
	}
	g.Count++
	for _, name := range fields {
		g.Fields[name]++
	}
}

// matchName is CurrentMatch, or the number of the match the game time says it is in.
func matchName() string {
	if CurrentMatch != "" {
		return CurrentMatch
	}
	return fmt.Sprintf("match %d", comparer.matchCount+1)
}

// followMatches counts a match more when the game time goes back.
func followMatches(ctx *Context) {
	if ctx.GameTime < comparer.lastTick {
		comparer.matchCount++
	}
	comparer.lastTick = ctx.GameTime
}
