package enginetest

import (
	"fmt"
	"math"
	"reflect"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/debug"
)

// comparison compares two values field by field, through what they point to, and keeps the pairs
// of pointers it followed, so a value that points back to itself is compared once.
type comparison struct {
	seen map[[2]uintptr]bool
}

// difference returns the path to the first value in which a and b differ, the path of a extended
// by a field, an index or a key, and whether they differ. Numbers differ by their bits, so a
// negative zero differs from a zero and a NaN equals itself. A value outside the timeline differs
// in nothing.
func (c *comparison) difference(path string, a, b reflect.Value) (string, bool) {
	if untimed[a.Type()] {
		return path, false
	}

	switch a.Kind() {
	case reflect.Bool:
		return path, a.Bool() != b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return path, a.Int() != b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return path, a.Uint() != b.Uint()
	case reflect.Float32, reflect.Float64:
		return path, math.Float64bits(a.Float()) != math.Float64bits(b.Float())
	case reflect.Complex64, reflect.Complex128:
		x, y := a.Complex(), b.Complex()
		return path, math.Float64bits(real(x)) != math.Float64bits(real(y)) || math.Float64bits(imag(x)) != math.Float64bits(imag(y))
	case reflect.String:
		return path, a.String() != b.String()
	case reflect.Array:
		return c.elements(path, a, b)
	case reflect.Slice:
		if a.Len() != b.Len() {
			return path, true
		}
		return c.elements(path, a, b)
	case reflect.Struct:
		for i := range a.NumField() {
			if found, ok := c.difference(path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i)); ok {
				return found, true
			}
		}
		return path, false
	case reflect.Map:
		return c.entries(path, a, b)
	case reflect.Pointer:
		return c.pointees(path, a, b)
	case reflect.Interface:
		return c.dynamic(path, a, b)
	default:
		return path, false
	}
}

// elements returns the path to the first element in which the arrays or the slices of one length
// differ, and whether one does.
func (c *comparison) elements(path string, a, b reflect.Value) (string, bool) {
	for i := range a.Len() {
		if found, ok := c.difference(fmt.Sprintf("%s[%d]", path, i), a.Index(i), b.Index(i)); ok {
			return found, true
		}
	}

	return path, false
}

// entries returns the path to the first entry in which the maps differ, a key one holds and the
// other does not or a value, and whether one does.
func (c *comparison) entries(path string, a, b reflect.Value) (string, bool) {
	if a.Len() != b.Len() {
		return path, true
	}

	iterator := a.MapRange()
	for iterator.Next() {
		entry := fmt.Sprintf("%s[%v]", path, iterator.Key())
		other := b.MapIndex(iterator.Key())
		if !other.IsValid() {
			return entry, true
		}
		if found, ok := c.difference(entry, iterator.Value(), other); ok {
			return found, true
		}
	}

	return path, false
}

// pointees returns the path to the first value in which what the pointers point to differs, and
// whether it does: a nil pointer differs from any other, and a pair of pointers followed before
// differs in nothing more.
func (c *comparison) pointees(path string, a, b reflect.Value) (string, bool) {
	if a.IsNil() || b.IsNil() {
		return path, a.IsNil() != b.IsNil()
	}

	pair := [2]uintptr{a.Pointer(), b.Pointer()}
	if c.seen[pair] {
		return path, false
	}
	c.seen[pair] = true

	return c.difference(path, a.Elem(), b.Elem())
}

// dynamic returns the path to the first value in which what the interfaces hold differs, and
// whether it does: a nil interface differs from any other, and values of two types differ.
func (c *comparison) dynamic(path string, a, b reflect.Value) (string, bool) {
	if a.IsNil() || b.IsNil() {
		return path, a.IsNil() != b.IsNil()
	}
	if a.Elem().Type() != b.Elem().Type() {
		return path, true
	}

	return c.difference(path, a.Elem(), b.Elem())
}

// untimed is the types outside the timeline, left out of a comparison: what a scene draws through,
// which holds the frame it was aimed in, the services of the engine, whose voices, files and frames
// no restore takes back, and the tools of debug, which show the ticks that ran live.
var untimed = map[reflect.Type]bool{
	reflect.TypeFor[engine.Screen](): true,
	reflect.TypeFor[engine.View]():   true,
	reflect.TypeFor[engine.Canvas](): true,

	reflect.TypeFor[engine.Textures]():    true,
	reflect.TypeFor[engine.Audio]():       true,
	reflect.TypeFor[engine.Assets]():      true,
	reflect.TypeFor[engine.Screenshots](): true,
	reflect.TypeFor[engine.Window]():      true,
	reflect.TypeFor[engine.Watchers]():    true,
	reflect.TypeFor[engine.Saves]():       true,
	reflect.TypeFor[engine.Shared]():      true,

	reflect.TypeFor[debug.Console]():  true,
	reflect.TypeFor[debug.Overlay]():  true,
	reflect.TypeFor[debug.Loop]():     true,
	reflect.TypeFor[debug.Rebuild]():  true,
	reflect.TypeFor[debug.Reporter](): true,
}
