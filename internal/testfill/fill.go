// Package testfill fills a value with data, for the tests that check that a
// copy of a struct carries every field (backlog item 110).
package testfill

import "reflect"

// NonZero gives every settable field of v a value that is not zero and,
// for numbers, differs from the others: v is then a snapshot with everything
// in it. Slices and maps get one element, pointers point to a filled value,
// and nesting stops three levels down.
func NonZero(v reflect.Value, counter *int, depth int) {
	if depth > 3 || !v.CanSet() {
		return
	}
	*counter++
	n := *counter
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(n%100 + 1))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(uint64(n%100 + 1))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(float64(n) + 0.5)
	case reflect.String:
		v.SetString("s")
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			NonZero(v.Index(i), counter, depth+1)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			NonZero(v.Field(i), counter, depth+1)
		}
	case reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 1, 1)
		NonZero(s.Index(0), counter, depth+1)
		v.Set(s)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		NonZero(k, counter, depth+1)
		NonZero(e, counter, depth+1)
		m.SetMapIndex(k, e)
		v.Set(m)
	case reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		NonZero(p.Elem(), counter, depth+1)
		v.Set(p)
	}
}
