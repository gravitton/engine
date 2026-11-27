package input

import (
	"slices"

	geom "github.com/gravitton/geometry"
)

// Set is a set of keys or buttons, one bit each, of a fixed size so that it is plain data. The
// zero element, the none of every enum, is never held: adding it changes nothing. The zero value
// is the empty set.
type Set[E ~uint8] struct {
	bits [4]uint64
}

// SetOf returns the set of the given elements, in any order and with any repeats.
func SetOf[E ~uint8](elements ...E) Set[E] {
	var s Set[E]
	for _, element := range elements {
		s = s.Add(element)
	}

	return s
}

// Add returns the set with the element added.
func (s Set[E]) Add(element E) Set[E] {
	if element == 0 {
		return s
	}

	s.bits[element/64] |= 1 << (element % 64)

	return s
}

// Union returns the elements in either set.
func (s Set[E]) Union(set Set[E]) Set[E] {
	for i := range s.bits {
		s.bits[i] |= set.bits[i]
	}

	return s
}

// Difference returns the elements of this set that are not in the given one.
func (s Set[E]) Difference(set Set[E]) Set[E] {
	for i := range s.bits {
		s.bits[i] &^= set.bits[i]
	}

	return s
}

// Contains reports whether the element is in the set.
func (s Set[E]) Contains(element E) bool {
	return s.bits[element/64]&(1<<(element%64)) != 0
}

// ContainsAny reports whether any of the elements is in the set, and false for none.
func (s Set[E]) ContainsAny(elements ...E) bool {
	return slices.ContainsFunc(elements, s.Contains)
}

// Sign returns the sign of the two elements in the set: minus one while only negative is in it,
// one while only positive is, and zero while both or neither are.
func (s Set[E]) Sign(negative, positive E) float64 {
	sign := 0.0
	if s.Contains(negative) {
		sign--
	}
	if s.Contains(positive) {
		sign++
	}

	return sign
}

// Direction returns the direction of the four elements in the set, opposite ones canceling each
// other, and DirectionNone where none remains.
func (s Set[E]) Direction(left, right, up, down E) geom.Direction {
	return geom.DirectionFromAxes(s.Contains(left), s.Contains(right), s.Contains(up), s.Contains(down))
}

// IsEmpty reports whether the set holds no element.
func (s Set[E]) IsEmpty() bool {
	return s == Set[E]{}
}
