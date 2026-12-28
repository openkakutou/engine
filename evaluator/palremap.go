package evaluator

// PalRemap is one palette remap in force, in the palette numbers (group,
// item) a RemapPal controller (or a helper's or explod's remappal) asked for.
// The engine does not know the sheet: whether the palettes exist, how many
// colours they have and which sprites use them is what a host resolves
// (docs/palremap.md).
//
// Source[0] is -1 for a remap of every palette of the colour count of Dest
// (Ikemen GO's forceRemapPal, char.go:9700-9733); Source[1] is then 0. Any
// other Source is the palette that is drawn with Dest.
type PalRemap struct {
	Source, Dest [2]int
}

// PalRemaps is the remaps in force on a PalFX Ikemen GO keeps in the fighter's
// palfx (remapPal, char.go:9606-9698), oldest first: the host plays them in
// order on a table of the sheet's palettes, which is nil until a first one
// applies. A request that changes nothing is not in it (invalid numbers); one
// the sheet may make useless (a palette that does not exist, another colour
// count) is, for the host to skip.
//
// A PalRemaps is never changed in place: every method returns a list of its own
// when it changes, so a copy of the state (a snapshot, a rollback) keeps the
// list it had, and nil, no allocation at all, is a fighter that never remaps.
type PalRemaps []PalRemap

// MaxPalRemaps bounds a list. A request already in it is moved to the end,
// which gives the same table (the later write of the same palette wins), so a
// character that remaps at every tick keeps a list as long as the different
// requests it makes.
// shortcut: past MaxPalRemaps different requests the oldest is dropped, which
// only differs from Ikemen GO if a later request names a missing palette and
// the dropped one was in force; upgrade when a character makes 64 different
// requests.
const MaxPalRemaps = 64

// AfterRemapPal is the list after a RemapPal controller with source and dest
// (remapPal, char.go:9606-9688; a missing second number is 0, as the
// controller reads it): both groups -1 clears, a dest group -1 is the source
// itself, a source group -1 forces the dest, any other negative number does
// nothing.
func (r PalRemaps) AfterRemapPal(source, dest [2]int) PalRemaps {
	if source[0] == -1 && dest[0] == -1 {
		return nil
	}
	if dest[0] == -1 {
		dest = source
	}
	if source[0] == -1 {
		return r.AfterForce(dest)
	}
	if source[0] < 0 || source[1] < 0 || dest[0] < 0 || dest[1] < 0 {
		return r
	}
	return r.with(PalRemap{Source: source, Dest: dest})
}

// AfterForce is the list after forceRemapPal(dest) (char.go:9700-9733), which
// helperInit and the making of an explod with ownpal call with their remappal:
// a negative dest, the {-1, 0} of a remappal not written, adds nothing.
func (r PalRemaps) AfterForce(dest [2]int) PalRemaps {
	if dest[0] < 0 || dest[1] < 0 {
		return r
	}
	return r.with(PalRemap{Source: [2]int{-1, 0}, Dest: dest})
}

// with puts remap last, once.
func (r PalRemaps) with(remap PalRemap) PalRemaps {
	if len(r) > 0 && r[len(r)-1] == remap {
		return r
	}
	out := make(PalRemaps, 0, min(len(r)+1, MaxPalRemaps))
	for _, kept := range r {
		if kept != remap {
			out = append(out, kept)
		}
	}
	if len(out) == MaxPalRemaps {
		out = out[1:]
	}
	return append(out, remap)
}

// PalRemapOp is a RemapPal that ran, for the engine to apply to the palfx it
// is for, in the order the Explod controllers ran in: Target is the slot of the
// player a redirectid names, -1 for the fighter itself (its own palfx, or the
// one it shares).
type PalRemapOp struct {
	// Target is the slot of the player, or with Serial of its helper, redirectid names; -1 without one.
	Target       int
	Serial       int
	Source, Dest [2]int
}

// QueuePalRemap records a RemapPal that ran.
func (c *Context) QueuePalRemap(op PalRemapOp) {
	c.PalRemapOps = append(c.PalRemapOps, op)
	c.ExplodSteps = append(c.ExplodSteps, ExplodStepRemap)
}
