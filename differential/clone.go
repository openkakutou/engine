package differential

import (
	"reflect"
	"unsafe"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/combat"
	"github.com/openkakutou/engine/v2/evaluator"
)

// sharedTypes are what a match reads and never writes: a copy keeps them.
var sharedTypes = map[reflect.Type]bool{
	reflect.TypeOf(engine.FighterProgram{}):              true,
	reflect.TypeOf(&evaluator.Constants{}):               true,
	reflect.TypeOf(cns.Controller{}):                     true,
	reflect.TypeOf(&combat.HitDefParams{}):               true,
	reflect.TypeOf(evaluator.Context{}.Anims):            true,
	reflect.TypeOf((*evaluator.StateLookup)(nil)).Elem(): true,
	reflect.TypeOf([2]loaded{}):                          true,
	reflect.TypeOf(map[soundID]bool{}):                   true,
}

// copyOf is the match as it is now, to be played on without changing d: the
// engine has no copy of a match in progress, so it is made field by field.
func (d *duel) copyOf() *duel {
	copier := copier{copies: map[address]reflect.Value{}}
	copied := copier.copyValue(reflect.ValueOf(d)).Interface().(*duel)
	copied.runner.EndsMatch = copied.endsMatch
	return copied
}

// copier copies a value with what it points to; copies keeps the copy of each
// address, so that two pointers to one value still are, and a slice that one of its
// own elements holds ends.
type copier struct {
	copies map[address]reflect.Value
}

// address is where a pointer or a slice points, as what.
type address struct {
	at     unsafe.Pointer
	length int
	typ    reflect.Type
}

func (c copier) copyValue(from reflect.Value) reflect.Value {
	to := reflect.New(from.Type()).Elem()
	c.copyInto(to, from)
	return to
}

// copyInto copies from into to, which is addressable.
func (c copier) copyInto(to, from reflect.Value) {
	if sharedTypes[from.Type()] || isPlain(from.Type()) {
		to.Set(from)
		return
	}
	switch from.Kind() {
	case reflect.Pointer:
		if from.IsNil() {
			return
		}
		at := address{at: from.UnsafePointer(), typ: from.Type()}
		known, seen := c.copies[at]
		if seen {
			to.Set(known)
			return
		}
		target := reflect.New(from.Type().Elem())
		c.copies[at] = target
		c.copyInto(target.Elem(), from.Elem())
		to.Set(target)
	case reflect.Slice:
		if from.IsNil() {
			return
		}
		at := address{at: from.UnsafePointer(), length: from.Len(), typ: from.Type()}
		known, seen := c.copies[at]
		if seen {
			to.Set(known)
			return
		}
		to.Set(reflect.MakeSlice(from.Type(), from.Len(), from.Len()))
		c.copies[at] = reflect.ValueOf(to.Interface())
		for i := range from.Len() {
			c.copyInto(to.Index(i), from.Index(i))
		}
	case reflect.Array:
		for i := range from.Len() {
			c.copyInto(to.Index(i), from.Index(i))
		}
	case reflect.Map:
		if from.IsNil() {
			return
		}
		to.Set(reflect.MakeMapWithSize(from.Type(), from.Len()))
		for entries := from.MapRange(); entries.Next(); {
			to.SetMapIndex(c.copyValue(entries.Key()), c.copyValue(entries.Value()))
		}
	case reflect.Interface:
		if !from.IsNil() {
			to.Set(c.copyValue(from.Elem()))
		}
	case reflect.Struct:
		addressable := from
		if !from.CanAddr() {
			addressable = reflect.New(from.Type()).Elem()
			addressable.Set(from)
		}
		for i := range from.NumField() {
			c.copyInto(open(to.Field(i)), open(addressable.Field(i)))
		}
	default:
		// A function: the hooks of a turn, which each turn sets again.
		to.Set(from)
	}
}

// open is a field, exported or not, that can be read and set.
func open(field reflect.Value) reflect.Value {
	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
}

var plainTypes = map[reflect.Type]bool{}

// isPlain reports a type that holds no pointer: its values are copied as they are.
func isPlain(typ reflect.Type) bool {
	plain, known := plainTypes[typ]
	if known {
		return plain
	}
	plain = holdsNoPointer(typ)
	plainTypes[typ] = plain
	return plain
}

func holdsNoPointer(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return false
	case reflect.Array:
		return isPlain(typ.Elem())
	case reflect.Struct:
		for i := range typ.NumField() {
			if !isPlain(typ.Field(i).Type) {
				return false
			}
		}
	}
	return true
}
