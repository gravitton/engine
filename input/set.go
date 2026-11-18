package input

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

// IsEmpty reports whether the set holds no element.
func (s Set[E]) IsEmpty() bool {
	return s == Set[E]{}
}
