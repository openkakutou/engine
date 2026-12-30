package evaluator

import (
	"fmt"
	"slices"
	"strings"
)

// assertFlagNames are every AssertSpecial flag Ikemen GO accepts
// (compiler_functions.go:120-300, commit 54d4148a), in its order; a flag's
// bit is its index.
var assertFlagNames = [...]string{
	"intro", "invisible", "noairguard", "noautoturn", "nocrouchguard", "nojugglecheck", "noshadow",
	"nostandguard", "nowalk", "unguardable", "globalnoshadow", "nobardisplay", "nobg", "nofg", "noko",
	"nokoslow", "nokosnd", "nomusic", "roundnotover", "timerfreeze", "animatehitpause", "animfreeze",
	"autoguard", "drawunder", "noaibuttonjam", "noaicheat", "noailevel", "noairjump", "nobrake",
	"nocombodisplay", "nocornerpush", "nocrouch", "nodizzypointsdamage", "nofacedisplay", "nofacep2",
	"nofallcount", "nofalldefenceup", "nofallhitflag", "nofastrecoverfromliedown", "nogetupfromliedown",
	"noguardbardisplay", "noguarddamage", "noguardko", "noguardpointsdamage", "nohardcodedkeys",
	"nohitdamage", "noinput", "nointroreset", "nojump", "nokofall", "nokovelocity", "nolifebaraction",
	"nolifebardisplay", "nomakedust", "nonamedisplay", "nopowerbardisplay", "noredlifedamage", "noscore",
	"nostand", "nostunbardisplay", "noturntarget", "nowinicondisplay", "postroundinput",
	"projtypecollision", "runfirst", "runlast", "sizepushonly", "nodestroyself", "camerafreeze",
	"notimedisplay", "globalnoko", "roundnotskip", "roundfreeze", "skipfightdisplay", "skipkodisplay",
	"skiprounddisplay", "skipwindisplay",
}

// AssertFlags is the set of AssertSpecial flags a fighter's states asserted
// (Ikemen GO c.assertFlag and sys.specialFlag), one bit per assertFlagNames
// entry.
type AssertFlags [2]uint64

// assertFlagIndexes memoizes assertFlagIndex by the text asked for, which comes from
// the engine's code or a character's files; -1 is no flag. Unsynchronized:
// single-threaded engine.
var assertFlagIndexes = map[string]int{}

// assertFlagIndex is name's bit (any case), ok false for a flag Ikemen GO
// does not know.
func assertFlagIndex(name string) (index int, ok bool) {
	index, known := assertFlagIndexes[name]
	if !known {
		index = slices.IndexFunc(assertFlagNames[:], func(flag string) bool { return strings.EqualFold(strings.TrimSpace(name), flag) })
		assertFlagIndexes[name] = index
	}
	return index, index >= 0
}

// passingFlags are those nothing keeps from one tick to the next: the ones of the whole match
// (sys.specialFlag, char.go:117-137), the ones of the run order, reset as it is made
// (char.go:14059-14062), and animatehitpause (12412).
var passingFlags = flagSet("globalnoko", "globalnoshadow", "intro", "nobardisplay", "nobg", "nofg", "nokoslow", "nokosnd",
	"nomusic", "roundnotover", "timerfreeze", "camerafreeze", "notimedisplay", "roundfreeze", "roundnotskip",
	"skipfightdisplay", "skipkodisplay", "skiprounddisplay", "skipwindisplay", "runfirst", "runlast", "animatehitpause")

// ownRunFlags are the passing flags that are a fighter's own all the same.
var ownRunFlags = flagSet("runfirst", "runlast", "animatehitpause")

// OfTheMatch reports that the flag name is one of the whole match (sys.specialFlag), not of a fighter.
func OfTheMatch(name string) bool { return passingFlags.Has(name) && !ownRunFlags.Has(name) }

func flagSet(names ...string) (set AssertFlags) {
	for _, name := range names {
		if err := set.Set(name, true); err != nil {
			panic(err)
		}
	}
	return set
}

// AssertFlagSet is a set of flags of known names.
func AssertFlagSet(names ...string) AssertFlags { return flagSet(names...) }

// With is f and other together.
func (f AssertFlags) With(other AssertFlags) AssertFlags {
	return AssertFlags{f[0] | other[0], f[1] | other[1]}
}

// KeptInHitPause are the flags of f that a WinMUGEN character's hit pause keeps
// (char.go:12423-12434).
func (f AssertFlags) KeptInHitPause() AssertFlags {
	return AssertFlags{f[0] &^ passingFlags[0], f[1] &^ passingFlags[1]}
}

// Set asserts the flag name (on true) or clears it; an unknown name is an
// error, "Invalid AssertSpecial flag" in Ikemen GO.
func (f *AssertFlags) Set(name string, on bool) error {
	i, ok := assertFlagIndex(name)
	if !ok {
		return fmt.Errorf("invalid AssertSpecial flag %q", name)
	}
	bit := uint64(1) << (i % 64)
	if on {
		f[i/64] |= bit
		return nil
	}
	f[i/64] &^= bit
	return nil
}

// Has reports whether the flag name (any case) is asserted.
func (f AssertFlags) Has(name string) bool {
	if f == (AssertFlags{}) {
		return false
	}
	i, ok := assertFlagIndex(name)
	return ok && f.has(i)
}

// has reports whether the flag of that index is asserted.
func (f AssertFlags) has(i int) bool { return f[i/64]&(uint64(1)<<(i%64)) != 0 }

// flagNoAILevel is the flag the AILevel trigger reads.
var flagNoAILevel, _ = assertFlagIndex("noailevel")
